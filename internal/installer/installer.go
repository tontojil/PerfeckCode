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
	"strings"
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

// Resolve devuelve Home, OpenCodeDir y CodexDir efectivos.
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
	return filepath.Clean(home), filepath.Clean(oc), filepath.Clean(cx), nil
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

// backup mueve destino a su respaldo. Devuelve la ruta creada o "" si no había nada.
func backup(destino, sufijo string, t time.Time) (string, error) {
	if _, err := os.Lstat(destino); os.IsNotExist(err) {
		return "", nil
	}
	bk, err := uniqueBackup(destino, sufijo, t)
	if err != nil {
		return "", err
	}
	if err := os.Rename(destino, bk); err != nil {
		return "", fmt.Errorf("respaldar %s: %w", destino, err)
	}
	return bk, nil
}

// checkNoSymlink rechaza destinos cuyo padre (dentro del límite) sea un
// enlace simbólico: copiaría fuera del destino sin aviso. El límite es
// la raíz de la Route: el home para Claude, OpenCodeDir para opencode
// (puede vivir fuera del home vía XDG_CONFIG_HOME), CodexDir para Codex
// y el dir de Antigravity para su Route (puede vivir fuera vía env o
// flag).
func checkNoSymlink(destino, limite string) error {
	limite = filepath.Clean(limite)
	for dir := filepath.Dir(destino); ; dir = filepath.Dir(dir) {
		if info, err := os.Lstat(dir); err == nil && info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("destino con padre simbólico, instale manualmente: %s", dir)
		}
		if filepath.Clean(dir) == limite || filepath.Dir(dir) == dir {
			return nil
		}
	}
}

// Install instala el plan en opts. Devuelve los respaldos creados y
// los hooks omitidos por falta de intérprete Python (T28): el render
// degrada solo los hooks que lo necesitan y el llamador avisa; el
// install sigue exit 0 y create-only.
func Install(fsys fs.FS, plan []catalog.Component, opts Options) (backups []string, omitidosPython []string, err error) {
	home, ocDir, codexDir, err := opts.Resolve()
	if err != nil {
		return nil, nil, err
	}
	agDir := ResolveAntigravityDir(home, opts.AntigravityDir, opts.Home != "")
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}
	for _, c := range plan {
		dest := targetAbs(c, home, ocDir, codexDir, agDir)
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
		if c.Kind == catalog.KindSettings {
			switch _, err := os.Lstat(dest); {
			case err == nil:
				continue // settings.json existente: intacto, como install.ps1
			case !os.IsNotExist(err):
				// Nunca crear (ni pisar) ante un error ambiguo de lectura.
				return backups, omitidosPython, fmt.Errorf("%s: comprobar %s: %w", c.Name, dest, err)
			}
		} else if ComponentEqual(fsys, c, dest) {
			// Idéntico en contenido: no respaldar ni recopiar, pero sí
			// reaplicar permisos (un .sh/.py puede haber perdido el +x).
			fixPerms(fsys, c, dest)
			continue
		} else if bk, err := backup(dest, "backup", now); err != nil {
			return backups, omitidosPython, err
		} else if bk != "" {
			backups = append(backups, bk)
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return backups, omitidosPython, err
		}
		switch c.Kind {
		case catalog.KindDir:
			err = copyDir(fsys, c.Source, dest)
		case catalog.KindSettings:
			var omitidos []string
			omitidos, err = writeRendered(fsys, c, dest, home, opts.ProbePython())
			omitidosPython = append(omitidosPython, omitidos...)
		default:
			err = copyFile(fsys, c.Source, dest)
		}
		if err != nil {
			return backups, omitidosPython, fmt.Errorf("%s (%s -> %s): %w", c.Name, c.Source, dest, err)
		}
	}
	return backups, omitidosPython, nil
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
func writeRendered(fsys fs.FS, c catalog.Component, dest, home string, probe func() (string, error)) ([]string, error) {
	rendered, omitidos, err := RenderSettings(fsys, c, home, probe)
	if err != nil {
		return nil, err
	}
	return omitidos, writeDest(dest, bytes.NewReader(rendered))
}

// RenderSettings renderiza la plantilla de un componente KindSettings
// contra el home destino. La comparten el instalador (escribir) y
// doctor (comparar lo instalado contra la plantilla RENDERIZADA, nunca
// la cruda: un install correcto debe verificar verde). Segundo valor:
// los hooks omitidos porque el probe no resolvió {{PERFECKCODE_PYTHON}}
// (T28); vacío si el intérprete se resolvió. Con el probe en fallo,
// doctor debe comparar contra el MISMO render degradado para que un
// install sin Python verifique verde.
func RenderSettings(fsys fs.FS, c catalog.Component, home string, probe func() (string, error)) ([]byte, []string, error) {
	raw, err := fs.ReadFile(fsys, c.Source)
	if err != nil {
		return nil, nil, err
	}
	claudeHome := filepath.ToSlash(filepath.Join(home, ".claude"))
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

func copyFile(fsys fs.FS, source, dest string) error {
	in, err := fsys.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	return writeDest(dest, in)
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
		want, err1 := hashTreeEmbed(fsys, c.Source)
		got, err2 := hashTreeDisk(dest)
		return err1 == nil && err2 == nil && len(want) == len(got) && mapsEqual(want, got)
	}
	src, err1 := fs.ReadFile(fsys, c.Source)
	dst, err2 := os.ReadFile(dest)
	return err1 == nil && err2 == nil && bytes.Equal(src, dst)
}

func mapsEqual(a, b map[string][32]byte) bool {
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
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
	out := map[string][32]byte{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		out[rel] = sha256.Sum256(raw)
		return nil
	})
	return out, err
}

// copyDir copia recursivamente source (en el embed) a dest.
func copyDir(fsys fs.FS, source, dest string) error {
	return fs.WalkDir(fsys, source, func(path string, d fs.DirEntry, err error) error {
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
		in, err := fsys.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return writeDest(target, in)
	})
}
