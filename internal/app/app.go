// Paquete app: despacho de comandos del CLI perfeckcode.
//
// Comandos: install, doctor, verify, uninstall, version, help.
// Es el equivalente en Go de install.ps1/install.sh (install), los
// scripts doctor.* (doctor/verify) y uninstall.* (uninstall).
package app

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/tontojil/perfeckcode/internal/assets"
	"github.com/tontojil/perfeckcode/internal/catalog"
	"github.com/tontojil/perfeckcode/internal/doctor"
	"github.com/tontojil/perfeckcode/internal/installer"
	"github.com/tontojil/perfeckcode/internal/uninstall"
	"github.com/tontojil/perfeckcode/internal/upgrade"
)

// Version la fija main vía -ldflags -X (mismo patrón que gentle-ai).
var Version = "dev"

// pythonProbe permite a los tests inyectar la resolución del intérprete
// de hooks Python (T28, hermético); nil usa DefaultPythonProbe.
var pythonProbe func() (string, error)

// upgradeOpts permite a los tests herméticos apuntar el comando upgrade a
// un servidor fake (BaseURL) y fijar la ruta del ejecutable (ExePath;
// vacía: os.Executable). Los demás campos los completa runUpgrade.
var upgradeOpts = func() upgrade.Options { return upgrade.Options{} }

const usage = `perfeckcode - instalador de PerfeckCode (agentes, skills y reglas)

Uso:
  perfeckcode install [--version v1|v2] [--home DIR] [--opencode-dir DIR] [--codex-dir DIR] [--antigravity-dir DIR] [--merge-hooks]
  perfeckcode doctor  [--version v1|v2] [--home DIR] [--opencode-dir DIR] [--codex-dir DIR] [--antigravity-dir DIR] [--installed]
  perfeckcode verify
  perfeckcode uninstall [--home DIR] [--opencode-dir DIR] [--codex-dir DIR] [--antigravity-dir DIR] [--delete]
  perfeckcode backups [--home DIR] [--opencode-dir DIR] [--codex-dir DIR] [--antigravity-dir DIR] [--prune[=N]]
  perfeckcode upgrade [--check] [--version vX.Y.Z] [--force]
  perfeckcode version
  perfeckcode help

install     Instala el perfil v1 (opencode actual) o v2 (OpenCode 2.0), más
            Claude Code, Codex (~/.codex o CODEX_HOME) y Antigravity
            (precedencia: --antigravity-dir; <home>/.gemini/config si hay
            --home explícito; $ANTIGRAVITY_CONFIG_DIR; el dir legado
            ~/.gemini/antigravity-cli solo si ya existe; ~/.gemini/config).
            Respalda lo existente como .backup-<fecha>; nunca sobrescribe
            ~/.claude/settings.json (lo crea desde la plantilla si falta,
            create-only). Con retención automática: cada destino conserva
            como máximo 5 respaldos .backup-* (se eliminan siempre los más
            viejos, jamás uno fijado con "pinned": true en su
            manifest.json) y si el contenido a respaldar es idéntico al del
            respaldo más reciente no se crea otro árbol. Sin intérprete
            Python (python3/python/py) el install NO aborta: omite con un
            aviso los hooks que lo necesitan (exit 0) y deja cableados los
            demás. T10: registra lo instalado en <home>/.perfeckcode/state.json
            (estado versionado con los destinos resueltos, la versión de
            la herramienta, el perfil y la huella sha256 de cada ruta
            escrita), de forma atómica y tras cada componente: si el
            install se interrumpe, volver a ejecutarlo reanuda en vez de
            empezar de cero. Un lock <home>/.perfeckcode/install.lock
            rechaza un segundo install/uninstall simultáneo sobre los
            mismos destinos con un mensaje claro (un lock huérfano, sin latido reciente, se recupera solo). Un destino
            que YA es un enlace simbólico (no solo un padre simbólico) se
            rechaza con error. Si ~/.codex/config.toml ya existe y define
            mcp_servers en forma inline o punteada, se rechaza la fusión
            con un aviso que nombra la tabla (el archivo queda intacto:
            create-only).
            --merge-hooks (opt-in): cuando settings.json YA existe, añade
            los 6 hooks de PerfeckCode que falten sin tocar ninguna
            entrada del usuario — jamás elimina, reordena ni reescribe
            una entrada existente, incluidas las que apuntan a archivos
            que no existen — y lo informa (qué se añadió y qué quedó
            intacto). Respalda el archivo primero con la convención
            <ruta>.backup-<fecha> y la misma retención, y escribe de
            forma atómica (temporal + rename). Es idempotente: una
            segunda corrida no añade nada y lo dice. Un settings.json
            que no es JSON válido aborta con el error de parseo y no
            cambia nada. Sin el flag, un settings.json existente queda
            intacto (create-only) y el install avisa de una línea que la
            opción existe para cablear los hooks.
doctor      Verifica el contenido embebido; con --installed compara además
            el home destino contra el embed y revisa los hooks declarados
            en <home>/.claude/settings.json: cada comando debe apuntar a
            un archivo existente (fallo si falta la ruta) y un settings
            sin bloque hooks es aviso, no fallo. Con un estado de
            instalación válido (<home>/.perfeckcode/state.json) verifica
            SOLO el perfil y los destinos que install registró (el perfil
            grabado manda: tras un install de un solo perfil, verde sin
            exigir los componentes del otro); sin estado legible degrada
            al catálogo completo del perfil con un aviso que nombra la
            causa (estado ausente o ilegible), y --version pinnear el
            perfil esperado (v1/v2) por encima del estado o del defecto.
            Un hook omitido por
            falta de Python es aviso con la remediación (settings.json es
            create-only: borrarlo y reinstalar), no un fallo. Resuelve
            Antigravity con la misma precedencia que install
            (--antigravity-dir; --home explícito gana a
            $ANTIGRAVITY_CONFIG_DIR).
verify      Alias de doctor; acepta los mismos flags (incluido --installed).
uninstall   Retira lo instalado a .uninstall-<fecha> (o --delete para borrar),
            resolviendo Antigravity con la misma precedencia que install.
            No toca settings.json ni los respaldos .backup-*. T8/T10: con
            un estado válido (<home>/.perfeckcode/state.json) retira SOLO
            las rutas registradas cuyo contenido coincide con la huella
            sha256 grabada en el install: lo modificado desde el install
            se informa y se deja en su lugar, y los archivos extranjeros
            jamás se tocan. Sin estado válido (o corrupto) degrada al
            comportamiento de catálogo con un aviso en voz alta (los
            destinos del catálogo pueden incluir archivos creados o
            modificados por el usuario). Con la misma retención
            automática: cada destino conserva como máximo 5 árboles
            .uninstall-* (se eliminan los más viejos; los .backup-*
            quedan intactos). El mismo lock de install rechaza
            operaciones simultáneas sobre los mismos destinos.
backups     Lista los respaldos .backup-<fecha> y los árboles reversibles
            .uninstall-<fecha> de los destinos resueltos (misma precedencia
            que install). Con --prune poda: sin valor deja la retención por
            defecto (5 por destino y familia; se eliminan siempre los más
            viejos y jamás un respaldo fijado con "pinned": true en su
            manifest.json); --prune=N deja N por familia y --prune=0
            elimina todos los no fijados.
upgrade     Busca la última release en GitHub (tontojil/PerfeckCode) y
            reemplaza el binario en ejecución. Descarga el artefacto
            perfeckcode_<os>_<arch> (.tar.gz; .zip en Windows, el naming
            de .goreleaser.yaml) junto a checksums.txt y verifica el
            sha256 ANTES de extraer: si no coincide, aborta nombrando
            ambas sumas; extrae únicamente el binario (rechaza rutas
            absolutas, ".." y cualquier miembro ajeno; README.md y
            LICENSE son los únicos extras tolerados y no se extraen).
            Reemplazo atómico: escritura temporal + fsync + rename; en
            Windows mueve el binario en ejecución a <exe>.old, entra el
            nuevo y limpia el .old en la siguiente ejecución. Conserva
            una copia del binario anterior en <exe>.previous-<versión>
            (retención: 5, se eliminan siempre las más viejas). --check
            informa la versión actual y la última sin escribir nada;
            --version vX.Y.Z fija el destino; --force permite reinstalar
            o degradar; con versión "dev" exige --force. Si el ejecutable
            no es modificable (gestor de paquetes) imprime el comando
            exacto a usar en su lugar y no intenta nada. Los artefactos
            se verifican por sha256 de checksums.txt, pero
            NO están firmados criptográficamente.
`

// Run ejecuta el CLI y devuelve el código de salida.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 1
	}
	cmd, rest := args[0], args[1:]
	switch cmd {
	case "install":
		return runInstall(rest, stdout, stderr)
	case "doctor", "verify":
		return runDoctor(cmd, rest, stdout, stderr)
	case "uninstall":
		return runUninstall(rest, stdout, stderr)
	case "backups":
		return runBackups(rest, stdout, stderr)
	case "upgrade":
		return runUpgrade(rest, stdout, stderr)
	case "version", "--version", "-v":
		if len(rest) > 0 {
			fmt.Fprintf(stderr, "argumento no reconocido: %s\n\n%s", rest[0], usage)
			return 1
		}
		fmt.Fprintf(stdout, "perfeckcode %s\n", Version)
		return 0
	case "help", "--help", "-h":
		if len(rest) > 0 {
			fmt.Fprintf(stderr, "argumento no reconocido: %s\n\n%s", rest[0], usage)
			return 1
		}
		fmt.Fprint(stdout, usage)
		return 0
	default:
		fmt.Fprintf(stderr, "comando no reconocido: %s\n\n%s", cmd, usage)
		return 1
	}
}

func newFlagSet(name string, stdout, stderr io.Writer) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	// Sin Usage automático: la ayuda curada se imprime según el caso en
	// parseOrHelp (stdout si fue -h explícito, stderr si hubo error).
	fs.Usage = func() {}
	return fs
}

// parseOrHelp parsea y resuelve la ayuda: -h explícito va a stdout con
// exit 0; un error de parseo va a stderr (error + usage) con exit 1.
// Devuelve (seguir, códigoSalida).
func parseOrHelp(fs *flag.FlagSet, args []string, stdout, stderr io.Writer) (bool, int) {
	err := fs.Parse(args)
	if err == nil {
		return true, 0
	}
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(stdout, usage)
		return false, 0
	}
	fmt.Fprint(stderr, usage)
	return false, 1
}

// rejectPositional rechaza args sobrantes tras Parse (p. ej. `install v2`
// instalaría v1 en silencio si nadie los mira).
func rejectPositional(fs *flag.FlagSet, stderr io.Writer) bool {
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "argumento no reconocido: %s\n\n%s", fs.Arg(0), usage)
		return true
	}
	return false
}

// pruneFlag acepta --prune (retención por defecto), --prune=N (N por
// destino y familia) y --prune=0 (eliminar todos los no fijados).
// IsBoolFlag permite --prune sin valor; con valor hay que usar =.
type pruneFlag struct {
	set  bool
	keep int
}

func (f *pruneFlag) String() string {
	if !f.set {
		return ""
	}
	return strconv.Itoa(f.keep)
}

func (f *pruneFlag) Set(s string) error {
	f.set = true
	if s == "true" {
		f.keep = installer.DefaultRetentionCount
		return nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return fmt.Errorf("--prune admite un entero >= 0 o ningún valor (retención por defecto %d)", installer.DefaultRetentionCount)
	}
	f.keep = n
	return nil
}

func (f *pruneFlag) IsBoolFlag() bool { return true }

// runBackups lista (y con --prune poda) los respaldos y árboles
// reversibles de los destinos resueltos con la misma precedencia que
// install/uninstall. El listado imprime exactamente las rutas que la
// poda considera.
func runBackups(args []string, stdout, stderr io.Writer) int {
	fs := newFlagSet("backups", stdout, stderr)
	home := fs.String("home", "", "home destino (defecto: home del usuario)")
	ocDir := fs.String("opencode-dir", "", "dir de configuración de opencode")
	codexDir := fs.String("codex-dir", "", "dir de Codex (defecto: CODEX_HOME o ~/.codex)")
	agDir := fs.String("antigravity-dir", "", "dir de Antigravity (misma resolución que install)")
	prune := &pruneFlag{}
	fs.Var(prune, "prune", "podar: sin valor usa la retención por defecto (5 por destino y familia); --prune=N deja N; --prune=0 elimina los no fijados")
	if ok, code := parseOrHelp(fs, args, stdout, stderr); !ok {
		return code
	}
	if rejectPositional(fs, stderr) {
		return 1
	}
	opts := installer.Options{Home: *home, OpenCodeDir: *ocDir, CodexDir: *codexDir, AntigravityDir: *agDir}
	h, oc, cx, err := opts.Resolve()
	if err != nil {
		fmt.Fprintf(stderr, "ERROR: %v\n", err)
		return 1
	}
	ag := installer.ResolveAntigravityDir(h, opts.AntigravityDir, opts.Home != "")
	// Destinos únicos de todo el catálogo, en orden del catálogo (v1 y v2
	// comparten destinos de opencode: no listar dos veces).
	var dests []string
	vistos := map[string]bool{}
	for _, c := range catalog.All() {
		dest := installer.TargetAbsWith(c, h, oc, cx, ag)
		if vistos[dest] {
			continue
		}
		vistos[dest] = true
		dests = append(dests, dest)
	}
	if prune.set {
		return podarBackups(dests, prune.keep, stdout, stderr)
	}
	total := 0
	for _, dest := range dests {
		entries, err := installer.ListBackups(dest)
		if err != nil {
			fmt.Fprintf(stderr, "ERROR: %v\n", err)
			return 1
		}
		for _, e := range entries {
			etiqueta := "Respaldo"
			if e.Source == installer.BackupSourceUninstall {
				etiqueta = "Reversible"
			}
			anot := ""
			if e.Pinned {
				anot = " (fijado)"
			}
			fmt.Fprintf(stdout, "%s: %s%s\n", etiqueta, e.Path, anot)
			total++
		}
	}
	if total == 0 {
		fmt.Fprintln(stdout, "Sin respaldos .backup-* ni .uninstall-* para los destinos resueltos.")
	}
	return 0
}

// podarBackups poda ambas familias de cada destino con el conteo pedido
// e informa lo eliminado. Un fallo de poda por respaldo es aviso; solo
// un error de listado aborta.
func podarBackups(dests []string, keep int, stdout, stderr io.Writer) int {
	familias := []installer.BackupSource{installer.BackupSourceInstall, installer.BackupSourceUninstall}
	for _, dest := range dests {
		for _, source := range familias {
			removed, avisos, err := installer.Prune(dest, source, keep)
			for _, aviso := range avisos {
				fmt.Fprintf(stdout, "AVISO: %s\n", aviso)
			}
			if err != nil {
				fmt.Fprintf(stderr, "ERROR: %v\n", err)
				return 1
			}
			for _, r := range removed {
				fmt.Fprintf(stdout, "Podado: %s\n", r)
			}
		}
	}
	return 0
}

// runUpgrade resuelve la última release y reemplaza el binario (o solo
// informa con --check). Los flags van sobre las opciones inyectadas de
// los tests; el resto es todo del paquete upgrade.
func runUpgrade(args []string, stdout, stderr io.Writer) int {
	fs := newFlagSet("upgrade", stdout, stderr)
	check := fs.Bool("check", false, "informar versión actual y última sin cambiar nada")
	target := fs.String("version", "", "fijar la versión destino (p. ej. v1.2.3)")
	force := fs.Bool("force", false, "permitir reinstalar o degradar")
	if ok, code := parseOrHelp(fs, args, stdout, stderr); !ok {
		return code
	}
	if rejectPositional(fs, stderr) {
		return 1
	}
	opts := upgradeOpts()
	// Current: lo fija main vía -ldflags; los tests lo pueden inyectar.
	if opts.Current == "" {
		opts.Current = Version
	}
	opts.Check = *check
	opts.Target = *target
	opts.Force = *force
	opts.Stdout, opts.Stderr = stdout, stderr
	if err := upgrade.Run(opts); err != nil {
		fmt.Fprintf(stderr, "ERROR: %v\n", err)
		return 1
	}
	return 0
}

func runInstall(args []string, stdout, stderr io.Writer) int {
	fs := newFlagSet("install", stdout, stderr)
	version := fs.String("version", "v1", "perfil a instalar: v1 o v2")
	home := fs.String("home", "", "home destino (defecto: home del usuario)")
	ocDir := fs.String("opencode-dir", "", "dir de configuración de opencode")
	codexDir := fs.String("codex-dir", "", "dir de Codex (defecto: CODEX_HOME o ~/.codex)")
	agDir := fs.String("antigravity-dir", "", "dir de Antigravity (defecto: ANTIGRAVITY_CONFIG_DIR, el dir legado ~/.gemini/antigravity-cli si ya existe, o ~/.gemini/config)")
	mergeHooks := fs.Bool("merge-hooks", false, "con settings.json existente: añade los 6 hooks de PerfeckCode que falten sin tocar sus entradas (respalda antes; idempotente)")
	if ok, code := parseOrHelp(fs, args, stdout, stderr); !ok {
		return code
	}
	if rejectPositional(fs, stderr) {
		return 1
	}
	plan, err := catalog.Plan(normalizeVersion(*version))
	if err != nil {
		fmt.Fprintf(stderr, "ERROR: %v\n", err)
		return 1
	}
	backups, omitidos, err := installer.Install(assets.FS, plan, installer.Options{Home: *home, OpenCodeDir: *ocDir, CodexDir: *codexDir, AntigravityDir: *agDir, ToolVersion: Version, Profile: normalizeVersion(*version), PythonProbe: pythonProbe,
		MergeHooks: *mergeHooks,
		MergeHooksReport: func(añadidos []string, existentes int) {
			informarFusionHooks(stdout, añadidos, existentes)
		},
		Warn: func(aviso string) { fmt.Fprintf(stdout, "AVISO: %s\n", aviso) }})
	if err != nil {
		// Respaldos creados antes del fallo, luego el error: orden claro.
		for _, b := range backups {
			fmt.Fprintf(stdout, "Respaldo: %s\n", b)
		}
		fmt.Fprintf(stderr, "ERROR: %v\n", err)
		return 1
	}
	for _, b := range backups {
		fmt.Fprintf(stdout, "Respaldo: %s\n", b)
	}
	avisoHooksSinPython(stdout, omitidos)
	fmt.Fprintf(stdout, "Listo. Reinicie opencode, Claude Code, Codex y Antigravity y pruebe: @depurador hola\n")
	return 0
}

// avisoHooksSinPython informa los hooks omitidos por falta de
// intérprete Python (T28): install sigue exit 0, los hooks de shell
// quedaron cableados y los omitidos se pueden habilitar después
// (settings.json es create-only: borrarlo y reinstalar).
func avisoHooksSinPython(stdout io.Writer, omitidos []string) {
	if len(omitidos) == 0 {
		return
	}
	fmt.Fprintf(stdout, "AVISO: hooks omitidos porque no hay intérprete Python (python3, python o py en PATH): %s.\n"+
		"Los hooks de shell quedaron cableados. Para habilitar los omitidos después: instale Python, borre ~/.claude/settings.json y vuelva a ejecutar perfeckcode install (settings.json es create-only y nunca se sobrescribe).\n",
		strings.Join(omitidos, ", "))
}

// informarFusionHooks imprime exactamente qué añadió --merge-hooks y
// qué quedó intacto; con nada por añadir, lo dice (idempotencia).
func informarFusionHooks(stdout io.Writer, añadidos []string, existentes int) {
	if len(añadidos) == 0 {
		fmt.Fprintf(stdout, "Fusión de hooks: nada por añadir, los hooks de PerfeckCode ya estaban cableados (idempotente); %d entrada(s) existente(s) intactas.\n", existentes)
		return
	}
	fmt.Fprintln(stdout, "Fusión de hooks en settings.json:")
	for _, a := range añadidos {
		fmt.Fprintf(stdout, "  Añadido: %s\n", a)
	}
	fmt.Fprintf(stdout, "  Intactas: %d entrada(s) de hooks existentes (no se eliminó, reordenó ni reescribió ninguna).\n", existentes)
}

func runDoctor(name string, args []string, stdout, stderr io.Writer) int {
	fs := newFlagSet(name, stdout, stderr)
	version := fs.String("version", "", "perfil esperado con --installed: v1 o v2 (defecto: el perfil grabado en el estado de instalación; sin estado, v1)")
	home := fs.String("home", "", "home a verificar con --installed")
	ocDir := fs.String("opencode-dir", "", "dir de configuración de opencode")
	codexDir := fs.String("codex-dir", "", "dir de Codex (defecto: CODEX_HOME o ~/.codex)")
	agDir := fs.String("antigravity-dir", "", "dir de Antigravity (misma resolución que install: --home explícito, ANTIGRAVITY_CONFIG_DIR, el dir legado si ya existe, o ~/.gemini/config)")
	installed := fs.Bool("installed", false, "comparar también lo instalado en el home")
	if ok, code := parseOrHelp(fs, args, stdout, stderr); !ok {
		return code
	}
	if rejectPositional(fs, stderr) {
		return 1
	}
	problems := doctor.VerifyEmbed(assets.FS)
	if *installed {
		problems = append(problems, doctor.VerifyInstalled(assets.FS, *version,
			installer.Options{Home: *home, OpenCodeDir: *ocDir, CodexDir: *codexDir, AntigravityDir: *agDir, PythonProbe: pythonProbe})...)
	}
	var fallos []doctor.Problem
	for _, p := range problems {
		if p.Warning {
			// Los avisos no fallan el diagnóstico: informan, no bloquean.
			fmt.Fprintf(stdout, "AVISO: %s\n", p.Message)
			continue
		}
		fallos = append(fallos, p)
	}
	if len(fallos) > 0 {
		for _, p := range fallos {
			fmt.Fprintf(stderr, "FALLO: %s\n", p.Message)
		}
		return 1
	}
	if *installed {
		fmt.Fprintln(stdout, "Diagnóstico verde: el contenido embebido es válido y coincide con lo instalado.")
	} else {
		fmt.Fprintln(stdout, "Diagnóstico verde: el contenido embebido es válido.")
	}
	return 0
}

func runUninstall(args []string, stdout, stderr io.Writer) int {
	fs := newFlagSet("uninstall", stdout, stderr)
	home := fs.String("home", "", "home destino")
	ocDir := fs.String("opencode-dir", "", "dir de configuración de opencode")
	codexDir := fs.String("codex-dir", "", "dir de Codex (defecto: CODEX_HOME o ~/.codex)")
	agDir := fs.String("antigravity-dir", "", "dir de Antigravity (misma resolución que install: ANTIGRAVITY_CONFIG_DIR, legado si ya existe, o ~/.gemini/config)")
	del := fs.Bool("delete", false, "eliminar en vez de mover a .uninstall-<fecha>")
	if ok, code := parseOrHelp(fs, args, stdout, stderr); !ok {
		return code
	}
	if rejectPositional(fs, stderr) {
		return 1
	}
	removed, err := uninstall.Run(uninstall.Options{
		Options: installer.Options{Home: *home, OpenCodeDir: *ocDir, CodexDir: *codexDir, AntigravityDir: *agDir,
			Warn: func(aviso string) { fmt.Fprintf(stdout, "AVISO: %s\n", aviso) }},
		Delete: *del,
	})
	if err != nil {
		for _, r := range removed {
			fmt.Fprintf(stdout, "Retirado: %s\n", r)
		}
		fmt.Fprintf(stderr, "ERROR: %v\n", err)
		return 1
	}
	for _, r := range removed {
		fmt.Fprintf(stdout, "Retirado: %s\n", r)
	}
	fmt.Fprintln(stdout, "Desinstalado. settings.json y los respaldos .backup-* quedaron intactos.")
	return 0
}

func normalizeVersion(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "v2", "2":
		return "v2"
	case "v1", "1", "":
		return "v1"
	default:
		// Deja el valor original para que catalog.Plan reporte la versión no soportada.
		return strings.ToLower(strings.TrimSpace(v))
	}
}
