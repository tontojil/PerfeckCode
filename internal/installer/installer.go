// Paquete installer: instala el catálogo (catalog) respaldando lo previo.
//
// Paridad con install.ps1/install.sh: cada destino existente se mueve a
// <destino>.backup-<marca> antes de copiar, y settings.json nunca se
// sobrescribe (solo se crea desde la plantilla si no existe).
package installer

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/tontojil/perfeckcode/internal/catalog"
)

// Options resuelve dónde se instala. Home vacío usa el home del usuario;
// OpenCodeDir vacío usa $XDG_CONFIG_HOME/opencode o ~/.config/opencode;
// CodexDir vacío usa $CODEX_HOME o ~/.codex (con --home explícito gana el
// home aislado, igual que en los tests de home de gentle-ai);
// AntigravityDir vacío usa $ANTIGRAVITY_CONFIG_DIR, el dir legado
// ~/.gemini/antigravity-cli si ya existe (y el nuevo no), o
// ~/.gemini/config (ver ResolveAntigravityDir).
type Options struct {
	Home           string
	OpenCodeDir    string
	CodexDir       string
	AntigravityDir string    // --antigravity-dir; vacío: env, legado o defecto
	Now            time.Time // inyectable para tests

	// PythonProbe resuelve el intérprete de los hooks Python
	// ({{PERFECKCODE_PYTHON}} en settings.template.json). Inyectable para
	// que los tests no dependan del PATH real. nil usa DefaultPythonProbe.
	// Un probe que falla no aborta el install: degrada solo los hooks que
	// lo necesitan (T28) y el llamador avisa con los omitidos.
	PythonProbe func() (string, error)

	// RetentionCount fija el tope de respaldos por destino y familia tras
	// install/uninstall (T9): 0 usa DefaultRetentionCount, un valor
	// negativo desactiva la poda. El comando `backups --prune=N` usa su
	// propio conteo explícito vía installer.Prune.
	RetentionCount int

	// Warn reporta avisos no fatales (poda que no pudo eliminar un
	// respaldo, manifiesto ilegible). nil los descarta; el CLI pasa un
	// escritor de "AVISO: ...".
	Warn func(string)

	// RemoveAll reemplaza os.RemoveAll SOLO dentro de la poda, inyectable
	// para tests. nil usa os.RemoveAll. El --delete de uninstall no pasa
	// por aquí: usa os.RemoveAll directamente.
	RemoveAll func(string) error

	// ToolVersion es la versión de la herramienta que corre el install,
	// grabada en el estado (T10). Vacío queda como ""; el CLI pasa
	// app.Version (main la fija con -ldflags -X).
	ToolVersion string

	// Profile es el perfil instalado en la corrida ("v1" o "v2"),
	// grabado en el estado (T10) para saber con qué flags se instaló.
	// Informacional: el plan lo arma el llamador.
	Profile string

	// MergeHooks (opt-in, --merge-hooks): cuando settings.json YA existe
	// (sin esto es create-only), añade los hooks de PerfeckCode que
	// falten sin tocar ninguna entrada del usuario. Un archivo que no es
	// JSON válido aborta con el error de parseo y no cambia nada.
	MergeHooks bool

	// MergeHooksReport recibe el resultado de la fusión cuando corrió
	// (solo con MergeHooks y settings.json existente y válido): añadidos
	// lista cada hook añadido ("<evento>[<matcher>] → <script>", vacío
	// cuando nada faltaba: la fusión es idempotente) y existentes cuenta
	// las entradas de hooks preexistentes que quedaron intactas. nil la
	// descarta; el CLI la usa para imprimir qué se añadió y qué quedó
	// intacto.
	MergeHooksReport func(añadidos []string, existentes int)

	// LockStaleAfter es la ventana de caducidad del lock (T10): un lock
	// sin latido reciente por más que esto se considera huérfano y se
	// recupera. 0 o negativo usa DefaultLockStaleAfter. Inyectable para
	// tests.
	LockStaleAfter time.Duration
}

// DefaultPythonProbe resuelve el intérprete de hooks Python con la
// precedencia pedida: python3, python, py -3 (el launcher de Windows).
// Devuelve el comando a escribir en settings.json, no la ruta del
// binario. Sin ninguno, devuelve error: el render degrada solo los
// hooks que lo necesitan (T28) en vez de escribir un comando roto.
func DefaultPythonProbe() (string, error) {
	for _, cand := range []struct{ look, cmd string }{
		{"python3", "python3"}, {"python", "python"}, {"py", "py -3"},
	} {
		if _, err := exec.LookPath(cand.look); err == nil {
			return cand.cmd, nil
		}
	}
	return "", fmt.Errorf("no se encontró python3, python ni py en PATH")
}

func (o Options) ProbePython() func() (string, error) {
	if o.PythonProbe != nil {
		return o.PythonProbe
	}
	return DefaultPythonProbe
}

// retention resuelve el conteo efectivo de retención: 0 usa el defecto
// documentado y un valor negativo desactiva la poda.
func (o Options) retention() int {
	switch {
	case o.RetentionCount > 0:
		return o.RetentionCount
	case o.RetentionCount < 0:
		return -1
	default:
		return DefaultRetentionCount
	}
}

func (o Options) warnf(format string, args ...any) {
	if o.Warn != nil {
		o.Warn(fmt.Sprintf(format, args...))
	}
}

func (o Options) removeFn() func(string) error {
	if o.RemoveAll != nil {
		return o.RemoveAll
	}
	return os.RemoveAll
}

// PruneDest poda la familia source de dest con la retención de las
// Options. La comparten install (familia .backup-*) y uninstall (familia
// .uninstall-*) tras una operación exitosa. Los fallos por respaldo son
// avisos (vía Warn) y jamás invalidan la operación que exitó; solo un
// error de listado vuelve como error.
func (o Options) PruneDest(dest string, source BackupSource) error {
	if o.retention() < 0 {
		return nil
	}
	_, avisos, err := pruneFamily(dest, source, o.retention(), o.removeFn())
	for _, aviso := range avisos {
		o.warnf("%s", aviso)
	}
	return err
}

// absBestEffort devuelve p como ruta absoluta. Mejor esfuerzo: si
// filepath.Abs falla (p. ej. el dir de trabajo desapareció), p queda como
// estaba. La usan Resolve y RenderSettings: un --home dado como ruta
// relativa debe producir destinos, estado y comandos de hook absolutos —
// un hook invocado desde otro directorio de trabajo no puede apuntar a
// nada si la ruta va relativa.
func absBestEffort(p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return p
}

// Resolve devuelve Home, OpenCodeDir y CodexDir efectivos, todos
// absolutos: con --home relativo, el estado, el lock y los comandos de
// hook quedan anclados a la ruta real y no al directorio de trabajo de
// la corrida.
func (o Options) Resolve() (string, string, string, error) {
	home := o.Home
	if home == "" {
		h, err := os.UserHomeDir()
		if err != nil {
			return "", "", "", err
		}
		home = h
	}
	oc := o.OpenCodeDir
	if oc == "" {
		// XDG solo sin --home explícito (misma precedencia que CODEX_HOME):
		// un home aislado (--home) no debe filtrar opencode al home real.
		if o.Home == "" {
			if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
				oc = filepath.Join(xdg, "opencode")
			}
		}
		if oc == "" {
			oc = filepath.Join(home, ".config", "opencode")
		}
	}
	cx := o.CodexDir
	if cx == "" {
		if o.Home != "" {
			cx = filepath.Join(home, ".codex")
		} else if env := os.Getenv("CODEX_HOME"); env != "" {
			cx = env
		} else {
			cx = filepath.Join(home, ".codex")
		}
	}
	// Clean: un --home con barra final rompía la comparación de límite
	// del chequeo anti-symlink (nunca coincidía y subía hasta la raíz).
	// absBestEffort: un --home relativo se resuelve contra el dir de
	// trabajo de la corrida para que todo lo derivado sea absoluto.
	return absBestEffort(filepath.Clean(home)), absBestEffort(filepath.Clean(oc)), absBestEffort(filepath.Clean(cx)), nil
}

// ResolveAntigravityDir resuelve el dir de configuración de Antigravity.
// Precedencia (mayor a menor): dir explícito (--antigravity-dir),
// --home explícito (que aísla Antigravity en ese home, igual que XDG y
// CODEX_HOME no se aplican con --home: da <home>/.gemini/config con
// fallback legado solo si ya existe), $ANTIGRAVITY_CONFIG_DIR (solo con
// home implícito), el dir legado <home>/.gemini/antigravity-cli solo si
// ya existe y el nuevo no, y por defecto <home>/.gemini/config. La rama
// legada nunca crea un segundo árbol: solo se usa si ya existe.
// homeExplicit señala que el llamador recibió --home (o.Home != "").
func ResolveAntigravityDir(home, explicit string, homeExplicit bool) string {
	if explicit != "" {
		return filepath.Clean(explicit)
	}
	if !homeExplicit {
		if env := os.Getenv("ANTIGRAVITY_CONFIG_DIR"); env != "" {
			return filepath.Clean(env)
		}
	}
	legacy := filepath.Join(home, ".gemini", "antigravity-cli")
	nuevo := filepath.Join(home, ".gemini", "config")
	if _, err := os.Lstat(legacy); err == nil {
		if _, err := os.Lstat(nuevo); os.IsNotExist(err) {
			return legacy
		}
	}
	return nuevo
}

// TargetAbs resuelve la ruta absoluta de un componente. Para la Route
// Antigravity resuelve el dir con la env honrada (home implícito: este
// envoltorio lo usa doctor, que no declara --antigravity-dir aún);
// install y uninstall, que sí conocen --home y --antigravity-dir,
// resuelven y pasan el dir vía TargetAbsWith.
func TargetAbs(c catalog.Component, home, openCodeDir, codexDir string) string {
	return targetAbs(c, home, openCodeDir, codexDir, ResolveAntigravityDir(home, "", false))
}

// TargetAbsWith resuelve la ruta absoluta con el dir de Antigravity ya
// resuelto (el llamador que conoce la explicitud del home lo calcula
// con ResolveAntigravityDir y lo pasa aquí).
func TargetAbsWith(c catalog.Component, home, openCodeDir, codexDir, antigravityDir string) string {
	return targetAbs(c, home, openCodeDir, codexDir, antigravityDir)
}

func targetAbs(c catalog.Component, home, openCodeDir, codexDir, antigravityDir string) string {
	switch c.Route {
	case catalog.RouteOpenCode:
		return filepath.Join(openCodeDir, filepath.FromSlash(c.Target))
	case catalog.RouteCodex:
		return filepath.Join(codexDir, filepath.FromSlash(c.Target))
	case catalog.RouteAntigravity:
		return filepath.Join(antigravityDir, filepath.FromSlash(c.Target))
	default:
		return filepath.Join(home, filepath.FromSlash(c.Target))
	}
}

func stamp(t time.Time) string { return t.Format("20060102-150405") }

// ===== Retención de respaldos (T9) =====
//
// Diseño tomado (MIT, Gentleman-Programming/gentle-ai, internal/backup
// manifest.go + retention.go) de cuatro ideas suyas, no de su código: la
// enumeración de fuente (BackupSource), un conteo de retención por
// defecto (DefaultRetentionCount), el fijado (pinned) y una clave de
// deduplicación (checksum). Todo vive aquí, en un solo lugar:
//
//   - Cada destino conserva como máximo DefaultRetentionCount respaldos
//     por familia: <dest>.backup-<marca> para install y
//     <dest>.uninstall-<marca> para uninstall. Siempre se eliminan los
//     más viejos y jamás una ruta que no coincida con la forma exacta.
//   - Un respaldo fijado ("pinned": true en su manifiesto) no cuenta
//     para la retención y jamás se elimina.
//   - La poda corre sola tras un install y tras un uninstall exitosos
//     (Options.PruneDest) y manualmente con `perfeckcode backups
//     --prune[=N]` (installer.Prune). El defecto está documentado en
//     docs/quickstart.md y en la ayuda del CLI.
//   - Los fallos de poda son avisos (Options.Warn) y jamás invalidan la
//     operación que exitó.

// DefaultRetentionCount es el número de respaldos que se conservan por
// defecto por destino y familia (documentado en docs/quickstart.md y en
// la ayuda del comando backups). Los respaldos fijados no cuentan.
const DefaultRetentionCount = 5

// BackupSource identifica qué operación creó un respaldo. Determina la
// familia de nombres: install → <dest>.backup-<marca>, uninstall →
// <dest>.uninstall-<marca>.
type BackupSource string

const (
	// BackupSourceInstall: respaldo creado antes de copiar en un install.
	BackupSourceInstall BackupSource = "install"
	// BackupSourceUninstall: respaldo reversible creado por un uninstall.
	BackupSourceUninstall BackupSource = "uninstall"
)

// suffix devuelve el sufijo de familia de cada fuente. Vacío para valores
// desconocidos: esos no tienen familia que podar.
func (s BackupSource) suffix() string {
	switch s {
	case BackupSourceInstall:
		return "backup"
	case BackupSourceUninstall:
		return "uninstall"
	default:
		return ""
	}
}

// backupManifest es el manifiesto mínimo de un respaldo (reducción del
// manifest.go de gentle-ai a lo que la poda necesita). Vive dentro del
// árbol respaldado (manifest.json) cuando el respaldo es un directorio,
// y en el sidecar <respaldo>.manifest.json cuando es un archivo. Los
// respaldos previos a la retención no tienen manifiesto: se podan por
// forma, pero no se pueden fijar ni deduplicar.
type backupManifest struct {
	Source    BackupSource `json:"source"`
	CreatedAt time.Time    `json:"created_at"`
	// Checksum es la clave de dedup: huella de contenido del destino en
	// el momento del respaldo. Vacío = sin dedup posible.
	Checksum string `json:"checksum,omitempty"`
	// Pinned protege el respaldo de toda poda y lo saca del conteo de
	// retención. Se fija editando el manifiesto a mano.
	Pinned bool `json:"pinned,omitempty"`
}

const manifestName = "manifest.json"

// manifestPathFor devuelve dónde vive el manifiesto de un respaldo:
// dentro si el respaldo es un directorio (el árbol queda autocontenido),
// sidecar hermano si es un archivo (un archivo no contiene nada).
func manifestPathFor(member string) string {
	if info, err := os.Lstat(member); err == nil && info.IsDir() {
		return filepath.Join(member, manifestName)
	}
	return member + ".manifest.json"
}

func readBackupManifest(member string) (backupManifest, bool) {
	raw, err := os.ReadFile(manifestPathFor(member))
	if err != nil {
		return backupManifest{}, false
	}
	var m backupManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return backupManifest{}, false
	}
	return m, true
}

func writeBackupManifest(member string, m backupManifest) error {
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(manifestPathFor(member), append(raw, '\n'), 0o644)
}

// RecordBackup escribe el manifiesto de un respaldo ya creado. Lo
// comparten el instalador (.backup-*) y el uninstall (.uninstall-*, que
// no calcula checksum: la dedup solo aplica a respaldos de install).
func RecordBackup(member string, source BackupSource, createdAt time.Time, checksum string) error {
	return writeBackupManifest(member, backupManifest{Source: source, CreatedAt: createdAt, Checksum: checksum})
}

// stampShape valida la marca de un respaldo: 8 dígitos, guion, 6 dígitos,
// con un -N opcional del desempate de uniqueBackup.
var stampShape = regexp.MustCompile(`^\d{8}-\d{6}(-\d+)?$`)

// familyMembers devuelve los hermanos de dest con la forma EXACTA
// <base>.<sufijo>-<marca>[-N], del más viejo al más nuevo (la marca es de
// ancho fijo: el orden léxico es el cronológico). Cualquier otra ruta —
// archivos, otros sufijos, marcas incompletas o nombres parecidos — queda
// fuera: la poda jamás la toca.
func familyMembers(dest, suffix string) ([]string, error) {
	dir := filepath.Dir(dest)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("listar %s: %w", dir, err)
	}
	prefix := filepath.Base(dest) + "." + suffix + "-"
	var out []string
	for _, e := range entries {
		rest, ok := strings.CutPrefix(e.Name(), prefix)
		if !ok || !stampShape.MatchString(rest) {
			continue
		}
		out = append(out, filepath.Join(dir, e.Name()))
	}
	sort.Strings(out)
	return out, nil
}

// pruneFamily aplica la retención a UNA familia de un destino: conserva a
// lo sumo keep respaldos sin fijar — los fijados no cuentan ni se
// eliminan — y elimina siempre los más viejos. keep<0 no hace nada;
// keep==0 elimina todos los sin fijar. Devuelve las rutas eliminadas y
// avisos por respaldo que no se pudo eliminar (la poda continúa con los
// demás; el error solo cubre fallos de listado).
func pruneFamily(dest string, source BackupSource, keep int, remove func(string) error) (removed, avisos []string, err error) {
	if keep < 0 || source.suffix() == "" {
		return nil, nil, nil
	}
	members, err := familyMembers(dest, source.suffix())
	if err != nil {
		return nil, nil, err
	}
	var sinFijar []string
	for _, m := range members {
		if m0, ok := readBackupManifest(m); ok && m0.Pinned {
			continue // fijado: jamás se elimina ni cuenta
		}
		sinFijar = append(sinFijar, m)
	}
	exceso := len(sinFijar) - keep
	if exceso <= 0 {
		return nil, nil, nil
	}
	for _, m := range sinFijar[:exceso] { // los más viejos primero
		if rerr := remove(m); rerr != nil {
			avisos = append(avisos, fmt.Sprintf("poda: no se pudo eliminar %s: %v", m, rerr))
			continue
		}
		// Sidecar del manifiesto de un respaldo-archivo: muere con él.
		// Mejor esfuerzo: un sidecar huérfano es inocuo.
		_ = os.Remove(m + ".manifest.json")
		removed = append(removed, m)
	}
	return removed, avisos, nil
}

// Prune aplica la retención a la familia source de dest y devuelve las
// rutas eliminadas (más viejas primero) y avisos no fatales. La usa el
// comando `backups --prune=N`; install y uninstall podan con la retención
// por defecto vía Options.PruneDest.
func Prune(dest string, source BackupSource, keep int) (removed, avisos []string, err error) {
	return pruneFamily(filepath.Clean(dest), source, keep, os.RemoveAll)
}

// BackupEntry es un respaldo detectado junto a un destino.
type BackupEntry struct {
	Path   string
	Source BackupSource
	Pinned bool
}

// ListBackups lista, para un destino, los miembros de ambas familias con
// la forma exacta: exactamente las rutas que Prune considera. Del más
// viejo al más nuevo dentro de cada familia.
func ListBackups(dest string) ([]BackupEntry, error) {
	var out []BackupEntry
	for _, source := range []BackupSource{BackupSourceInstall, BackupSourceUninstall} {
		members, err := familyMembers(dest, source.suffix())
		if err != nil {
			return nil, err
		}
		for _, m := range members {
			pinned := false
			if m0, ok := readBackupManifest(m); ok {
				pinned = m0.Pinned
			}
			out = append(out, BackupEntry{Path: m, Source: source, Pinned: pinned})
		}
	}
	return out, nil
}

// contentKey es la clave de dedup: huella de contenido de una ruta.
// Archivo: sha256 de sus bytes. Directorio: sha256 compuesto de las líneas
// "rel:hash\n" de su árbol (rutas relativas ordenadas, como el checksum
// compuesto de gentle-ai). Vacío si no se puede leer: sin clave no hay
// dedup y se respalda normalmente.
func contentKey(path string) string {
	key, err := PathHash(path)
	if err != nil {
		return ""
	}
	return key
}

// newestChecksum devuelve el checksum del respaldo más nuevo de la
// familia que tenga manifiesto legible con checksum. Vacío si no hay
// dedup posible (sin respaldos, sin manifiestos o sin checksum).
func newestChecksum(dest string, source BackupSource) string {
	members, err := familyMembers(dest, source.suffix())
	if err != nil {
		return ""
	}
	for i := len(members) - 1; i >= 0; i-- {
		if m, ok := readBackupManifest(members[i]); ok && m.Checksum != "" {
			return m.Checksum
		}
	}
	return ""
}

// uniqueBackup devuelve un nombre de respaldo libre para destino.
// Ante un error que no sea "no existe" aborta: seguir probando nombres
// ante EACCES/ENOTDIR colgaría la instalación en vez de fallar.
func uniqueBackup(destino, sufijo string, t time.Time) (string, error) {
	bk := destino + "." + sufijo + "-" + stamp(t)
	for i := 1; ; i++ {
		switch _, err := os.Lstat(bk); {
		case err == nil:
			// ocupado: probar el siguiente
		case os.IsNotExist(err):
			return bk, nil
		default:
			return "", fmt.Errorf("comprobar respaldo %s: %w", bk, err)
		}
		bk = fmt.Sprintf("%s.%s-%s-%d", destino, sufijo, stamp(t), i)
	}
}

// backup mueve destino a su respaldo. Devuelve la ruta creada y si el
// respaldo se omitió por dedup: destino inexistente (sin respaldo ni
// dedup) o contenido idéntico al del respaldo más reciente de la misma
// familia (diseño de gentle-ai), que ya lo preserva, así que no se crea
// otro árbol. Con dedup el llamador debe eliminar el destino antes de
// copiar, para que la copia lo reemplace completo.
func backup(destino, sufijo string, t time.Time, source BackupSource, opts Options) (string, bool, error) {
	if _, err := os.Lstat(destino); os.IsNotExist(err) {
		return "", false, nil
	}
	key := contentKey(destino)
	if key != "" && newestChecksum(destino, source) == key {
		return "", true, nil
	}
	bk, err := uniqueBackup(destino, sufijo, t)
	if err != nil {
		return "", false, err
	}
	// El rename es idempotente (si falla, el destino sigue intacto y bk
	// sigue libre) y es el punto donde un editor, un antivirus o el shell
	// del usuario sostienen el árbol a reemplazar (T12): reintento acotado.
	if err := retryFS(func() error { return os.Rename(destino, bk) }); err != nil {
		return "", false, fmt.Errorf("respaldar %s: %w", destino, err)
	}
	if err := RecordBackup(bk, source, t, key); err != nil {
		// El respaldo ya está creado: perder el manifiesto solo cuesta
		// fijado y dedup, jamás invalida el install.
		opts.warnf("respaldo %s: no se pudo escribir el manifiesto: %v", bk, err)
	}
	return bk, false, nil
}

// checkNoSymlink rechaza destinos cuyo padre (dentro del límite) sea un
// enlace simbólico — y también un destino que YA SEA un symlink (T8):
// copiarlo lo reemplazaría o escribiría a través del enlace, fuera del
// árbol propio. El límite es la raíz de la Route: el home para Claude,
// OpenCodeDir para opencode (puede vivir fuera del home vía
// XDG_CONFIG_HOME), CodexDir para Codex y el dir de Antigravity para su
// Route (puede vivir fuera vía env o flag).
func checkNoSymlink(destino, limite string) error {
	limite = filepath.Clean(limite)
	// El destino mismo también puede ser un symlink, no solo un padre.
	// La ruta va pegable (QuotePath): el usuario la copia a su shell para
	// resolverla a mano (T12).
	if info, err := os.Lstat(destino); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("destino con enlace simbólico, instale manualmente: %s", QuotePath(destino))
	}
	for dir := filepath.Dir(destino); ; dir = filepath.Dir(dir) {
		if info, err := os.Lstat(dir); err == nil && info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("destino con padre simbólico, instale manualmente: %s", QuotePath(dir))
		}
		if filepath.Clean(dir) == limite || filepath.Dir(dir) == dir {
			return nil
		}
	}
}

// ===== Estado de instalación, propiedad y lock (T10, T8) =====
//
// Diseño tomado (MIT) de dos referencias, no de su código textual:
//   - Gentleman-Programming/gentle-ai, internal/managedownership/ledger.go:
//     un ledger JSON versionado de rutas → sha256, tolerante a ledger
//     ausente, que prueba qué escribió la herramienta.
//   - microsoft/tgrep, scripts/agent/install.py: lock entre operaciones,
//     allowlist exacta de desinstalación y negativa a tocar una entrada
//     no propia.
//
// El estado vive en <home>/.perfeckcode/state.json (documentado en
// docs/quickstart.md). La ubicación se justifica así: el home es la raíz
// común a todas las Routes y el ancla del lock; un dir .perfeckcode
// propio no lo reclama otra herramienta (a diferencia de .claude o
// .codex) y vivir DENTRO del home aísla el estado con --home igual que
// los destinos: un install --home X graba y encuentra su estado ahí, y
// un uninstall sin --home no lo encuentra y degrada avisando, jamás
// adivinando.

const (
	// StateDirName es el dir de estado de PerfeckCode dentro del home.
	StateDirName = ".perfeckcode"
	// stateFileName y lockFileName viven dentro de StateDirName.
	stateFileName = "state.json"
	lockFileName  = "install.lock"
)

// StateVersion es la única versión de estado que LoadState acepta.
const StateVersion = 1

// DefaultLockStaleAfter es la ventana de caducidad del lock por defecto:
// una operación viva refresca el latido tras cada componente, así que un
// lock sin latido dentro de esta ventana es un proceso muerto.
const DefaultLockStaleAfter = 10 * time.Minute

// StateEntry registra un destino escrito: su Kind (dir, file o settings)
// y la huella sha256 del contenido grabado (archivo: bytes; directorio:
// compuesto ordenado, la misma clave que la dedup de respaldos).
type StateEntry struct {
	Kind   string `json:"kind"`
	Sha256 string `json:"sha256"`
}

// StateTargets son los destinos resueltos que usó la corrida: con qué
// flags y entorno se instaló (T10), sin depender de repetirlos.
type StateTargets struct {
	Home        string `json:"home"`
	OpenCode    string `json:"opencode"`
	Codex       string `json:"codex"`
	Antigravity string `json:"antigravity"`
}

// StateFile es el estado de instalación: qué escribió esta herramienta,
// dónde, con qué versión y cuándo. Es un ledger de propiedad: uninstall
// solo retira lo registrado y solo si la huella coincide.
type StateFile struct {
	Version     int                   `json:"version"`
	ToolVersion string                `json:"tool_version"`
	Profile     string                `json:"profile,omitempty"`
	CreatedAt   time.Time             `json:"created_at"`
	UpdatedAt   time.Time             `json:"updated_at"`
	Targets     StateTargets          `json:"targets"`
	Files       map[string]StateEntry `json:"files"`
}

// StatePath devuelve la ruta del estado de la familia de destinos
// anclada en home: <home>/.perfeckcode/state.json.
func StatePath(home string) string {
	return filepath.Join(home, StateDirName, stateFileName)
}

func lockPathOf(home string) string {
	return filepath.Join(home, StateDirName, lockFileName)
}

// LoadState lee el estado de home. Estado ausente: (cero, false, nil) —
// no es error. Estado corrupto, no regular o de versión no soportada:
// (cero, false, err); el llamador decide degradar avisando (uninstall
// vuelve al comportamiento de catálogo, install lo reescribe).
func LoadState(home string) (StateFile, bool, error) {
	var cero StateFile
	path := StatePath(home)
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return cero, false, nil
	}
	if err != nil {
		return cero, false, fmt.Errorf("comprobar el estado %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return cero, false, fmt.Errorf("el estado %s no es un archivo regular", path)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return cero, false, fmt.Errorf("leer el estado %s: %w", path, err)
	}
	var st StateFile
	if err := json.Unmarshal(raw, &st); err != nil {
		return cero, false, fmt.Errorf("el estado %s no es JSON válido: %w", path, err)
	}
	if st.Version != StateVersion || st.Files == nil {
		return cero, false, fmt.Errorf("el estado %s tiene versión %d o formato inválido (se admite %d con \"files\")", path, st.Version, StateVersion)
	}
	return st, true, nil
}

// saveState escribe el estado COMPLETO de forma atómica (temporal en el
// mismo dir + rename): jamás queda un estado a medio escribir, y una
// escritura interrumpida deja el estado anterior intacto.
func saveState(home string, st StateFile) error {
	path := StatePath(home)
	if err := checkNoSymlink(path, home); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	// writeDest es temporal + rename: repetir con un lector nuevo sobre
	// los bytes ya en memoria es idempotente (T12).
	contenido := append(raw, '\n')
	return retryFS(func() error {
		return writeDest(path, bytes.NewReader(contenido))
	})
}

// PathHash calcula la huella de contenido de una ruta: sha256 de los
// bytes para un archivo y compuesto ordenado "rel:hash\n" para un
// directorio. Un symlink o una ruta ilegible devuelven error: sin
// lectura no hay prueba de contenido. Lo comparten install (grabar),
// la dedup de respaldos y uninstall (comparar).
func PathHash(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("%s es un enlace simbólico", path)
	}
	if !info.IsDir() {
		raw, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		sum := sha256.Sum256(raw)
		return fmt.Sprintf("%x", sum), nil
	}
	tree, err := hashTreeDisk(path)
	if err != nil {
		return "", err
	}
	return hashTreeComposite(tree), nil
}

// ===== Lock entre operaciones (T10) =====

// lockRecord es el contenido del lock: quién lo tomó. El latido es el
// mtime del archivo (la operación viva lo refresca tras cada
// componente), así que un lock ilegible se juzga igual.
type lockRecord struct {
	Pid       int       `json:"pid"`
	StartedAt time.Time `json:"started_at"`
}

// AcquireLock toma el lock exclusivo de la familia de destinos anclada
// en home (<home>/.perfeckcode/install.lock): mientras otro install o
// uninstall esté activo sobre los mismos destinos, un segundo intento
// falla con un mensaje claro. Un lock huérfano — sin latido dentro de
// staleAfter (<=0 usa DefaultLockStaleAfter) — se recupera. Devuelve
// release, idempotente y seguro ante un lock ya recuperado por otro.
func AcquireLock(home string, staleAfter time.Duration) (func() error, error) {
	if staleAfter <= 0 {
		staleAfter = DefaultLockStaleAfter
	}
	path := lockPathOf(home)
	if err := checkNoSymlink(path, home); err != nil {
		return nil, err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("crear %s: %w", dir, err)
	}
	mine := lockRecord{Pid: os.Getpid(), StartedAt: time.Now().UTC()}
	raw, err := json.Marshal(mine)
	if err != nil {
		return nil, err
	}
	raw = append(raw, '\n')
	for intento := 0; ; intento++ {
		f, aerr := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if aerr == nil {
			if _, werr := f.Write(raw); werr != nil {
				f.Close()
				os.Remove(path)
				return nil, fmt.Errorf("escribir el lock %s: %w", path, werr)
			}
			if cerr := f.Close(); cerr != nil {
				os.Remove(path)
				return nil, fmt.Errorf("cerrar el lock %s: %w", path, cerr)
			}
			var liberado bool
			return func() error {
				if liberado {
					return nil
				}
				liberado = true
				// Solo se elimina si seguimos siendo el dueño: un lock
				// huérfano pudo ser recuperado por otro proceso mientras
				// tanto, y ese lock ya no es nuestro.
				actual, ok, rerr := readLock(path)
				if rerr == nil && ok && actual == mine {
					if rerr := os.Remove(path); rerr != nil && !os.IsNotExist(rerr) {
						return fmt.Errorf("liberar el lock %s: %w", path, rerr)
					}
				}
				return nil
			}, nil
		}
		if !os.IsExist(aerr) {
			return nil, fmt.Errorf("tomar el lock %s: %w", path, aerr)
		}
		// Ocupado: ¿operación viva o lock huérfano? Dos reglas: un pid
		// registrado que ya no existe es huérfano DE INMEDIATO (un kill
		// o un corte de luz no deben bloquear la reanudación), y sin pid
		// comprobable decide el latido (mtime): la operación viva lo
		// refresca tras cada componente.
		quien, ok, lerr := readLock(path)
		viva := false
		if info, serr := os.Lstat(path); serr == nil {
			viva = time.Since(info.ModTime()) <= staleAfter
		}
		if lerr == nil && ok && quien.Pid > 0 && !pidVivo(quien.Pid) {
			viva = false
		}
		if viva {
			// La ruta del lock va pegable (QuotePath): el usuario la copia
			// a su shell para borrarla a mano (T12).
			return nil, fmt.Errorf("otra operación de install/uninstall está en curso sobre los mismos destinos (lock %s, iniciado %s por pid %d): espere a que termine; si quedó huérfano, elimine %s", QuotePath(path), quien.StartedAt.Format(time.RFC3339), quien.Pid, QuotePath(path))
		}
		if intento >= 3 {
			return nil, fmt.Errorf("no se pudo recuperar el lock huérfano %s tras %d intentos", path, intento)
		}
		if rerr := os.Remove(path); rerr != nil && !os.IsNotExist(rerr) {
			return nil, fmt.Errorf("recuperar el lock huérfano %s: %w", path, rerr)
		}
	}
}

// pidVivo juzga si el pid del lock pertenece a un proceso vivo. Mejor
// esfuerzo y conservador: Windows no tiene señal 0 portable, así que ahí
// un pid que OpenProcess encuentra se asume vivo; en POSIX se pregunta
// con señal 0. Un falso “vivo” solo retrasa la recuperación hasta la
// ventana de latido; un falso “muerto” es imposible con el pid dueño
// del lock.
func pidVivo(pid int) bool {
	if pid <= 0 {
		return false
	}
	p, err := os.FindProcess(pid)
	if err != nil {
		return false // Windows: OpenProcess falló → el pid no existe
	}
	if runtime.GOOS == "windows" {
		return true
	}
	return p.Signal(syscall.Signal(0)) == nil
}

// readLock lee el registro del lock; ok=false si el lock no existe.
// Un lock sin JSON válido devuelve el error: el llamador lo juzga por
// su mtime.
func readLock(path string) (lockRecord, bool, error) {
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return lockRecord{}, false, nil
	}
	if err != nil {
		return lockRecord{}, false, err
	}
	var li lockRecord
	if err := json.Unmarshal(raw, &li); err != nil {
		return lockRecord{}, true, err
	}
	return li, true, nil
}

// touchLock refresca el latido del lock (mtime): la operación viva lo
// llama tras cada componente, así que un lock sin latido reciente
// significa un proceso muerto. Mejor esfuerzo: perder un latido solo
// adelanta la caducidad, jamás invalida la operación.
func touchLock(path string) {
	now := time.Now()
	_ = os.Chtimes(path, now, now)
}

// ===== Rechazo de fusión sobre TOML inline/dotted (T8) =====

var (
	inlineMCP = regexp.MustCompile(`^\s*mcp_servers\s*=`)
	dottedMCP = regexp.MustCompile(`^\s*mcp_servers\s*\.`)
)

// FindInlineMCPServers detecta una definición de mcp_servers en forma
// inline (`mcp_servers = {…}`) o punteada (`mcp_servers.x = …`) en el
// preámbulo de un config.toml (las líneas antes del primer encabezado
// de tabla `[`): solo ahí puede definirse la tabla que un encabezado
// [mcp_servers.<nombre>] extendería, y fusionar sobre ella rompería el
// TOML. Devuelve la línea (1-based) donde se detectó. Los comentarios y
// líneas en blanco se ignoran (port del reject_inline_tables de
// microsoft/tgrep, MIT).
func FindInlineMCPServers(content []byte) (int, bool) {
	for i, line := range strings.Split(string(content), "\n") {
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "#") {
			continue
		}
		if strings.HasPrefix(trim, "[") {
			break // primer encabezado de tabla: el preámbulo terminó
		}
		if inlineMCP.MatchString(line) || dottedMCP.MatchString(line) {
			return i + 1, true
		}
	}
	return 0, false
}

// avisoFusionMCP (T8): sobre un config.toml de Codex YA EXISTENTE que
// define mcp_servers en forma inline o punteada, avisa que la fusión
// está rechazada: hoy config.toml es create-only (queda intacto) y una
// fusión futura que agregara [mcp_servers.<nombre>] sobre esa forma
// corrompería el archivo. El mensaje nombra la tabla.
func avisoFusionMCP(dest string, opts Options) {
	raw, err := os.ReadFile(dest)
	if err != nil {
		return // sin lectura no hay diagnóstico: el destino queda intacto igual
	}
	if line, ok := FindInlineMCPServers(raw); ok {
		opts.warnf("%s define mcp_servers en forma inline o punteada (línea %d): se rechaza la fusión para no romper el TOML; convierta esa definición a encabezados [mcp_servers.<nombre>] y vuelva a ejecutar install", dest, line)
	}
}

// Install instala el plan en opts. Devuelve los respaldos creados y
// los hooks omitidos por falta de intérprete Python (T28): el render
// degrada solo los hooks que lo necesitan y el llamador avisa; el
// install sigue exit 0 y create-only.
//
// T10: toma el lock de la familia de destinos (un segundo install o
// uninstall simultáneo se rechaza), carga/merge del estado y persiste
// tras cada componente — una corrida interrumpida se reanuda con un
// re-run en vez de empezar de cero — y graba la huella de lo escrito
// en el ledger de propiedad que uninstall usa como allowlist.
func Install(fsys fs.FS, plan []catalog.Component, opts Options) (backups []string, omitidosPython []string, err error) {
	home, ocDir, codexDir, err := opts.Resolve()
	if err != nil {
		return nil, nil, err
	}
	// absBestEffort: un --antigravity-dir relativo no debe dejar un
	// destino relativo en el estado ni en el árbol instalado. La
	// resolución interna ya es absoluta si el home lo es (Resolve).
	agDir := absBestEffort(ResolveAntigravityDir(home, opts.AntigravityDir, opts.Home != ""))
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}
	// Lock (T10): mientras otra operación esté activa sobre los mismos
	// destinos, un segundo install falla con un mensaje claro.
	release, err := AcquireLock(home, opts.LockStaleAfter)
	if err != nil {
		return nil, nil, err
	}
	defer release()
	// Estado (T10): se carga si existe (merge: la reanudación conserva lo
	// ya registrado), se reescribe si está corrupto y se persiste tras
	// cada componente escrito. Los metadatos se actualizan a la corrida
	// actual (destinos resueltos, versión, perfil).
	state, found, err := LoadState(home)
	if err != nil {
		opts.warnf("estado de instalación ilegible en %s (%v): se reescribirá", StatePath(home), err)
		found = false
	}
	if !found {
		state = StateFile{Version: StateVersion, Files: map[string]StateEntry{}}
	}
	if state.CreatedAt.IsZero() {
		state.CreatedAt = now.UTC()
	}
	state.Version = StateVersion
	state.ToolVersion = opts.ToolVersion
	state.Profile = opts.Profile
	state.UpdatedAt = now.UTC()
	state.Targets = StateTargets{Home: home, OpenCode: ocDir, Codex: codexDir, Antigravity: agDir}
	// persist guarda el estado completo y refresca el latido del lock.
	// Un fallo de estado es aviso (uninstall degradará avisando), nunca
	// invalida el componente ya escrito.
	persist := func() {
		if serr := saveState(home, state); serr != nil {
			opts.warnf("no se pudo escribir el estado %s: %v", StatePath(home), serr)
		}
		touchLock(lockPathOf(home))
	}
	// Caché de árboles embebidos dentro de esta corrida: la huella de una
	// fuente se calcula una sola vez y se reutiliza en todos los destinos
	// que la comparten (el mismo árbol `skills` alimenta .claude,
	// ~/.codex y Antigravity) y en las dos pasadas (compare y diff) del
	// mismo componente.
	cacheArboles := embedTreeCache{}
	var dests []string
	for _, c := range plan {
		dest := targetAbs(c, home, ocDir, codexDir, agDir)
		dests = append(dests, dest)
		bound := home
		switch c.Route {
		case catalog.RouteOpenCode:
			bound = ocDir
		case catalog.RouteCodex:
			bound = codexDir
		case catalog.RouteAntigravity:
			bound = agDir
		}
		if err := checkNoSymlink(dest, bound); err != nil {
			return backups, omitidosPython, err
		}
		comparar := func() bool {
			if c.Kind != catalog.KindDir {
				return ComponentEqual(fsys, c, dest)
			}
			// Con el árbol embed ya cacheado, comparar solo relee el
			// destino; la fuente no se vuelve a hashear.
			want, werr := cacheArboles.tree(fsys, c.Source)
			if werr != nil {
				return false
			}
			return componentEqualCon(c, dest, want)
		}
		if c.Kind == catalog.KindSettings {
			switch _, err := os.Lstat(dest); {
			case err == nil:
				// settings.json existente: intacto, como install.ps1.
				// Para config.toml de Codex, T8: detectar la forma
				// inline/dotted de mcp_servers y avisar el rechazo de
				// fusión (el archivo queda intacto igual).
				if c.Route == catalog.RouteCodex && c.Target == "config.toml" {
					avisoFusionMCP(dest, opts)
				}
				// T28 (--merge-hooks): con el flag, añadir los hooks de
				// PerfeckCode que falten sin tocar nada más; sin el flag,
				// comportamiento de hoy (intacto) + aviso de una línea
				// que nombra la opción.
				if c.Source == "settings.template.json" {
					if opts.MergeHooks {
						bk, merr := mergeHooksEn(fsys, c, dest, home, opts, now)
						if merr != nil {
							return backups, omitidosPython, merr
						}
						if bk != "" {
							backups = append(backups, bk)
						}
					} else {
						opts.warnf("%s ya existe y quedó intacto (create-only); para añadir los hooks de PerfeckCode sin tocar el resto use: perfeckcode install --merge-hooks", dest)
					}
				}
				// No registrado: existe pero esta corrida no lo escribió,
				// así que no se reclama propiedad (tgrep: jamás tocar una
				// entrada no propia). La fusión tampoco: el settings sigue
				// siendo del usuario y uninstall jamás lo toca.
				continue
			case !os.IsNotExist(err):
				// Nunca crear (ni pisar) ante un error ambiguo de lectura.
				return backups, omitidosPython, fmt.Errorf("%s: comprobar %s: %w", c.Name, dest, err)
			}
		} else if comparar() {
			// Idéntico en contenido: no respaldar ni recopiar, pero sí
			// reaplicar permisos (un .sh/.py puede haber perdido el +x).
			fixPerms(fsys, c, dest)
			// Solo se refresca la entrada YA registrada (la huella no
			// cambia: es el contenido embebido); lo idéntico pero nunca
			// escrito por la herramienta no se reclama.
			if _, ok := state.Files[dest]; ok {
				persist()
			}
			continue
		} else {
			// El contenido difiere: el dir (o archivo) se reemplaza. Para
			// un dir gestionado, los archivos que el usuario puso dentro y
			// el embed no trae NO son corrupción, pero el reemplazo los
			// saca del destino: se avisa ANTES nombrándolos y el respaldo
			// que los preserva (jamás destrucción silenciosa). El diff se
			// calcula antes del respaldo: tras el rename el destino ya no
			// existe en su ruta original. Un diff ilegible no bloquea el
			// install (el respaldo igualmente preserva el contenido).
			var extras []string
			if c.Kind == catalog.KindDir {
				// Mismo árbol cacheado del compare: DirDiff no rehashea la
				// fuente. Si la fuente no se pudo leer (want nil), extras
				// queda vacío igual que antes (el diff ilegible no bloquea).
				if want, werr := cacheArboles.tree(fsys, c.Source); werr == nil {
					if _, _, ex, derr := dirDiffCon(c, dest, want); derr == nil {
						extras = ex
					}
				}
			}
			bk, dedup, berr := backup(dest, "backup", now, BackupSourceInstall, opts)
			if berr != nil {
				return backups, omitidosPython, berr
			}
			if bk != "" {
				backups = append(backups, bk)
			} else if dedup {
				// El respaldo más reciente ya preserva este contenido: eliminar
				// el destino para que la copia lo reemplace completo, sin
				// heredar archivos que el embed ya no trae. RemoveAll es
				// idempotente y el árbol puede estar sostenido un instante por
				// otro proceso (T12): reintento acotado.
				if err := retryFS(func() error { return os.RemoveAll(dest) }); err != nil {
					return backups, omitidosPython, fmt.Errorf("%s: %w", c.Name, err)
				}
			}
			if len(extras) > 0 {
				// Dónde quedó cada extra: el respaldo recién creado, o —
				// con dedup, que no crea árbol nuevo — el respaldo más
				// reciente de la familia, cuyo contenido es idéntico al del
				// destino (por eso la dedup) y ya los contiene.
				donde := ""
				if bk != "" {
					donde = bk
				} else if dedup {
					if members, merr := familyMembers(dest, BackupSourceInstall.suffix()); merr == nil && len(members) > 0 {
						donde = members[len(members)-1]
					}
				}
				if donde != "" {
					opts.warnf("%s: %d archivo(s) extra no instalado(s) por PerfeckCode dentro de %s quedan preservados en el respaldo %s: %s", c.Name, len(extras), dest, donde, strings.Join(extras, ", "))
				} else {
					opts.warnf("%s: %d archivo(s) extra no instalado(s) por PerfeckCode dentro de %s quedan preservados en los respaldos previos del destino: %s", c.Name, len(extras), dest, strings.Join(extras, ", "))
				}
			}
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return backups, omitidosPython, err
		}
		// La copia calcula la huella de lo ESCRITO sin releer el destino:
		// los bytes se hashean una vez, al leerlos de la fuente, y el
		// compuesto del árbol se arma en memoria. Es la misma huella que
		// PathHash(dest) daría tras una copia exitosa, sin la relectura
		// completa del árbol desde disco.
		huella := ""
		switch c.Kind {
		case catalog.KindDir:
			var arbol map[string][32]byte
			arbol, err = copyDirHashed(fsys, c.Source, dest)
			if err == nil {
				huella = hashTreeComposite(arbol)
			}
		case catalog.KindSettings:
			var omitidos []string
			var rendered []byte
			rendered, omitidos, err = writeRendered(fsys, c, dest, home, opts.ProbePython())
			omitidosPython = append(omitidosPython, omitidos...)
			if err == nil {
				sum := sha256.Sum256(rendered)
				huella = fmt.Sprintf("%x", sum)
			}
		default:
			var sum [32]byte
			sum, err = copyFileHashed(fsys, c.Source, dest)
			if err == nil {
				huella = fmt.Sprintf("%x", sum)
			}
		}
		if err != nil {
			return backups, omitidosPython, fmt.Errorf("%s (%s -> %s): %w", c.Name, c.Source, dest, err)
		}
		// T10: escrito con éxito → registrar kind + huella del contenido
		// grabado y persistir el estado tras cada componente, de modo que
		// una corrida interrumpida se reanude sin empezar de cero. La
		// huella viene de los bytes que se escribieron (fuente embebida y
		// render ya en memoria): la copia exitosa la garantiza, sin
		// releer el destino. Si el contenido del destino cambia después,
		// la comparación de uninstall falla y la ruta queda intacta: el
		// ledger de propiedad no se debilita.
		state.Files[dest] = StateEntry{Kind: string(c.Kind), Sha256: huella}
		persist()
	}
	// Metadatos definitivos (aunque ningún componente cambiara).
	persist()
	// Poda (T9): tras un install exitoso cada destino conserva como
	// máximo la retención configurada de respaldos .backup-*. Los fallos
	// de poda son avisos y jamás invalidan el install que exitó.
	// Poda (T9): tras un install exitoso cada destino conserva como
	// máximo la retención configurada de respaldos .backup-*. Los fallos
	// de poda son avisos y jamás invalidan el install que exitó.
	for _, dest := range dests {
		if perr := opts.PruneDest(dest, BackupSourceInstall); perr != nil {
			opts.warnf("poda de %s: %v", dest, perr)
		}
	}
	return backups, omitidosPython, nil
}

// ===== Fusión de hooks en settings.json existente (T28, --merge-hooks) =====
//
// settings.json es create-only: cuando el usuario ya tiene uno (el caso
// normal), los 6 hooks de PerfeckCode nunca quedan cableados y la capa
// de hooks queda inerte. --merge-hooks es la vía opt-in: añade SOLO las
// entradas que faltan, respalda antes con la convención .backup-<marca>
// y escribe atómico. Jamás elimina, reordena ni reescribe una entrada
// existente — incluidas las que apuntan a archivos que no existen.

// mergeHooksEn fusiona los hooks de la plantilla renderizada en un
// settings.json EXISTENTE. Por cada evento y matcher de la plantilla,
// si ninguna entrada existente con el mismo matcher declara el comando
// EXACTO del hook, la entrada completa de la plantilla se agrega AL
// FINAL de la lista del evento (la igualdad exacta de comando hace la
// fusión idempotente). Sin nada por añadir: ni respaldo ni escritura y
// el informe lo dice. Con algo por añadir: respaldo primero (misma
// convención y retención que install), escritura atómica (temporal +
// rename) y poda de la familia. Un archivo que no es JSON válido
// aborta con el error de parseo y no cambia nada. Devuelve la ruta del
// respaldo creado ("" si no hubo).
func mergeHooksEn(fsys fs.FS, c catalog.Component, dest, home string, opts Options, now time.Time) (string, error) {
	disk, err := os.ReadFile(dest)
	if err != nil {
		return "", fmt.Errorf("%s: leer %s: %w", c.Name, dest, err)
	}
	var doc map[string]any
	if err := json.Unmarshal(disk, &doc); err != nil {
		return "", fmt.Errorf("%s: settings.json existente no es JSON válido; fusión abortada, no se cambió nada: %v", c.Name, err)
	}
	rendered, _, err := RenderSettings(fsys, c, home, opts.ProbePython())
	if err != nil {
		return "", fmt.Errorf("%s: renderizar la plantilla: %w", c.Name, err)
	}
	var plantilla map[string]any
	if err := json.Unmarshal(rendered, &plantilla); err != nil {
		return "", fmt.Errorf("%s: la plantilla renderizada no es JSON válido: %v", c.Name, err)
	}
	hooksExistentes, _ := doc["hooks"].(map[string]any)
	if hooksExistentes == nil {
		hooksExistentes = map[string]any{}
	}
	existentes := 0
	for _, raw := range hooksExistentes {
		if lista, ok := raw.([]any); ok {
			existentes += len(lista)
		}
	}
	var añadidos []string
	for event, rawGrupo := range plantillaHooks(plantilla) {
		grupo, ok := rawGrupo.([]any)
		if !ok {
			continue
		}
		lista, _ := hooksExistentes[event].([]any)
		var listaNueva []any
		for _, te := range grupo {
			em, ok := te.(map[string]any)
			if !ok {
				continue
			}
			if entradaPresente(lista, em) {
				continue
			}
			listaNueva = append(listaNueva, em)
			añadidos = append(añadidos, fmt.Sprintf("%s%s → %s", event, etiquetaMatcher(em), HookScriptName(comandoDe(em))))
		}
		if len(listaNueva) > 0 {
			hooksExistentes[event] = append(lista, listaNueva...)
		}
	}
	if len(añadidos) == 0 {
		if opts.MergeHooksReport != nil {
			opts.MergeHooksReport(nil, existentes)
		}
		return "", nil
	}
	if _, ok := doc["hooks"].(map[string]any); !ok {
		doc["hooks"] = hooksExistentes
	}
	bk, dedup, err := backup(dest, "backup", now, BackupSourceInstall, opts)
	if err != nil {
		return "", err
	}
	if dedup {
		// El respaldo más reciente ya preserva este contenido: eliminar
		// el destino para que la escritura lo reemplace completo, mismo
		// patrón que Install. RemoveAll es idempotente y el archivo puede
		// estar sostenido un instante por otro proceso (T12).
		if err := retryFS(func() error { return os.RemoveAll(dest) }); err != nil {
			return "", fmt.Errorf("%s: %w", c.Name, err)
		}
	}
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return "", fmt.Errorf("%s: serializar el settings fusionado: %w", c.Name, err)
	}
	// writeDest es temporal + rename: jamás queda un settings a medio
	// escribir (idempotente ante reintentos, T12).
	if err := retryFS(func() error { return writeDest(dest, bytes.NewReader(append(raw, '\n'))) }); err != nil {
		return "", fmt.Errorf("%s: escribir %s: %w", c.Name, dest, err)
	}
	if perr := opts.PruneDest(dest, BackupSourceInstall); perr != nil {
		opts.warnf("poda de %s: %v", dest, perr)
	}
	if opts.MergeHooksReport != nil {
		opts.MergeHooksReport(añadidos, existentes)
	}
	return bk, nil
}

// plantillaHooks extrae el bloque hooks de la plantilla renderizada
// (defensivo: una forma inesperada no aporta entradas).
func plantillaHooks(doc map[string]any) map[string]any {
	hooks, _ := doc["hooks"].(map[string]any)
	return hooks
}

// entradaPresente informa si la lista de entradas de un evento ya
// declara la entrada de la plantilla: mismo matcher (ausente y vacío
// equivalen) y una de sus hooks con el comando EXACTO.
func entradaPresente(lista []any, plantilla map[string]any) bool {
	wantMatcher, _ := plantilla["matcher"].(string)
	wantComando := comandoDe(plantilla)
	for _, e := range lista {
		em, ok := e.(map[string]any)
		if !ok {
			continue
		}
		matcher, _ := em["matcher"].(string)
		if matcher != wantMatcher {
			continue
		}
		hs, _ := em["hooks"].([]any)
		for _, h := range hs {
			hm, ok := h.(map[string]any)
			if !ok {
				continue
			}
			if cmd, _ := hm["command"].(string); cmd == wantComando {
				return true
			}
		}
	}
	return false
}

// comandoDe devuelve el comando del primer hook con comando no vacío
// de una entrada (las de la plantilla traen exactamente uno).
func comandoDe(entrada map[string]any) string {
	hs, _ := entrada["hooks"].([]any)
	for _, h := range hs {
		hm, ok := h.(map[string]any)
		if !ok {
			continue
		}
		if cmd, _ := hm["command"].(string); cmd != "" {
			return cmd
		}
	}
	return ""
}

// etiquetaMatcher formatea el matcher de una entrada para el informe:
// "[Bash]" o vacío cuando no declara matcher.
func etiquetaMatcher(entrada map[string]any) string {
	if m, ok := entrada["matcher"].(string); ok && m != "" {
		return "[" + m + "]"
	}
	return ""
}

// fixPerms reaplica filePerm a los archivos ya idénticos en disco.
func fixPerms(fsys fs.FS, c catalog.Component, dest string) {
	if c.Kind != catalog.KindDir {
		if info, err := os.Stat(dest); err == nil && !info.IsDir() {
			_ = os.Chmod(dest, filePerm(dest))
		}
		return
	}
	_ = fs.WalkDir(fsys, c.Source, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, rerr := filepath.Rel(c.Source, path)
		if rerr != nil {
			return nil
		}
		target := filepath.Join(dest, rel)
		if info, serr := os.Stat(target); serr == nil && !info.IsDir() {
			_ = os.Chmod(target, filePerm(target))
		}
		return nil
	})
}

func filePerm(name string) os.FileMode {
	// .cmd: el despachador de hooks (T4) corre por exec directo en POSIX
	// y cmd.exe no necesita el bit en Windows; mismo 0755 que .sh/.py.
	if strings.HasSuffix(name, ".sh") || strings.HasSuffix(name, ".py") || strings.HasSuffix(name, ".cmd") {
		return 0o755
	}
	return 0o644
}

// writeRendered escribe un componente KindSettings tras renderizar sus
// placeholders (T26): {{PERFECKCODE_CLAUDE_HOME}} → el claude home real
// con barras forward (bash en Windows las acepta) y
// {{PERFECKCODE_PYTHON}} → el intérprete que resuelve el probe. Si el
// probe falla, el render degrada (T28): los hooks cuyo comando necesita
// Python se omiten del bloque hooks, los hooks de shell se conservan y
// se devuelven sus nombres para que el llamador avise; nunca se escribe
// un comando roto en settings.json.
func writeRendered(fsys fs.FS, c catalog.Component, dest, home string, probe func() (string, error)) ([]byte, []string, error) {
	rendered, omitidos, err := RenderSettings(fsys, c, home, probe)
	if err != nil {
		return nil, nil, err
	}
	// writeDest es temporal + rename: repetir la escritura completa con
	// un lector nuevo sobre los bytes ya en memoria es idempotente (T12).
	if err := retryFS(func() error {
		return writeDest(dest, bytes.NewReader(rendered))
	}); err != nil {
		return nil, nil, err
	}
	// Los bytes renderizados vuelven: son exactamente lo escrito, así
	// que el llamador registra la huella sin releer el destino.
	return rendered, omitidos, nil
}

// RenderSettings renderiza la plantilla de un componente KindSettings
// contra el home destino. La comparten el instalador (escribir) y
// doctor (comparar lo instalado contra la plantilla RENDERIZADA, nunca
// la cruda: un install correcto debe verificar verde). Segundo valor:
// los hooks omitidos porque el probe no resolvió {{PERFECKCODE_PYTHON}}
// (T28); vacío si el intérprete se resolvió. Con el probe en fallo,
// doctor debe comparar contra el MISMO render degradado para que un
// install sin Python verifique verde. El home se resuelve ABSOLUTO
// (absBestEffort) antes de sustituir {{PERFECKCODE_CLAUDE_HOME}}, con
// barras forward: un --home relativo jamás deja comandos de hook
// relativos en settings.json.
func RenderSettings(fsys fs.FS, c catalog.Component, home string, probe func() (string, error)) ([]byte, []string, error) {
	raw, err := fs.ReadFile(fsys, c.Source)
	if err != nil {
		return nil, nil, err
	}
	claudeHome := filepath.ToSlash(filepath.Join(absBestEffort(home), ".claude"))
	out := bytes.ReplaceAll(raw, []byte("{{PERFECKCODE_CLAUDE_HOME}}"), []byte(claudeHome))
	var omitidos []string
	if bytes.Contains(out, []byte("{{PERFECKCODE_PYTHON}}")) {
		if probe == nil {
			probe = DefaultPythonProbe
		}
		py, perr := probe()
		if perr == nil {
			out = bytes.ReplaceAll(out, []byte("{{PERFECKCODE_PYTHON}}"), []byte(py))
		} else {
			// T28: sin intérprete no se aborta el install. Se omiten
			// solo los hooks cuyo comando necesita Python; los hooks de
			// shell quedan cableados y se informan los omitidos.
			out, omitidos, err = dropHooksQueNecesitanPython(c, out)
			if err != nil {
				return nil, nil, err
			}
		}
	}
	if i := bytes.Index(out, []byte("{{")); i >= 0 {
		fin := bytes.Index(out[i:], []byte("}}"))
		if fin < 0 {
			return nil, nil, fmt.Errorf("%s: placeholder sin cerrar en %s", c.Name, c.Source)
		}
		return nil, nil, fmt.Errorf("%s: placeholder desconocido %s en %s", c.Name, out[i:i+fin+2], c.Source)
	}
	return out, omitidos, nil
}

// dropHooksQueNecesitanPython quita del bloque hooks las entradas cuyo
// comando contiene {{PERFECKCODE_PYTHON}} y devuelve los nombres de los
// hooks omitidos (el script que ejecutaba cada comando, T28). La
// plantilla debe ser JSON válido: cualquier otra forma queda como
// fallo del render, nunca como settings roto.
func dropHooksQueNecesitanPython(c catalog.Component, out []byte) ([]byte, []string, error) {
	var doc map[string]any
	if err := json.Unmarshal(out, &doc); err != nil {
		return nil, nil, fmt.Errorf("%s: la plantilla no es JSON válido: %v", c.Name, err)
	}
	hooks, ok := doc["hooks"].(map[string]any)
	if !ok {
		return out, nil, nil // sin bloque hooks: nada que degradar
	}
	var omitidos []string
	for event, raw := range hooks {
		entries, ok := raw.([]any)
		if !ok {
			continue
		}
		var quedan []any
		for _, e := range entries {
			em, ok := e.(map[string]any)
			if !ok {
				quedan = append(quedan, e)
				continue
			}
			hs, ok := em["hooks"].([]any)
			if !ok {
				quedan = append(quedan, e)
				continue
			}
			var hooksQuedan []any
			for _, h := range hs {
				hm, ok := h.(map[string]any)
				if !ok {
					hooksQuedan = append(hooksQuedan, h)
					continue
				}
				cmd, _ := hm["command"].(string)
				if strings.Contains(cmd, "{{PERFECKCODE_PYTHON}}") {
					omitidos = append(omitidos, HookScriptName(cmd))
					continue
				}
				hooksQuedan = append(hooksQuedan, h)
			}
			if len(hooksQuedan) == 0 {
				continue // entrada sin hooks restantes: fuera
			}
			em["hooks"] = hooksQuedan
			quedan = append(quedan, em)
		}
		if len(quedan) == 0 {
			delete(hooks, event) // evento sin hooks restantes: fuera
			continue
		}
		hooks[event] = quedan
	}
	if len(hooks) == 0 {
		delete(doc, "hooks")
	}
	re, err := json.Marshal(doc)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: no se pudo serializar el render degradado: %v", c.Name, err)
	}
	return re, omitidos, nil
}

// HookScriptName identifica el hook de un comando por su script: el
// último token del comando (el intérprete va primero). Lo comparten
// installer (omitidos del render) y doctor (avisos de wiring).
func HookScriptName(cmd string) string {
	fields := strings.Fields(cmd)
	if len(fields) == 0 {
		return cmd
	}
	return filepath.Base(fields[len(fields)-1])
}

// copyFile copia source (en el embed) a dest. La usa el resto de las
// copias de archivo que no necesitan la huella del contenido (p. ej. la
// fusión de hooks no; los llamadores que registran la huella usan
// copyFileHashed para no releer el destino).
func copyFile(fsys fs.FS, source, dest string) error {
	_, err := copyFileHashed(fsys, source, dest)
	return err
}

// copyFileHashed copia source (en el embed) a dest y devuelve la huella
// sha256 de los bytes escritos, calculada al leer la fuente: el que
// registra la huella en el estado no necesita releer el destino. La
// escritura sigue atómica y con reintento (writeDest); repetirla con
// los bytes ya en memoria es idempotente, igual que antes (T12).
func copyFileHashed(fsys fs.FS, source, dest string) ([32]byte, error) {
	raw, err := fs.ReadFile(fsys, source)
	if err != nil {
		return [32]byte{}, err
	}
	if err := retryFS(func() error { return writeDest(dest, bytes.NewReader(raw)) }); err != nil {
		return [32]byte{}, err
	}
	return sha256.Sum256(raw), nil
}

// writeDest escribe atómico: temporal en el mismo dir + rename, para que
// un fallo a mitad de copia nunca deje un destino truncado (journal simple
// del instalador, como el mutation journal de gentle-ai).
func writeDest(dest string, in io.Reader) error {
	tmp := fmt.Sprintf("%s.tmp-%d", dest, os.Getpid())
	for i := 1; ; i++ {
		out, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, filePerm(dest))
		if err == nil {
			if _, err := io.Copy(out, in); err != nil {
				out.Close()
				os.Remove(tmp)
				return err
			}
			if err := out.Close(); err != nil {
				os.Remove(tmp)
				return err
			}
			if err := os.Rename(tmp, dest); err != nil {
				os.Remove(tmp)
				return err
			}
			return nil
		}
		if !os.IsExist(err) {
			return err
		}
		tmp = fmt.Sprintf("%s.tmp-%d-%d", dest, os.Getpid(), i)
	}
}

// ComponentEqual compara por contenido (sha256) el destino con la fuente
// del embed: mismo conjunto de archivos y mismos bytes. Lo comparten el
// instalador (saltar idénticos) y doctor (verificar lo instalado).
func ComponentEqual(fsys fs.FS, c catalog.Component, dest string) bool {
	if c.Kind == catalog.KindDir {
		want, err := hashTreeEmbed(fsys, c.Source)
		if err != nil {
			return false
		}
		return componentEqualCon(c, dest, want)
	}
	src, err1 := fs.ReadFile(fsys, c.Source)
	dst, err2 := os.ReadFile(dest)
	return err1 == nil && err2 == nil && bytes.Equal(src, dst)
}

// componentEqualCon compara un componente KindDir contra un árbol embed
// YA calculado (la caché de Install): solo relee el destino. Mismas
// reglas que ComponentEqual: destino ilegible o de otra forma → falso.
func componentEqualCon(c catalog.Component, dest string, want map[string][32]byte) bool {
	got, err := hashTreeDisk(dest)
	return err == nil && len(want) == len(got) && mapsEqual(want, got)
}

// DirDiff compara un dir gestionado (componente KindDir) contra el embed
// y devuelve tres conjuntos de rutas relativas y ordenadas:
//
//   - faltan: en el embed y NO en el disco.
//   - cambiados: en ambos, con bytes distintos (sha256).
//   - extra: en el disco y NO en el embed — archivos del usuario dentro
//     del dir gestionado. No son corrupción: un install los mueve al
//     respaldo y doctor los avisa (los que PerfeckCode instaló siguen
//     fallando si faltan o cambiaron).
//
// Lo comparten el instalador (avisar los extra antes de reemplazar el
// dir) y doctor (verificar lo instalado por conjuntos). Un destino que
// no existe reporta TODO el embed como faltan y nada extra. Otros
// errores de lectura (destino ilegible, symlink colgante) vuelven como
// error: sin lectura no hay comparación, y el llamador degrada al
// comportamiento de ComponentEqual (falso).
func DirDiff(fsys fs.FS, c catalog.Component, dest string) (faltan, cambiados, extra []string, err error) {
	if c.Kind != catalog.KindDir {
		return nil, nil, nil, fmt.Errorf("%s: DirDiff solo aplica a componentes KindDir", c.Name)
	}
	want, werr := hashTreeEmbed(fsys, c.Source)
	if werr != nil {
		return nil, nil, nil, werr
	}
	return dirDiffCon(c, dest, want)
}

// dirDiffCon aplica la comparación de DirDiff contra un árbol embed YA
// calculado (la caché de Install). Mismos conjuntos y mismos errores:
// un destino inexistente reporta TODO el embed como faltan, y otros
// errores de lectura del destino vuelven como error.
func dirDiffCon(c catalog.Component, dest string, want map[string][32]byte) (faltan, cambiados, extra []string, err error) {
	got, gerr := hashTreeDisk(dest)
	if gerr != nil {
		if _, lerr := os.Lstat(dest); os.IsNotExist(lerr) {
			for rel := range want {
				faltan = append(faltan, rel)
			}
			sort.Strings(faltan)
			return faltan, nil, nil, nil
		}
		return nil, nil, nil, gerr
	}
	for rel, wantHash := range want {
		gotHash, ok := got[rel]
		switch {
		case !ok:
			faltan = append(faltan, rel)
		case gotHash != wantHash:
			cambiados = append(cambiados, rel)
		}
	}
	for rel := range got {
		if _, ok := want[rel]; !ok {
			extra = append(extra, rel)
		}
	}
	sort.Strings(faltan)
	sort.Strings(cambiados)
	sort.Strings(extra)
	return faltan, cambiados, extra, nil
}

func mapsEqual(a, b map[string][32]byte) bool {
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// hashTreeComposite compone la huella de un árbol ya calculado: las
// mismas líneas ordenadas "rel:hash\n" que PathHash arma sobre el
// árbol del disco. La comparten PathHash (árbol leído del disco) y el
// install (árbol de los bytes escritos, en memoria).
func hashTreeComposite(tree map[string][32]byte) string {
	rels := make([]string, 0, len(tree))
	for rel := range tree {
		rels = append(rels, rel)
	}
	sort.Strings(rels)
	var sb strings.Builder
	for _, rel := range rels {
		fmt.Fprintf(&sb, "%s:%x\n", rel, tree[rel])
	}
	composite := sha256.Sum256([]byte(sb.String()))
	return fmt.Sprintf("%x", composite)
}

// embedTreeCache memoiza, dentro de una corrida de install, el árbol
// hasheado de cada fuente embebida. La misma fuente alimenta varios
// destinos (el árbol `skills` va a .claude/skills, ~/.codex/skills y
// Antigravity/skills) y el mismo componente la usa dos veces (compare
// y DirDiff): sin caché cada destino rehasheaba el árbol completo.
// Vive solo dentro de la llamada a Install: no comparte estado entre
// corridas ni procesos.
type embedTreeCache map[string]map[string][32]byte

// tree devuelve el árbol hasheado de una fuente, calculándolo una vez.
// Una fuente ilegible no se cachea: cada llamada reintenta la lectura
// y vuelve a fallar con el mismo error.
func (cache embedTreeCache) tree(fsys fs.FS, source string) (map[string][32]byte, error) {
	if t, ok := cache[source]; ok {
		return t, nil
	}
	t, err := hashTreeEmbed(fsys, source)
	if err != nil {
		return nil, err
	}
	cache[source] = t
	return t, nil
}

func hashTreeEmbed(fsys fs.FS, root string) (map[string][32]byte, error) {
	out := map[string][32]byte{}
	err := fs.WalkDir(fsys, root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		out[rel] = sha256.Sum256(raw)
		return nil
	})
	return out, err
}

func hashTreeDisk(root string) (map[string][32]byte, error) {
	type tarea struct {
		rel  string
		path string
	}
	// El recorrido del árbol sigue secuencial (mismo orden que siempre);
	// solo la lectura y el sha256 de cada archivo se reparten entre un
	// pool acotado de workers. Lo dominan las lecturas de disco: el
	// mismo árbol `skills` se verifica desde disco 3 veces por corrida
	// (.claude, ~/.codex y Antigravity), y de nuevo en cada reinstalación
	// y en cada doctor. El resultado y los errores son los de la versión
	// secuencial: los errores se juzgan EN ORDEN de walk (el primero
	// gana) y las rutas ilegibles vuelven como error.
	var tareas []tarea
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		tareas = append(tareas, tarea{rel: rel, path: path})
		return nil
	})
	if err != nil {
		return nil, err
	}
	hashes := make([][32]byte, len(tareas))
	errs := make([]error, len(tareas))
	workers := runtime.GOMAXPROCS(0)
	if workers < 1 {
		workers = 1
	}
	if workers > len(tareas) {
		workers = len(tareas)
	}
	var siguiente atomic.Int64
	var wg sync.WaitGroup
	worker := func() {
		defer wg.Done()
		for {
			i := siguiente.Add(1) - 1
			if i >= int64(len(tareas)) {
				return
			}
			raw, rerr := os.ReadFile(tareas[i].path)
			if rerr != nil {
				errs[i] = rerr
				continue
			}
			hashes[i] = sha256.Sum256(raw)
		}
	}
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go worker()
	}
	wg.Wait()
	out := make(map[string][32]byte, len(tareas))
	for i, t := range tareas {
		if errs[i] != nil {
			return nil, errs[i] // el primero en orden de walk, igual que antes
		}
		out[t.rel] = hashes[i]
	}
	return out, nil
}

// copyDirHashed copia recursivamente source (en el embed) a dest y
// devuelve el árbol de huellas de los bytes escritos: cada archivo se
// hashea una vez, al leerlo de la fuente, así que el que registra la
// huella del destino en el estado no relee el árbol copiado. El árbol
// devuelto es el contenido EXACTO del destino tras la copia (el destino
// parte vacío: el respaldo movió o la dedup eliminó el árbol previo).
func copyDirHashed(fsys fs.FS, source, dest string) (map[string][32]byte, error) {
	out := map[string][32]byte{}
	err := fs.WalkDir(fsys, source, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dest, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		sum, err := copyFileHashed(fsys, path, target)
		if err != nil {
			return err
		}
		out[rel] = sum
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
