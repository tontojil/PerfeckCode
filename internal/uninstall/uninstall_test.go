package uninstall_test

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/tontojil/perfeckcode/internal/assets"
	"github.com/tontojil/perfeckcode/internal/catalog"
	"github.com/tontojil/perfeckcode/internal/installer"
	"github.com/tontojil/perfeckcode/internal/uninstall"
)

// planReducido arma un plan SCOPED con los componentes pedidos, para
// que cada test pague solo el install que necesita para probar su punto:
// el install completo de los 4 destinos (con el árbol de skills × 3)
// es el camino que TestInstallIntoTempHome y el app-level
// TestRunFullCycle ya ejercitan de punta a punta; aquí cada test solo
// necesita un par de destinos para probar el ledger, la degradación o
// el reintento.
func planReducido(nombres ...string) []catalog.Component {
	var out []catalog.Component
	for _, n := range nombres {
		for _, c := range catalog.All() {
			if c.Name == n {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

// TestUninstallPodaSuFamiliaYDejaBackups (T9): tras un uninstall exitoso
// se poda la familia .uninstall-* de cada destino (los más viejos, hasta
// el conteo de retención) y la familia .backup-* queda intacta.
func TestUninstallPodaSuFamiliaYDejaBackups(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // hermético: sin env real
	home := t.TempDir()
	oc := filepath.Join(home, ".config", "opencode")
	agents := filepath.Join(oc, "agents")
	now := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	opts := installer.Options{Home: home, OpenCodeDir: oc, RetentionCount: 2,
		Now: now, PythonProbe: func() (string, error) { return "python3", nil }}
	plan := planReducido("opencode-v1-agents", "claude-settings")
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	// Familias sintéticas previas al uninstall: 3 árboles uninstall y 3
	// respaldos backup (si la poda tocara los backup, keep=2 los bajaría a 2).
	for _, s := range []string{"20260101-030405", "20260102-030405", "20260103-030405"} {
		for _, familia := range []string{"uninstall", "backup"} {
			if err := os.MkdirAll(agents+"."+familia+"-"+s, 0o755); err != nil {
				t.Fatal(err)
			}
		}
	}
	removed, err := uninstall.Run(uninstall.Options{Options: opts})
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) == 0 {
		t.Fatal("uninstall no retiró nada")
	}
	if _, err := os.Stat(agents); !os.IsNotExist(err) {
		t.Fatal("uninstall debió mover agents")
	}
	// Familia uninstall podada a keep=2: quedan el sintético más nuevo y
	// el árbol reversible recién creado.
	if n := cuentaFamiliaF(t, agents, "uninstall"); n != 2 {
		t.Fatalf("quedaron %d árboles uninstall, se esperaban 2", n)
	}
	if _, err := os.Stat(agents + ".uninstall-20260103-030405"); err != nil {
		t.Fatalf("debía sobrevivir el sintético más nuevo: %v", err)
	}
	if _, err := os.Stat(agents + ".uninstall-20260901-000000"); err != nil {
		t.Fatalf("falta el respaldo reversible recién creado: %v", err)
	}
	// Familia backup intacta: los tres sintéticos siguen.
	if n := cuentaFamiliaF(t, agents, "backup"); n != 3 {
		t.Fatalf("la poda de uninstall debió dejar la familia backup intacta, quedan %d", n)
	}
	for _, s := range []string{"20260101-030405", "20260102-030405", "20260103-030405"} {
		if _, err := os.Stat(agents + ".backup-" + s); err != nil {
			t.Fatalf("la poda de uninstall no debió tocar el backup %s: %v", s, err)
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "settings.json")); err != nil {
		t.Fatalf("uninstall no debe tocar settings.json: %v", err)
	}
}

// TestUninstallSoloLoDeHuellaCoincidente (T8/T10): con un estado válido,
// uninstall retira SOLO las rutas registradas cuya huella coincide; una
// ruta registrada que cambió desde el install queda en su lugar con un
// informe que la nombra, y un archivo extranjero jamás se toca.
func TestUninstallSoloLoDeHuellaCoincidente(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	oc := filepath.Join(home, ".config", "opencode")
	opts := installer.Options{Home: home, OpenCodeDir: oc, Now: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
		PythonProbe: func() (string, error) { return "python3", nil }}
	plan := planReducido("opencode-v1-agents", "opencode-v1-commands", "codex-agents-md", "claude-settings")
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	// Un archivo dentro de un dir registrado cambia (edición del usuario).
	agents := filepath.Join(oc, "agents")
	if err := os.WriteFile(filepath.Join(agents, "tonto-jil.md"), []byte("editado por el usuario"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Un archivo registrado (KindFile) cambia.
	codexAgents := filepath.Join(home, ".codex", "AGENTS.md")
	if err := os.WriteFile(codexAgents, []byte("editado"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Un archivo extranjero en el home (nunca fue destino ni registro).
	extranjero := filepath.Join(home, "mio.txt")
	if err := os.WriteFile(extranjero, []byte("mío"), 0o644); err != nil {
		t.Fatal(err)
	}
	var avisos []string
	uopts := uninstall.Options{Options: opts}
	uopts.Warn = func(m string) { avisos = append(avisos, m) }
	removed, err := uninstall.Run(uopts)
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) == 0 {
		t.Fatal("debió retirar las rutas sin cambios")
	}
	// Lo modificado queda en su lugar.
	if _, err := os.Stat(agents); err != nil {
		t.Fatalf("el dir con una edición del usuario debió quedar en su lugar: %v", err)
	}
	if _, err := os.Stat(codexAgents); err != nil {
		t.Fatalf("el archivo modificado debió quedar en su lugar: %v", err)
	}
	if _, err := os.Stat(extranjero); err != nil {
		t.Fatalf("lo extranjero jamás se toca: %v", err)
	}
	// Con informe que nombra cada ruta modificada.
	for _, modificado := range []string{agents, codexAgents} {
		hubo := false
		for _, a := range avisos {
			if strings.Contains(a, modificado) && strings.Contains(a, "cambió") {
				hubo = true
			}
		}
		if !hubo {
			t.Fatalf("se esperaba un aviso de cambio que nombre %s: %v", modificado, avisos)
		}
	}
	// Las rutas sin cambios sí se retiraron (p. ej. commands de opencode).
	if _, err := os.Stat(filepath.Join(oc, "commands")); !os.IsNotExist(err) {
		t.Fatal("el dir registrado sin cambios debió retirarse")
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "settings.json")); err != nil {
		t.Fatalf("uninstall no debe tocar settings.json: %v", err)
	}
}

// TestEstadoCorruptoDegradaACatalogo (T10): un estado ilegible degrada
// al comportamiento de catálogo con un aviso en voz alta que nombra la
// ruta del estado y el catálogo; la retirada por catálogo corre igual.
func TestEstadoCorruptoDegradaACatalogo(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	oc := filepath.Join(home, ".config", "opencode")
	opts := installer.Options{Home: home, OpenCodeDir: oc, Now: time.Date(2026, 11, 2, 0, 0, 0, 0, time.UTC),
		PythonProbe: func() (string, error) { return "python3", nil }}
	plan := planReducido("opencode-v1-agents")
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(installer.StatePath(home), []byte("{corrupto"), 0o644); err != nil {
		t.Fatal(err)
	}
	var avisos []string
	uopts := uninstall.Options{Options: opts}
	uopts.Warn = func(m string) { avisos = append(avisos, m) }
	removed, err := uninstall.Run(uopts)
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) == 0 {
		t.Fatal("la degradación al catálogo debía retirar igual")
	}
	hubo := false
	for _, a := range avisos {
		if strings.Contains(a, "catálogo") && strings.Contains(a, ".perfeckcode") {
			hubo = true
		}
	}
	if !hubo {
		t.Fatalf("se esperaba un aviso de degradación que nombre el estado y el catálogo: %v", avisos)
	}
	if _, err := os.Stat(filepath.Join(oc, "agents")); !os.IsNotExist(err) {
		t.Fatal("el comportamiento de catálogo debía retirar agents")
	}
}

// TestEstadoAusenteDegradaACatalogo (T10): sin estado (p. ej. un install
// previo al registro, o borrado a mano) uninstall degrada al catálogo
// avisando en voz alta; nada se adivina.
func TestEstadoAusenteDegradaACatalogo(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	oc := filepath.Join(home, ".config", "opencode")
	opts := installer.Options{Home: home, OpenCodeDir: oc, Now: time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC),
		PythonProbe: func() (string, error) { return "python3", nil }}
	plan := planReducido("opencode-v1-agents")
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(installer.StatePath(home)); err != nil {
		t.Fatal(err)
	}
	var avisos []string
	uopts := uninstall.Options{Options: opts}
	uopts.Warn = func(m string) { avisos = append(avisos, m) }
	removed, err := uninstall.Run(uopts)
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) == 0 {
		t.Fatal("la degradación al catálogo debía retirar igual")
	}
	hubo := false
	for _, a := range avisos {
		if strings.Contains(a, "catálogo") {
			hubo = true
		}
	}
	if !hubo {
		t.Fatalf("se esperaba un aviso de degradación al catálogo: %v", avisos)
	}
	if _, err := os.Stat(filepath.Join(oc, "agents")); !os.IsNotExist(err) {
		t.Fatal("el comportamiento de catálogo debía retirar agents")
	}
}

// ===== Reintento acotado en uninstall (T12) =====
//
// El uninstall envuelve con el MISMO reintento acotado del instalador
// (installer.RetryPolicy / RetryDelays) sus dos operaciones idempotentes:
// el rename reversible y el RemoveAll de --delete. Las primitivas y la
// política se inyectan vía Options, así que el caso "archivo sostenido"
// es determinista en cualquier plataforma, sin depender del GOOS.

// errOcupado simula el fallo transitorio de un archivo sostenido por
// otro proceso (ERROR_SHARING_VIOLATION en Windows): el predicado de la
// política inyectada lo declara transitorio.
var errOcupado = errors.New("archivo sostenido por otro proceso (simulado)")

// errPermanente simula un fallo que ningún reintento despeja (p. ej. un
// permiso): el predicado lo declara NO transitorio.
var errPermanente = errors.New("fallo permanente (simulado)")

// politicaUninstallPrueba arma la política inyectada: dos esperas
// rápidas grabadas en esperas (los tests no duermen) y un predicado que
// solo juzga transitoria la señal de ocupado.
func politicaUninstallPrueba(esperas *[]time.Duration) *installer.RetryPolicy {
	return &installer.RetryPolicy{
		Delays: []time.Duration{time.Millisecond, 2 * time.Millisecond},
		Sleep:  func(d time.Duration) { *esperas = append(*esperas, d) },
		Transient: func(err error) bool {
			return errors.Is(err, errOcupado)
		},
	}
}

// instalarEn arma el install completo de v1 en un home hermético (con
// estado válido: modo propiedad del uninstall) y devuelve las opciones
// y la ruta del árbol agents de OpenCode, el destino que los tests
// observan.
func instalarEn(t *testing.T) (installer.Options, string) {
	t.Helper()
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	oc := filepath.Join(home, ".config", "opencode")
	opts := installer.Options{Home: home, OpenCodeDir: oc,
		Now:         time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		PythonProbe: func() (string, error) { return "python3", nil }}
	plan := planReducido("opencode-v1-agents", "opencode-v1-commands")
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	return opts, filepath.Join(oc, "agents")
}

// TestUninstallReintentaRenameTransitorioYExito (T12): con un rename que
// falla dos veces con un error transitorio (archivo sostenido) y luego
// tiene éxito, el uninstall termina bien: se reintentó con el calendario
// inyectado y el árbol quedó en su respaldo reversible.
func TestUninstallReintentaRenameTransitorioYExito(t *testing.T) {
	opts, agents := instalarEn(t)
	intentos := 0
	rename := func(from, to string) error {
		intentos++
		if intentos <= 2 {
			return errOcupado
		}
		return os.Rename(from, to)
	}
	var esperas []time.Duration
	uopts := uninstall.Options{Options: opts, Retry: politicaUninstallPrueba(&esperas), Rename: rename}
	removed, err := uninstall.Run(uopts)
	if err != nil {
		t.Fatalf("el reintento debía despejar el fallo transitorio: %v", err)
	}
	if len(removed) == 0 {
		t.Fatal("el uninstall debía retirar rutas")
	}
	if intentos < 3 {
		t.Fatalf("el rename no se reintentó: intentos = %d, se esperaban >= 3 (2 fallos + 1 éxito)", intentos)
	}
	if len(esperas) != 2 || esperas[0] != time.Millisecond || esperas[1] != 2*time.Millisecond {
		t.Fatalf("esperas = %v, se esperaban las 2 del calendario inyectado, en orden", esperas)
	}
	if _, err := os.Stat(agents); !os.IsNotExist(err) {
		t.Fatal("el destino debía quedar movido fuera de su lugar")
	}
	if _, err := os.Stat(agents + ".uninstall-20261201-000000"); err != nil {
		t.Fatalf("falta el respaldo reversible .uninstall-20261201-000000: %v", err)
	}
}

// TestUninstallRenamePermanenteVuelveSinCambios (T12): un fallo que
// ningún reintento despeja sale de inmediato con el MISMO error, sin
// esperas ni reintentos, y ni el conteo de retiradas ni el destino
// cambian — igual que antes del reintento.
func TestUninstallRenamePermanenteVuelveSinCambios(t *testing.T) {
	opts, agents := instalarEn(t)
	llamadas := 0
	rename := func(from, to string) error {
		llamadas++
		return errPermanente
	}
	var esperas []time.Duration
	uopts := uninstall.Options{Options: opts, Retry: politicaUninstallPrueba(&esperas), Rename: rename}
	removed, err := uninstall.Run(uopts)
	if err != errPermanente {
		t.Fatalf("el fallo permanente debía volver SIN CAMBIOS, volvió %v", err)
	}
	if len(removed) != 0 {
		t.Fatalf("removed = %v, se esperaba vacío: el conteo de retiradas no cambia", removed)
	}
	if llamadas != 1 {
		t.Fatalf("un fallo permanente no se reintenta: llamadas = %d, se esperaba 1", llamadas)
	}
	if len(esperas) != 0 {
		t.Fatalf("un fallo permanente no duerme: esperas = %v", esperas)
	}
	if _, err := os.Stat(agents); err != nil {
		t.Fatalf("el destino debía quedar intacto en su lugar: %v", err)
	}
}

// TestUninstallDeleteReintentaRemoveTransitorioYExito (T12): el --delete
// usa el mismo reintento para el RemoveAll; con un fallo transitorio dos
// veces y éxito después, el árbol se elimina y no queda respaldo.
func TestUninstallDeleteReintentaRemoveTransitorioYExito(t *testing.T) {
	opts, agents := instalarEn(t)
	llamadas := 0
	remove := func(path string) error {
		llamadas++
		if llamadas <= 2 {
			return errOcupado
		}
		return os.RemoveAll(path)
	}
	var esperas []time.Duration
	uopts := uninstall.Options{Options: opts, Delete: true, Retry: politicaUninstallPrueba(&esperas), RemoveTree: remove}
	removed, err := uninstall.Run(uopts)
	if err != nil {
		t.Fatalf("el reintento debía despejar el fallo transitorio: %v", err)
	}
	if len(removed) == 0 {
		t.Fatal("el uninstall --delete debía retirar rutas")
	}
	if llamadas < 3 {
		t.Fatalf("el RemoveAll no se reintentó: llamadas = %d, se esperaban >= 3", llamadas)
	}
	if len(esperas) != 2 || esperas[0] != time.Millisecond || esperas[1] != 2*time.Millisecond {
		t.Fatalf("esperas = %v, se esperaban las 2 del calendario inyectado, en orden", esperas)
	}
	if _, err := os.Stat(agents); !os.IsNotExist(err) {
		t.Fatal("el destino debía eliminarse")
	}
	if _, err := os.Stat(agents + ".uninstall-20261201-000000"); !os.IsNotExist(err) {
		t.Fatal("--delete no debe dejar respaldo reversible")
	}
}

// TestUninstallDeleteRemovePermanenteVuelveSinCambios (T12): en --delete
// un fallo permanente sale con el MISMO error, sin reintento ni espera,
// y el destino queda en su lugar.
func TestUninstallDeleteRemovePermanenteVuelveSinCambios(t *testing.T) {
	opts, agents := instalarEn(t)
	llamadas := 0
	remove := func(path string) error {
		llamadas++
		return errPermanente
	}
	var esperas []time.Duration
	uopts := uninstall.Options{Options: opts, Delete: true, Retry: politicaUninstallPrueba(&esperas), RemoveTree: remove}
	removed, err := uninstall.Run(uopts)
	if err != errPermanente {
		t.Fatalf("el fallo permanente debía volver SIN CAMBIOS, volvió %v", err)
	}
	if len(removed) != 0 {
		t.Fatalf("removed = %v, se esperaba vacío: el conteo de retiradas no cambia", removed)
	}
	if llamadas != 1 {
		t.Fatalf("un fallo permanente no se reintenta: llamadas = %d, se esperaba 1", llamadas)
	}
	if len(esperas) != 0 {
		t.Fatalf("un fallo permanente no duerme: esperas = %v", esperas)
	}
	if _, err := os.Stat(agents); err != nil {
		t.Fatalf("el destino debía quedar intacto en su lugar: %v", err)
	}
}

// TestUninstallDeletePermanenteEnDegradacionConservaElMensaje (T12): en
// degradación al catálogo, el fallo permanente de --delete conserva el
// mensaje de siempre, envuelto con el nombre del componente.
func TestUninstallDeletePermanenteEnDegradacionConservaElMensaje(t *testing.T) {
	opts, agents := instalarEn(t)
	if err := os.WriteFile(installer.StatePath(opts.Home), []byte("{corrupto"), 0o644); err != nil {
		t.Fatal(err)
	}
	remove := func(path string) error { return errPermanente }
	var esperas []time.Duration
	uopts := uninstall.Options{Options: opts, Delete: true, Retry: politicaUninstallPrueba(&esperas), RemoveTree: remove}
	removed, err := uninstall.Run(uopts)
	if !errors.Is(err, errPermanente) {
		t.Fatalf("el error permanente debía seguir envuelto con %v, volvió %v", errPermanente, err)
	}
	if err == error(errPermanente) {
		t.Fatal("en degradación el fallo debía venir envuelto con el nombre del componente, como siempre")
	}
	if len(esperas) != 0 {
		t.Fatalf("un fallo permanente no duerme: esperas = %v", esperas)
	}
	if len(removed) != 0 {
		t.Fatalf("removed = %v, se esperaba vacío: el conteo de retiradas no cambia", removed)
	}
	if _, err := os.Stat(agents); err != nil {
		t.Fatalf("el destino debía quedar intacto en su lugar: %v", err)
	}
}

// cuentaFamiliaF cuenta los miembros con forma exacta de una familia
// junto a dest (espejo del criterio interno; helper local del paquete).
func cuentaFamiliaF(t *testing.T, dest, familia string) int {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(dest))
	if err != nil {
		t.Fatal(err)
	}
	prefix := filepath.Base(dest) + "." + familia + "-"
	n := 0
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), prefix) {
			continue
		}
		if marcaF.MatchString(e.Name()[len(prefix):]) {
			n++
		}
	}
	return n
}

var marcaF = regexp.MustCompile(`^\d{8}-\d{6}(-\d+)?$`)

// TestUninstallAntigravityResolution: para la misma entrada (flag, env,
// legado o --home explícito), uninstall resuelve exactamente el mismo
// destino Antigravity que install. Aquí se prueba el lado uninstall
// directamente: se precrea el árbol en el destino esperado y uninstall
// debe retirarlo de ahí (moverlo a .uninstall-<fecha>) y solo de ahí.
func TestUninstallAntigravityResolution(t *testing.T) {
	now := time.Date(2026, 5, 6, 7, 8, 9, 0, time.UTC)
	cases := []struct {
		name  string
		setup func(t *testing.T, home string) (installer.Options, string) // opts, dir ag esperado
	}{
		{"flag", func(t *testing.T, home string) (installer.Options, string) {
			ag := filepath.Join(home, "ag-por-flag")
			return installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
				CodexDir: filepath.Join(home, ".codex"), AntigravityDir: ag, Now: now}, ag
		}},
		{"legado existente", func(t *testing.T, home string) (installer.Options, string) {
			legacy := filepath.Join(home, ".gemini", "antigravity-cli")
			if err := os.MkdirAll(legacy, 0o755); err != nil {
				t.Fatal(err)
			}
			return installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
				CodexDir: filepath.Join(home, ".codex"), Now: now}, legacy
		}},
		{"home explicito gana a la env", func(t *testing.T, home string) (installer.Options, string) {
			t.Setenv("ANTIGRAVITY_CONFIG_DIR", filepath.Join(home, "ag-por-env"))
			return installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
				CodexDir: filepath.Join(home, ".codex"), Now: now}, filepath.Join(home, ".gemini", "config")
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // base hermética; setup la ajusta
			home := t.TempDir()
			opts, ag := tc.setup(t, home)
			// Árbol precreado solo en el destino esperado.
			if err := os.MkdirAll(filepath.Join(ag, "agents"), 0o755); err != nil {
				t.Fatal(err)
			}
			otro := filepath.Join(home, "ag-por-env") // nunca debe tocarse
			if ag == otro {
				otro = filepath.Join(home, "ag-otro")
			}
			if err := os.MkdirAll(filepath.Join(otro, "agents"), 0o755); err != nil {
				t.Fatal(err)
			}
			removed, err := uninstall.Run(uninstall.Options{Options: opts})
			if err != nil {
				t.Fatal(err)
			}
			if len(removed) == 0 {
				t.Fatal("uninstall no retiró nada")
			}
			if _, err := os.Stat(filepath.Join(ag, "agents")); !os.IsNotExist(err) {
				t.Fatalf("uninstall debió retirar agents de %s", ag)
			}
			if _, err := os.Stat(filepath.Join(ag, "agents.uninstall-20260506-070809")); err != nil {
				t.Fatalf("falta respaldo reversible en %s: %v", ag, err)
			}
			// El destino no resuelto queda intacto.
			if _, err := os.Stat(filepath.Join(otro, "agents")); err != nil {
				t.Fatalf("uninstall no debió tocar %s: %v", otro, err)
			}
		})
	}
}
