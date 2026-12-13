package doctor

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tontojil/perfeckcode/internal/assets"
	"github.com/tontojil/perfeckcode/internal/catalog"
	"github.com/tontojil/perfeckcode/internal/installer"
)

// probeFija devuelve un intérprete constante: hermético, sin depender
// del PATH real de la máquina que corre el test.
func probeFija(v string) func() (string, error) {
	return func() (string, error) { return v, nil }
}

// instalarEnConProbe instala el plan v1 en un home temporal (y agDir si
// no es vacío) con un probe Python inyectado, y devuelve las opciones
// equivalentes para VerifyInstalled.
func instalarEnConProbe(t *testing.T, home, agDir string, probe func() (string, error)) installer.Options {
	return instalarPerfilEnConProbe(t, "v1", home, agDir, probe)
}

// instalarPerfilEnConProbe instala el plan del perfil pedido en un home
// temporal (y agDir si no es vacío) con un probe Python inyectado.
func instalarPerfilEnConProbe(t *testing.T, perfil, home, agDir string, probe func() (string, error)) installer.Options {
	t.Helper()
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // hermético: sin env real
	if agDir != "" {
		t.Setenv("ANTIGRAVITY_CONFIG_DIR", agDir)
	}
	opts := installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
		CodexDir: filepath.Join(home, ".codex"), AntigravityDir: agDir,
		Now: time.Date(2026, 6, 7, 8, 9, 10, 0, time.UTC), PythonProbe: probe, Profile: perfil}
	plan, err := catalog.Plan(perfil)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	return opts
}

// instalarEn instala con el probe hermético por defecto.
func instalarEn(t *testing.T, home, agDir string) installer.Options {
	return instalarEnConProbe(t, home, agDir, probeFija("python3"))
}

// settings y hooks de interés para los tests.
func rutaSettings(home string) string { return filepath.Join(home, ".claude", "settings.json") }
func rutaHook(home, name string) string {
	return filepath.Join(home, ".claude", "hooks", name)
}

// TestVerifyInstalledSettingsWiringVerde (T26): tras una instalación
// correcta, doctor --installed no reporta nada (settings incluido).
func TestVerifyInstalledSettingsWiringVerde(t *testing.T) {
	home := t.TempDir()
	opts := instalarEn(t, home, "")
	problems := VerifyInstalled(assets.FS, "v1", opts)
	if len(problems) != 0 {
		t.Fatalf("doctor --installed debió estar verde; problemas:\n%s", lista(problems))
	}
}

// TestVerifyInstalledDetectaHookFaltante (T26): un hook referenciado por
// settings.json que no existe en disco es un fallo que nombra la ruta.
func TestVerifyInstalledDetectaHookFaltante(t *testing.T) {
	home := t.TempDir()
	opts := instalarEn(t, home, "")
	faltante := rutaHook(home, "validate-safe-ops.sh")
	if err := os.Remove(faltante); err != nil {
		t.Fatal(err)
	}
	problems := VerifyInstalled(assets.FS, "v1", opts)
	// El hallazgo nombra la ruta tal como va en settings.json (barras
	// forward), que es la que el usuario debe poder verificar.
	enSettings := filepath.ToSlash(faltante)
	var conRuta []Problem
	for _, p := range problems {
		if !p.Warning && strings.Contains(p.Message, enSettings) {
			conRuta = append(conRuta, p)
		}
	}
	if len(conRuta) == 0 {
		t.Fatalf("doctor debió fallar nombrando %s; problemas:\n%s", enSettings, lista(problems))
	}
}

// TestVerifyInstalledAvisaSettingsSinHooks (T26): settings.json válido
// sin bloque hooks produce un aviso (no un fallo): el usuario puede
// tener su propio settings sin hooks.
func TestVerifyInstalledAvisaSettingsSinHooks(t *testing.T) {
	home := t.TempDir()
	opts := instalarEn(t, home, "")
	if err := os.WriteFile(rutaSettings(home), []byte("{\"env\":{\"X\":\"1\"}}"), 0o644); err != nil {
		t.Fatal(err)
	}
	problems := VerifyInstalled(assets.FS, "v1", opts)
	var avisos, fallos []Problem
	for _, p := range problems {
		if p.Warning {
			avisos = append(avisos, p)
			continue
		}
		if strings.Contains(p.Message, "settings.json") || strings.Contains(p.Message, "hooks") {
			fallos = append(fallos, p)
		}
	}
	if len(fallos) != 0 {
		t.Fatalf("settings sin hooks debió ser solo aviso, no fallo:\n%s", lista(fallos))
	}
	if len(avisos) != 1 || !strings.Contains(avisos[0].Message, "hooks") {
		t.Fatalf("se esperaba exactamente un aviso sobre hooks; avisos:\n%s", lista(avisos))
	}
}

// TestVerifyInstalledDetectaJSONInvalido (T26): settings.json roto es
// fallo, no aviso.
func TestVerifyInstalledDetectaJSONInvalido(t *testing.T) {
	home := t.TempDir()
	opts := instalarEn(t, home, "")
	if err := os.WriteFile(rutaSettings(home), []byte("{ roto"), 0o644); err != nil {
		t.Fatal(err)
	}
	problems := VerifyInstalled(assets.FS, "v1", opts)
	for _, p := range problems {
		if !p.Warning && strings.Contains(p.Message, "settings.json") && strings.Contains(p.Message, "JSON") {
			return
		}
	}
	t.Fatalf("doctor debió reportar settings.json inválido; problemas:\n%s", lista(problems))
}

// TestVerifyInstalledDetectaWiringAlterado (T26): un settings.json que
// declara hooks pero perdió el comando de un hook instalado se reporta
// contra la plantilla renderizada (nunca la cruda con placeholders).
func TestVerifyInstalledDetectaWiringAlterado(t *testing.T) {
	home := t.TempDir()
	opts := instalarEn(t, home, "")
	raw, err := os.ReadFile(rutaSettings(home))
	if err != nil {
		t.Fatal(err)
	}
	// Cambia el script del guard por otro hook real (secret-detect.sh):
	// la ruta resuelta existe, así que el único hallazgo posible es el
	// wiring alterado.
	alterado := strings.Replace(string(raw), rutaCmdTmpl(home, "validate-safe-ops.sh"), rutaCmdTmpl(home, "secret-detect.sh"), 1)
	if alterado == string(raw) {
		t.Fatalf("el reemplazo no encontró el comando del guard en:\n%s", raw)
	}
	if err := os.WriteFile(rutaSettings(home), []byte(alterado), 0o644); err != nil {
		t.Fatal(err)
	}
	problems := VerifyInstalled(assets.FS, "v1", opts)
	for _, p := range problems {
		if !p.Warning && strings.Contains(p.Message, "validate-safe-ops.sh") {
			return
		}
	}
	t.Fatalf("doctor debió reportar el wiring alterado (validate-safe-ops.sh); problemas:\n%s", lista(problems))
}

// rutaCmdTmpl reconstruye el comando esperado en el settings instalado
// (T4): claude home con barras forward + scripts/run-hook.cmd + el script.
func rutaCmdTmpl(home, script string) string {
	return filepath.ToSlash(filepath.Join(home, ".claude", "scripts", "run-hook.cmd")) + " " + script
}

// TestVerifyInstalledVerdeConEstadoV1yV2 (regresión del falso FALLO):
// tras un install de UN solo perfil, doctor --installed sin --version debe
// estar verde con CERO problemas (ni siquiera avisos): el perfil sale del
// estado de instalación, no del defecto v1 del flag. Antes fallaba con
// FALLO: opencode-v1-* tras un install v2.
func TestVerifyInstalledVerdeConEstadoV1yV2(t *testing.T) {
	for _, perfil := range []string{"v1", "v2"} {
		t.Run(perfil, func(t *testing.T) {
			home := t.TempDir()
			opts := instalarPerfilEnConProbe(t, perfil, home, "", probeFija("python3"))
			problems := VerifyInstalled(assets.FS, "", opts)
			if len(problems) != 0 {
				t.Fatalf("doctor --installed (%s) debió estar verde; problemas:\n%s", perfil, lista(problems))
			}
		})
	}
}

// TestVerifyInstalledSinEstadoAvisaYVerificaCatalogo: sin estado legible
// (ausente o corrupto) doctor corre igual, imprime un aviso que nombra la
// causa y verifica el catálogo completo del perfil (modo de ayer).
func TestVerifyInstalledSinEstadoAvisaYVerificaCatalogo(t *testing.T) {
	t.Run("estado ausente", func(t *testing.T) {
		home := t.TempDir()
		opts := instalarEn(t, home, "")
		if err := os.Remove(installer.StatePath(home)); err != nil {
			t.Fatal(err)
		}
		problems := VerifyInstalled(assets.FS, "", opts)
		if len(problems) != 1 || !problems[0].Warning {
			t.Fatalf("se esperaba exactamente el aviso de estado; problemas:\n%s", lista(problems))
		}
		msg := problems[0].Message
		if !strings.Contains(msg, installer.StatePath(home)) || !strings.Contains(msg, "no existe") {
			t.Fatalf("el aviso debe nombrar la ruta del estado y la causa (no existe):\n%s", msg)
		}
	})
	t.Run("estado ilegible", func(t *testing.T) {
		home := t.TempDir()
		opts := instalarEn(t, home, "")
		if err := os.WriteFile(installer.StatePath(home), []byte("{ roto"), 0o644); err != nil {
			t.Fatal(err)
		}
		problems := VerifyInstalled(assets.FS, "", opts)
		if len(problems) != 1 || !problems[0].Warning {
			t.Fatalf("se esperaba exactamente el aviso de estado; problemas:\n%s", lista(problems))
		}
		msg := problems[0].Message
		if !strings.Contains(msg, installer.StatePath(home)) || !strings.Contains(msg, "JSON") {
			t.Fatalf("el aviso debe nombrar la ruta del estado y la causa (JSON inválido):\n%s", msg)
		}
	})
}

// TestVerifyInstalledAlteracionFallaNombrandoComponente: alterar un
// archivo instalado produce exactamente un fallo que nombra ese
// componente, nada más.
func TestVerifyInstalledAlteracionFallaNombrandoComponente(t *testing.T) {
	home := t.TempDir()
	opts := instalarEn(t, home, "")
	dest := filepath.Join(home, ".codex", "AGENTS.md")
	if err := os.WriteFile(dest, []byte("alterado\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	problems := VerifyInstalled(assets.FS, "", opts)
	var fallos []Problem
	for _, p := range problems {
		if !p.Warning {
			fallos = append(fallos, p)
		}
	}
	if len(fallos) != 1 {
		t.Fatalf("se esperaba exactamente un fallo; problemas:\n%s", lista(problems))
	}
	if !strings.Contains(fallos[0].Message, "codex-agents-md") {
		t.Fatalf("el fallo debe nombrar el componente alterado:\n%s", fallos[0].Message)
	}
}

// TestVerifyInstalledPinV1SobreInstallV2: doctor --installed --version v1
// sobre un install v2 verifica el conjunto de expectativas v1: los cuatro
// destinos opencode compartidos se comparan contra las fuentes v1 y
// difieren, y ningún componente compartido (claude, codex, antigravity)
// se reporta por error.
func TestVerifyInstalledPinV1SobreInstallV2(t *testing.T) {
	home := t.TempDir()
	opts := instalarPerfilEnConProbe(t, "v2", home, "", probeFija("python3"))
	problems := VerifyInstalled(assets.FS, "v1", opts)
	var fallos []Problem
	for _, p := range problems {
		if !p.Warning {
			fallos = append(fallos, p)
		}
	}
	if len(fallos) != 4 {
		t.Fatalf("se esperaban 4 fallos (el conjunto v1 sobre un install v2); problemas:\n%s", lista(problems))
	}
	for _, nombre := range []string{"opencode-v1-agents-md", "opencode-v1-config", "opencode-v1-agents", "opencode-v1-commands"} {
		encontrado := false
		for _, f := range fallos {
			if strings.Contains(f.Message, nombre) {
				encontrado = true
			}
		}
		if !encontrado {
			t.Fatalf("falta el componente %s; fallos:\n%s", nombre, lista(fallos))
		}
	}
	for _, f := range fallos {
		if strings.Contains(f.Message, "codex") || strings.Contains(f.Message, "claude") || strings.Contains(f.Message, "antigravity") {
			t.Fatalf("componente compartido reportado por error:\n%s", f.Message)
		}
	}
}

// TestVerifyInstalledResuelveAntigravityComoInstall (T27): doctor resuelve
// el árbol de Antigravity igual que install/uninstall. Con --antigravity-dir
// explícito y con --home explícito (que gana a la env), VerifyInstalled
// verifica el árbol correcto: antes (TargetAbs) miraba el árbol de la env
// aunque install hubiera instalado en <home>/.gemini/config.
func TestVerifyInstalledResuelveAntigravityComoInstall(t *testing.T) {
	cases := []struct {
		name string
		// instala con AntigravityDir explícito y verifica con el mismo flag
		flag bool
		// instala con home explícito y env apuntando a otro árbol (T7):
		// install cae en <home>/.gemini/config y doctor debe verificar ahí.
		homeGanaAEnv bool
	}{
		{"flag compartido con install", true, false},
		{"home explicito gana a la env (T7)", false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			otro := filepath.Join(home, "ag-otro-arbol")
			var opts installer.Options
			if tc.homeGanaAEnv {
				// env apunta a otro árbol; home explícito la ignora.
				t.Setenv("ANTIGRAVITY_CONFIG_DIR", otro)
				opts = installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
					CodexDir: filepath.Join(home, ".codex"),
					Now:      time.Date(2026, 6, 7, 8, 9, 10, 0, time.UTC), PythonProbe: probeFija("python3")}
			} else {
				opts = instalarEn(t, home, otro)
				// instalarEn setea la env al flag: quítela para que la
				// resolución dependa solo del flag explícito.
				t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
			}
			plan, err := catalog.Plan("v1")
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
				t.Fatal(err)
			}
			problems := VerifyInstalled(assets.FS, "v1", opts)
			if len(problems) != 0 {
				t.Fatalf("doctor debió verificar el árbol que instaló; problemas:\n%s", lista(problems))
			}
		})
	}
}

// TestVerifyInstalledDetectaHookPythonFaltanteTrasDespachador (T4): el
// hook Python va por el despachador con el intérprete como argumento
// (run-hook.cmd python3 handoff-session-start.py); doctor resuelve el
// nombre corto contra <home>/.claude/hooks y falla nombrando la ruta real
// aunque el comando no la contenga literalmente.
func TestVerifyInstalledDetectaHookPythonFaltanteTrasDespachador(t *testing.T) {
	home := t.TempDir()
	opts := instalarEn(t, home, "")
	faltante := rutaHook(home, "handoff-session-start.py")
	if err := os.Remove(faltante); err != nil {
		t.Fatal(err)
	}
	problems := VerifyInstalled(assets.FS, "v1", opts)
	enSettings := filepath.ToSlash(faltante)
	for _, p := range problems {
		if !p.Warning && strings.Contains(p.Message, enSettings) {
			return
		}
	}
	t.Fatalf("doctor debió fallar nombrando %s; problemas:\n%s", enSettings, lista(problems))
}

func lista(ps []Problem) string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.Message
	}
	return strings.Join(out, "\n")
}

// probeSinPython es el probe hermético de máquina sin intérprete.
func probeSinPython() func() (string, error) {
	return func() (string, error) { return "", os.ErrNotExist }
}

// TestVerifyInstalledAvisaHooksOmitidosSinPython (T28): un install
// degradado por falta de Python verifica verde con un aviso que nombra
// el hook omitido; nunca es un fallo (antes T26 hacía abortar el
// install, luego doctor no podía ni comparar).
func TestVerifyInstalledAvisaHooksOmitidosSinPython(t *testing.T) {
	home := t.TempDir()
	opts := instalarEnConProbe(t, home, "", probeSinPython())
	problems := VerifyInstalled(assets.FS, "v1", opts)
	var fallos []Problem
	for _, p := range problems {
		if !p.Warning {
			fallos = append(fallos, p)
		}
	}
	if len(fallos) != 0 {
		t.Fatalf("doctor debió verificar verde el install degradado; fallos:\n%s", lista(fallos))
	}
	if len(problems) != 1 || !strings.Contains(problems[0].Message, "handoff-session-start.py") {
		t.Fatalf("se esperaba un aviso nombrando handoff-session-start.py; problemas:\n%s", lista(problems))
	}
}

// TestVerifyInstalledAvisaHookPythonFaltanteConPython (T28): el
// settings fue generado en una máquina sin Python y ahora el intérprete
// está disponible: doctor avisa nombrando el hook y la remediación
// exacta (settings.json es create-only: borrarlo y reinstalar), nunca
// es un fallo.
func TestVerifyInstalledAvisaHookPythonFaltanteConPython(t *testing.T) {
	home := t.TempDir()
	instalarEnConProbe(t, home, "", probeSinPython())
	opts := installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
		CodexDir: filepath.Join(home, ".codex"), PythonProbe: probeFija("python3")}
	problems := VerifyInstalled(assets.FS, "v1", opts)
	var fallos []Problem
	for _, p := range problems {
		if !p.Warning {
			fallos = append(fallos, p)
		}
	}
	if len(fallos) != 0 {
		t.Fatalf("la falta del hook Python debió ser aviso, no fallo:\n%s", lista(fallos))
	}
	if len(problems) != 1 {
		t.Fatalf("se esperaba exactamente un aviso; problemas:\n%s", lista(problems))
	}
	msg := problems[0].Message
	if !strings.Contains(msg, "handoff-session-start.py") {
		t.Fatalf("el aviso debe nombrar el hook:\n%s", msg)
	}
	if !strings.Contains(msg, "borre") || !strings.Contains(msg, "settings.json") || !strings.Contains(msg, "install") {
		t.Fatalf("el aviso debe explicar la remediación (settings.json es create-only):\n%s", msg)
	}
}

// TestVerifyInstalledSeparaFaltantesDeColgantes (T28): el chequeo de
// settings separa en DOS hallazgos independientes "nuestros hooks
// faltan" de "el archivo referencia scripts que no existen", de modo
// que el usuario pueda actuar sobre cada lista por separado.
func TestVerifyInstalledSeparaFaltantesDeColgantes(t *testing.T) {
	home := t.TempDir()
	opts := instalarEn(t, home, "")
	// Fixture: el settings instalado SIN el hook del guard
	// (validate-safe-ops.sh) más una entrada extranjera válida y una
	// colgante, ambas de otra herramienta.
	raw, err := os.ReadFile(rutaSettings(home))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	hooks := doc["hooks"].(map[string]any)
	pre := hooks["PreToolUse"].([]any)
	var quedan []any
	for _, e := range pre {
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
		hm, ok := hs[0].(map[string]any)
		if !ok {
			quedan = append(quedan, e)
			continue
		}
		if cmd, _ := hm["command"].(string); strings.Contains(cmd, "validate-safe-ops.sh") {
			continue // el hook de PerfeckCode que faltará
		}
		quedan = append(quedan, e)
	}
	otra := filepath.Join(home, "tools", "otra-tool")
	if err := os.MkdirAll(otra, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(otra, "legacy-check.sh"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	legacy := filepath.ToSlash(filepath.Join(otra, "legacy-check.sh"))
	gone := filepath.ToSlash(filepath.Join(otra, "gone.sh")) // no existe: colgante
	quedan = append(quedan,
		map[string]any{"matcher": "Bash", "hooks": []any{map[string]any{"type": "command", "command": legacy}}},
		map[string]any{"matcher": "Write", "hooks": []any{map[string]any{"type": "command", "command": gone}}})
	hooks["PreToolUse"] = quedan
	fixture, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rutaSettings(home), fixture, 0o644); err != nil {
		t.Fatal(err)
	}
	problems := VerifyInstalled(assets.FS, "v1", opts)
	var faltanNuestros, colgantes []Problem
	for _, p := range problems {
		if p.Warning {
			t.Fatalf("aviso inesperado en este escenario:\n%s", lista(problems))
		}
		switch {
		case strings.Contains(p.Message, "faltan") && strings.Contains(p.Message, "validate-safe-ops.sh"):
			faltanNuestros = append(faltanNuestros, p)
		case strings.Contains(p.Message, gone):
			colgantes = append(colgantes, p)
		default:
			t.Fatalf("hallazgo inesperado:\n%s", p.Message)
		}
	}
	if len(faltanNuestros) != 1 {
		t.Fatalf("se esperaba 1 hallazgo de hooks de PerfeckCode faltantes; problemas:\n%s", lista(problems))
	}
	if len(colgantes) != 1 {
		t.Fatalf("se esperaba 1 hallazgo de scripts que no existen; problemas:\n%s", lista(problems))
	}
	// Las dos listas van separadas: cada hallazgo nombra solo lo suyo.
	if strings.Contains(faltanNuestros[0].Message, gone) {
		t.Fatalf("el hallazgo de faltantes no debía nombrar el colgante:\n%s", faltanNuestros[0].Message)
	}
	if strings.Contains(colgantes[0].Message, "validate-safe-ops.sh") {
		t.Fatalf("el hallazgo de colgantes no debía nombrar el hook faltante:\n%s", colgantes[0].Message)
	}
	// El script extranjero que SÍ existe no se reporta.
	for _, p := range problems {
		if strings.Contains(p.Message, legacy) {
			t.Fatalf("el script extranjero existente no debía reportarse:\n%s", p.Message)
		}
	}
}

// ===== Extras del usuario dentro de un dir gestionado =====
//
// Un archivo que el usuario puso dentro de un dir gestionado (p. ej.
// ~/.claude/hooks, restaurado de un respaldo tras un install) NO es
// corrupción: doctor --installed lo reporta como aviso nombrándolo.
// Los archivos que PerfeckCode SÍ instaló siguen fallando si faltan o
// cambiaron. Los tests corren acotados al componente bajo prueba
// (verifyPlan con un solo componente), no con un install completo.

// copiarDirEmbed materializa el árbol del componente KindDir en dest
// como lo haría install, sin pasar por el instalador: hermético y acotado.
func copiarDirEmbed(t *testing.T, fsys fs.FS, c catalog.Component, dest string) {
	t.Helper()
	if err := fs.WalkDir(fsys, c.Source, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, rerr := filepath.Rel(c.Source, p)
		if rerr != nil {
			return rerr
		}
		target := filepath.Join(dest, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		raw, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, raw, 0o644)
	}); err != nil {
		t.Fatal(err)
	}
}

// componenteDir busca un componente KindDir del catálogo por nombre.
func componenteDir(t *testing.T, nombre string) catalog.Component {
	t.Helper()
	for _, c := range catalog.All() {
		if c.Name == nombre && c.Kind == catalog.KindDir {
			return c
		}
	}
	t.Fatalf("%s no es un componente KindDir del catálogo", nombre)
	return catalog.Component{}
}

// verificarDirCorreVerifyPlan corre verifyPlan acotado a UN componente
// KindDir sobre un home temporal con el dest ya poblado.
func verificarDirCorreVerifyPlan(t *testing.T, comp catalog.Component, dest string) []Problem {
	t.Helper()
	home := filepath.Clean(filepath.Join(dest, "..", ".."))
	return verifyPlan(assets.FS, []catalog.Component{comp}, home,
		filepath.Join(home, ".config", "opencode"),
		filepath.Join(home, ".codex"),
		filepath.Join(home, ".gemini", "config"), installer.Options{})
}

// TestVerifyPlanExtraDeUsuarioEsAviso: un archivo extra del usuario
// dentro de un dir gestionado es EXACTAMENTE un aviso que nombra el
// archivo, jamás un fallo.
func TestVerifyPlanExtraDeUsuarioEsAviso(t *testing.T) {
	comp := componenteDir(t, "claude-hooks")
	dest := filepath.Join(t.TempDir(), ".claude", "hooks")
	copiarDirEmbed(t, assets.FS, comp, dest)
	if err := os.WriteFile(filepath.Join(dest, "mi-hook-propio.sh"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	problems := verificarDirCorreVerifyPlan(t, comp, dest)
	var fallos, avisos []Problem
	for _, p := range problems {
		if p.Warning {
			avisos = append(avisos, p)
		} else {
			fallos = append(fallos, p)
		}
	}
	if len(fallos) != 0 {
		t.Fatalf("un extra del usuario no debía fallar el doctor:\n%s", lista(fallos))
	}
	if len(avisos) != 1 {
		t.Fatalf("se esperaba exactamente un aviso; problemas:\n%s", lista(problems))
	}
	if !strings.Contains(avisos[0].Message, "mi-hook-propio.sh") {
		t.Fatalf("el aviso debe nombrar el archivo extra:\n%s", avisos[0].Message)
	}
}

// TestVerifyPlanFaltaSigueSiendoFallo: un archivo instalado por
// PerfeckCode que desapareció del dir gestionado sigue siendo un fallo
// con el mensaje de hoy, sin aviso de extras que lo diluya.
func TestVerifyPlanFaltaSigueSiendoFallo(t *testing.T) {
	comp := componenteDir(t, "claude-hooks")
	dest := filepath.Join(t.TempDir(), ".claude", "hooks")
	copiarDirEmbed(t, assets.FS, comp, dest)
	if err := os.Remove(filepath.Join(dest, "validate-safe-ops.sh")); err != nil {
		t.Fatal(err)
	}
	problems := verificarDirCorreVerifyPlan(t, comp, dest)
	if len(problems) != 1 || problems[0].Warning {
		t.Fatalf("se esperaba exactamente un fallo; problemas:\n%s", lista(problems))
	}
	if !strings.Contains(problems[0].Message, "claude-hooks") ||
		!strings.Contains(problems[0].Message, "no coincide con el embed") {
		t.Fatalf("el fallo debe nombrar el componente y el mensaje de hoy:\n%s", problems[0].Message)
	}
}

// TestVerifyPlanCambiadoSigueSiendoFallo: un archivo instalado que el
// usuario (u otra herramienta) modificó sigue siendo un fallo con el
// mensaje de hoy.
func TestVerifyPlanCambiadoSigueSiendoFallo(t *testing.T) {
	comp := componenteDir(t, "claude-hooks")
	dest := filepath.Join(t.TempDir(), ".claude", "hooks")
	copiarDirEmbed(t, assets.FS, comp, dest)
	alterado := filepath.Join(dest, "validate-safe-ops.sh")
	raw, err := os.ReadFile(alterado)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(alterado, append(raw, []byte("\n# tocado\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	problems := verificarDirCorreVerifyPlan(t, comp, dest)
	if len(problems) != 1 || problems[0].Warning {
		t.Fatalf("se esperaba exactamente un fallo; problemas:\n%s", lista(problems))
	}
	if !strings.Contains(problems[0].Message, "no coincide con el embed") {
		t.Fatalf("el fallo debe llevar el mensaje de hoy:\n%s", problems[0].Message)
	}
}

// TestVerifyPlanDirLimpioVerde: el dir gestionado intacto no reporta
// nada (regresión: la comparación por tres conjuntos no debe inventar
// hallazgos sobre un dir correcto).
func TestVerifyPlanDirLimpioVerde(t *testing.T) {
	comp := componenteDir(t, "claude-hooks")
	dest := filepath.Join(t.TempDir(), ".claude", "hooks")
	copiarDirEmbed(t, assets.FS, comp, dest)
	if problems := verificarDirCorreVerifyPlan(t, comp, dest); len(problems) != 0 {
		t.Fatalf("dir intacto debía verificar verde; problemas:\n%s", lista(problems))
	}
}
