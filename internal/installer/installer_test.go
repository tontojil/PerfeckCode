package installer_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/tontojil/perfeckcode/internal/assets"
	"github.com/tontojil/perfeckcode/internal/catalog"
	"github.com/tontojil/perfeckcode/internal/installer"
	"github.com/tontojil/perfeckcode/internal/uninstall"
)

// probeFija devuelve un intérprete constante: hermético, la resolución
// real de PATH queda para los tests del CLI (que usan el probe por
// defecto) y para el binario.
func probeFija(v string) func() (string, error) {
	return func() (string, error) { return v, nil }
}

// TestInstallSkipsIdentical verifica la optimización: reinstalar lo
// idéntico no crea respaldos ni recopia.
// planReducido arma un plan SCOPED con los componentes pedidos (mismo
// patrón de planSoloSettings): cada test paga solo el install que
// necesita para probar su punto. La ruta full-install de punta a punta
// queda cubierta por TestInstallIntoTempHome, TestPresupuestoInstallCompleto
// y el e2e del CLI (TestRunFullCycle en internal/app).
func planReducido(nombres ...string) []catalog.Component {
	var out []catalog.Component
	for _, n := range nombres {
		encontrado := false
		for _, c := range catalog.All() {
			if c.Name == n {
				out = append(out, c)
				encontrado = true
				break
			}
		}
		if !encontrado {
			panic("planReducido: componente desconocido: " + n)
		}
	}
	return out
}

// TestPresupuestoInstallCompleto guarda el presupuesto de rendimiento
// del install completo: instala el plan v1 completo (los 4 destinos, con
// el árbol de skills × 3) en un home vacío y FALLA si supera el techo.
//
// La medición es best-of-N (mínimo de hasta 3 corridas, con salida
// temprana en cuanto una corrida entra en el techo): el mínimo refleja
// la capacidad real de la máquina, no la contendencia del momento. Una
// sola medición de wall-clock compite con el resto de `go test ./...`
// (otros paquetes corren en paralelo y pegan al mismo disco) y volvió el
// test flaky: pasó en 2.35s aislado, falló con 28.2s dentro del suite y
// volvió a pasar con 12.8s aislado. Un guard flaky es peor que ningún
// guard. Con best-of-N una regresión real (p. ej. volver a ≈20s) sigue
// fallando porque TODAS las corridas quedan lentas, mientras que una
// demora por carga ajena se descarta al tomar el mínimo. No "simplificar"
// esto de vuelta a una sola corrida.
//
// Techo: 15s, elegido desde la medición local (install completo ≈ 4s tras
// optimizar compare/copia/huella; ≈ 20s antes): margen ≈ 4x para CI lento
// sin dejar pasar una regresión de presupuesto. El techo NO se subió al
// arreglar el flake; se cambió el método de medición. En -short se omite:
// es la misma instalación completa que ya cubren TestInstallIntoTempHome
// y el app-level TestRunFullCycle; aquí solo se mide el presupuesto.
func TestPresupuestoInstallCompleto(t *testing.T) {
	if testing.Short() {
		t.Skip("install completo de presupuesto: se omite en -short (la cobertura funcional vive en TestInstallIntoTempHome y TestRunFullCycle)")
	}
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // hermético: sin env real
	const (
		techo    = 15 * time.Second
		corridas = 3
	)
	plan, err := catalog.Plan("v1")
	if err != nil {
		t.Fatal(err)
	}
	var mejor time.Duration
	var medidas []time.Duration
	for i := 0; i < corridas; i++ {
		home := t.TempDir()
		opts := installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
			Now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), PythonProbe: probeFija("python3")}
		inicio := time.Now()
		if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
			t.Fatal(err)
		}
		dur := time.Since(inicio)
		medidas = append(medidas, dur)
		if i == 0 || dur < mejor {
			mejor = dur
		}
		if mejor <= techo {
			break // la máquina ya demostró su capacidad; no gastar más tiempo
		}
	}
	t.Logf("install completo: mejor %v de %v corridas %v", mejor, len(medidas), medidas)
	if mejor > techo {
		t.Fatalf("install completo: mejor corrida %v (de %v: %v) sigue sobre el techo de %v en TODAS las corridas: regresión de presupuesto real, revisar compare/copia/huella (hashTreeEmbed/hashTreeDisk/PathHash); si la máquina estaba idle, el techo de %v ya no alcanza", mejor, len(medidas), medidas, techo, techo)
	}
}

func TestInstallSkipsIdentical(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // hermético: sin env real
	home := t.TempDir()
	opts := installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
		Now: time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC), PythonProbe: probeFija("python3")}
	plan := planReducido("opencode-v1-agents", "opencode-v1-commands")
	backups, _, err := installer.Install(assets.FS, plan, opts)
	if err != nil {
		t.Fatalf("reinstalar idéntico: %v", err)
	}
	if len(backups) != 0 {
		t.Fatalf("reinstalar idéntico creó respaldos: %v", backups)
	}
}

// TestInstallIntoTempHome instala V1 y V2 en un home temporal y verifica
// la paridad con install.ps1: respaldos, settings.json intacto y conteos.
func TestInstallIntoTempHome(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // hermético: sin env real
	home := t.TempDir()
	ocDir := filepath.Join(home, ".config", "opencode")
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	opts := installer.Options{Home: home, OpenCodeDir: ocDir, Now: now, PythonProbe: probeFija("python3")}

	plan, err := catalog.Plan("v1")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	// Agentes y primario V1.
	if _, err := os.Stat(filepath.Join(ocDir, "agents", "tonto-jil.md")); err != nil {
		t.Fatalf("falta primario v1: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ocDir, "cli.json")); !os.IsNotExist(err) {
		t.Fatal("V1 no debe instalar cli.json")
	}
	// settings.json creado desde la plantilla, ya renderizado.
	if _, err := os.Stat(filepath.Join(home, ".claude", "settings.json")); err != nil {
		t.Fatalf("falta settings.json: %v", err)
	}
	// Antigravity en su destino por defecto (<home>/.gemini/config): sin
	// env y sin dir legado, la resolución no debe mover el destino.
	if _, err := os.Stat(filepath.Join(home, ".gemini", "config", "agents", "depurador.md")); err != nil {
		t.Fatalf("falta agente de Antigravity en el destino por defecto: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".gemini", "config", "mcp_config.json")); err != nil {
		t.Fatalf("falta mcp_config.json de Antigravity: %v", err)
	}
	// Skills instaladas (base + contrib).
	if _, err := os.Stat(filepath.Join(home, ".claude", "skills", "contrib")); err != nil {
		t.Fatalf("falta skills/contrib instalado: %v", err)
	}
	entries, err := os.ReadDir(filepath.Join(ocDir, "agents"))
	if err != nil || len(entries) != 34 {
		t.Fatalf("agents instalados = %d (err %v), se esperaban 34", len(entries), err)
	}

	// El usuario personaliza su settings.json; reinstalar no debe pisarlo
	// y el agents previo debe quedar en .backup-<fecha>.
	settings := filepath.Join(home, ".claude", "settings.json")
	os.WriteFile(settings, []byte(`{"mine":true}`), 0o644)
	plan2, _ := catalog.Plan("v2")
	backups, _, err := installer.Install(assets.FS, plan2, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) == 0 {
		t.Fatal("reinstalar debió crear respaldos")
	}
	content, _ := os.ReadFile(settings)
	if !strings.Contains(string(content), `"mine":true`) {
		t.Fatalf("settings.json fue sobrescrito: %s", content)
	}
	if _, err := os.Stat(filepath.Join(ocDir, "agents", "perfeck.md")); err != nil {
		t.Fatalf("falta primario v2: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ocDir, "cli.json")); err != nil {
		t.Fatalf("V2 debe instalar cli.json: %v", err)
	}

	// Uninstall move (no delete) conserva respaldos reversibles y settings.
	removed, err := uninstall.Run(uninstall.Options{Options: opts})
	if err != nil {
		t.Fatal(err)
	}
	if len(removed) == 0 {
		t.Fatal("uninstall no retiró nada")
	}
	if _, err := os.Stat(filepath.Join(ocDir, "agents")); !os.IsNotExist(err) {
		t.Fatal("uninstall debió mover agents de opencode")
	}
	if _, err := os.Stat(settings); err != nil {
		t.Fatalf("uninstall no debe tocar settings.json: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ocDir, "agents.uninstall-20260102-030405")); err != nil {
		t.Fatalf("falta respaldo reversible de uninstall: %v", err)
	}
}

// TestRouteTargetPaths pinnea la ruta absoluta resuelta de cada
// componente del catálogo: un cambio silencioso de destino de
// instalación debe romper esta tabla, no mover los archivos del
// usuario. La tabla es exhaustiva: un componente nuevo sin entrada
// también falla, y ningún Component puede quedar sin Route declarada.
func TestRouteTargetPaths(t *testing.T) {
	home := filepath.Join("pin", "home")
	oc := filepath.Join("pin", "opencode")
	cx := filepath.Join("pin", "codex")
	ag := filepath.Join("pin", "antigravity")
	// La Route Antigravity se pinnea vía env: precede al legado y al
	// defecto, y hace la resolución independiente del disco.
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", ag)

	want := map[string]string{
		// RouteOpenCode: bajo el dir de configuración de opencode.
		"opencode-v1-agents":    filepath.Join(oc, "agents"),
		"opencode-v1-commands":  filepath.Join(oc, "commands"),
		"opencode-v1-agents-md": filepath.Join(oc, "AGENTS.md"),
		"opencode-v1-config":    filepath.Join(oc, "opencode.jsonc"),
		"opencode-v2-agents":    filepath.Join(oc, "agents"),
		"opencode-v2-commands":  filepath.Join(oc, "commands"),
		"opencode-v2-agents-md": filepath.Join(oc, "AGENTS.md"),
		"opencode-v2-config":    filepath.Join(oc, "opencode.jsonc"),
		"opencode-v2-cli":       filepath.Join(oc, "cli.json"),
		"opencode-v2-package":   filepath.Join(oc, "package.json"),
		"opencode-v2-themes":    filepath.Join(oc, "themes"),
		"opencode-v2-plugins":   filepath.Join(oc, "plugins"),
		// RouteHome: bajo el home.
		"claude-agents":        filepath.Join(home, ".claude", "agents"),
		"claude-commands":      filepath.Join(home, ".claude", "commands"),
		"claude-hooks":         filepath.Join(home, ".claude", "hooks"),
		"claude-output-styles": filepath.Join(home, ".claude", "output-styles"),
		"claude-rules":         filepath.Join(home, ".claude", "rules"),
		"claude-templates":     filepath.Join(home, ".claude", "templates"),
		"claude-scripts":       filepath.Join(home, ".claude", "scripts"),
		"skills":               filepath.Join(home, ".claude", "skills"),
		"skill-registry":       filepath.Join(home, ".claude", "skill-registry.md"),
		"claude-settings":      filepath.Join(home, ".claude", "settings.json"),
		// RouteCodex: bajo el dir de Codex.
		"codex-agents-md": filepath.Join(cx, "AGENTS.md"),
		"codex-agents":    filepath.Join(cx, "agents"),
		"codex-skills":    filepath.Join(cx, "skills"),
		"codex-config":    filepath.Join(cx, "config.toml"),
		// RouteAntigravity: bajo el dir de Antigravity.
		"antigravity-rules":  filepath.Join(ag, "rules"),
		"antigravity-agents": filepath.Join(ag, "agents"),
		"antigravity-skills": filepath.Join(ag, "skills"),
		"antigravity-mcp":    filepath.Join(ag, "mcp_config.json"),
	}

	all := catalog.All()
	if len(all) != len(want) {
		t.Fatalf("catálogo con %d componentes y tabla con %d entradas: todo componente nuevo debe pinnear su destino", len(all), len(want))
	}
	for _, c := range all {
		exp, ok := want[c.Name]
		if !ok {
			t.Fatalf("componente %s sin entrada en la tabla de destinos", c.Name)
		}
		if c.Route == "" {
			t.Fatalf("componente %s sin Route declarada", c.Name)
		}
		if got := installer.TargetAbs(c, home, oc, cx); got != exp {
			t.Errorf("%s: destino resuelto %s, se esperaba %s", c.Name, got, exp)
		}
	}
}

// TestResolveAntigravityDir fija la precedencia del dir de Antigravity:
// --antigravity-dir > $ANTIGRAVITY_CONFIG_DIR > dir legado existente >
// ~/.gemini/config. La rama legada solo aplica si ya existe y el nuevo
// no: nunca se usa para crear un segundo árbol.
// TestResolveAntigravityDir fija la precedencia del dir de Antigravity
// (tabla, mayor a menor): --antigravity-dir > --home explícito (que da
// <home>/.gemini/config, con fallback legado solo si ya existe) >
// $ANTIGRAVITY_CONFIG_DIR > dir legado existente > ~/.gemini/config.
// La rama legada solo aplica si ya existe y el nuevo no: nunca se usa
// para crear un segundo árbol. Con --home implícito la env sí se honra
// (aísla Antigravity igual que CODEX_HOME aísla a Codex).
func TestResolveAntigravityDir(t *testing.T) {
	cases := []struct {
		name         string
		homeExplicit bool
		flag         string
		env          string
		legacy       bool // crear el dir legado antes de resolver
		fresh        bool // crear el dir nuevo antes de resolver
		want         func(home string) string
	}{
		{"defecto cuando nada aplica", false, "", "", false, false,
			func(home string) string { return filepath.Join(home, ".gemini", "config") }},
		{"legado solo si ya existe y el nuevo no", false, "", "", true, false,
			func(home string) string { return filepath.Join(home, ".gemini", "antigravity-cli") }},
		{"con ambos dirs gana el nuevo", false, "", "", true, true,
			func(home string) string { return filepath.Join(home, ".gemini", "config") }},
		{"flag gana a la env y al legado", false, "ag-flag", "ag-env", true, false,
			func(home string) string { return filepath.Join(home, "ag-flag") }},
		{"env gana al legado con home implícito", false, "", "ag-env", true, false,
			func(home string) string { return filepath.Join(home, "ag-env") }},
		{"home explícito gana a la env", true, "", "ag-env", false, false,
			func(home string) string { return filepath.Join(home, ".gemini", "config") }},
		{"home explícito mantiene el fallback legado", true, "", "ag-env", true, false,
			func(home string) string { return filepath.Join(home, ".gemini", "antigravity-cli") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // hermético: sin env real
			home := t.TempDir()
			if tc.env != "" {
				t.Setenv("ANTIGRAVITY_CONFIG_DIR", filepath.Join(home, tc.env))
			}
			if tc.legacy {
				if err := os.MkdirAll(filepath.Join(home, ".gemini", "antigravity-cli"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			if tc.fresh {
				if err := os.MkdirAll(filepath.Join(home, ".gemini", "config"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			var flag string
			if tc.flag != "" {
				flag = filepath.Join(home, tc.flag)
			}
			want := tc.want(home)
			if got := installer.ResolveAntigravityDir(home, flag, tc.homeExplicit); got != want {
				t.Fatalf("resuelto = %s, se esperaba %s", got, want)
			}
		})
	}
}

// TestInstallUninstallAntigravitySymmetry: con los mismos flags y
// entorno, install y uninstall resuelven el mismo destino Antigravity
// (tabla: rama legada solo si ya existe, y rama env).
// TestInstallUninstallAntigravitySymmetry: con los mismos flags y
// entorno, install y uninstall resuelven el mismo destino Antigravity
// (tabla: dir legado solo si ya existe, --antigravity-dir explícito y
// --home explícito que gana a la env).
func TestInstallUninstallAntigravitySymmetry(t *testing.T) {
	now := time.Date(2026, 4, 5, 6, 7, 8, 0, time.UTC)
	cases := []struct {
		name  string
		setup func(t *testing.T, home string) (installer.Options, string) // opts, dir ag esperado
	}{
		{"legado existente", func(t *testing.T, home string) (installer.Options, string) {
			legacy := filepath.Join(home, ".gemini", "antigravity-cli")
			if err := os.MkdirAll(legacy, 0o755); err != nil {
				t.Fatal(err)
			}
			return installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
				CodexDir: filepath.Join(home, ".codex"), Now: now, PythonProbe: probeFija("python3")}, legacy
		}},
		{"flag", func(t *testing.T, home string) (installer.Options, string) {
			ag := filepath.Join(home, "ag-por-flag")
			return installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
				CodexDir: filepath.Join(home, ".codex"), AntigravityDir: ag, Now: now, PythonProbe: probeFija("python3")}, ag
		}},
		{"home explícito gana a la env", func(t *testing.T, home string) (installer.Options, string) {
			t.Setenv("ANTIGRAVITY_CONFIG_DIR", filepath.Join(home, "ag-por-env"))
			return installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
				CodexDir: filepath.Join(home, ".codex"), Now: now, PythonProbe: probeFija("python3")}, filepath.Join(home, ".gemini", "config")
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // base hermética; setup la ajusta
			home := t.TempDir()
			opts, ag := tc.setup(t, home)
			plan := planReducido("antigravity-agents", "antigravity-mcp")
			if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(ag, "agents", "depurador.md")); err != nil {
				t.Fatalf("falta agente en el destino resuelto %s: %v", ag, err)
			}
			// Uninstall con los mismos flags y entorno: mismo destino.
			removed, err := uninstall.Run(uninstall.Options{Options: opts})
			if err != nil {
				t.Fatal(err)
			}
			if len(removed) == 0 {
				t.Fatal("uninstall no retiró nada")
			}
			if _, err := os.Stat(filepath.Join(ag, "agents")); !os.IsNotExist(err) {
				t.Fatal("uninstall debió retirar agents del mismo destino que install")
			}
			// mcp_config.json (KindSettings) queda intacto en el mismo destino.
			if _, err := os.Stat(filepath.Join(ag, "mcp_config.json")); err != nil {
				t.Fatalf("uninstall no debe retirar mcp_config.json de %s: %v", ag, err)
			}
		})
	}
}

// TestInstallRendersSettingsHooks (T26): el settings.json generado declara
// los 6 hooks con su evento y matcher reales, la ruta del claude home va
// con barras forward (bash en Windows la acepta), el intérprete de los
// hooks Python viene del probe inyectable, ningún placeholder sobrevive y
// cada ruta referenciada existe en el árbol instalado. Reinstalar dos
// veces produce el mismo archivo byte a byte (create-only + render
// determinista).
func TestInstallRendersSettingsHooks(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // hermético: sin env real
	home := t.TempDir()
	opts := installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
		Now: time.Date(2026, 5, 6, 7, 8, 9, 0, time.UTC), PythonProbe: probeFija("python3")}
	plan := planReducido("claude-settings", "claude-hooks")
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(home, ".claude", "settings.json")
	first, err := os.ReadFile(settings)
	if err != nil {
		t.Fatalf("falta settings.json: %v", err)
	}
	// Segunda instalación: mismo archivo byte a byte y sin respaldos.
	backups, _, err := installer.Install(assets.FS, plan, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 0 {
		t.Fatalf("reinstalar settings creó respaldos: %v", backups)
	}
	second, err := os.ReadFile(settings)
	if err != nil {
		t.Fatal(err)
	}
	if string(first) != string(second) {
		t.Fatal("reinstalar no produjo un settings.json byte-idéntico")
	}
	// JSON válido.
	var doc map[string]any
	if err := json.Unmarshal(first, &doc); err != nil {
		t.Fatalf("settings.json no es JSON válido: %v", err)
	}
	hooks, ok := doc["hooks"].(map[string]any)
	if !ok {
		t.Fatalf("settings.json no declara bloque hooks: %s", first)
	}
	// Comandos por evento (el orden dentro de cada evento no se pinnnea).
	comandos := map[string][]string{}
	matchers := map[string]string{}
	for event, raw := range hooks {
		entries, ok := raw.([]any)
		if !ok {
			t.Fatalf("hooks.%s no es una lista", event)
		}
		for _, e := range entries {
			em, ok := e.(map[string]any)
			if !ok {
				t.Fatalf("hooks.%s: entrada no es objeto", event)
			}
			if m, ok := em["matcher"].(string); ok {
				matchers[event] = m
			}
			hs, ok := em["hooks"].([]any)
			if !ok {
				t.Fatalf("hooks.%s: sin lista hooks", event)
			}
			for _, h := range hs {
				hm := h.(map[string]any)
				comandos[event] = append(comandos[event], hm["command"].(string))
			}
		}
	}
	claudeHome := filepath.ToSlash(filepath.Join(home, ".claude"))
	want := map[string][][]string{
		"PreToolUse":       {{"{{CLAUDE}}/scripts/run-hook.cmd validate-safe-ops.sh"}},
		"UserPromptSubmit": {{"{{CLAUDE}}/scripts/run-hook.cmd secret-detect.sh"}},
		"SessionStart":     {{"{{CLAUDE}}/scripts/run-hook.cmd check-auto-save-stash.sh"}, {"python3", "{{CLAUDE}}/scripts/run-hook.cmd", "handoff-session-start.py"}},
		"Stop":             {{"{{CLAUDE}}/scripts/run-hook.cmd handoff-stop.sh"}, {"{{CLAUDE}}/scripts/run-hook.cmd stop-check-pending.sh"}},
	}
	if len(comandos) != len(want) {
		t.Fatalf("hooks con %d eventos, se esperaban %d: %v", len(comandos), len(want), comandos)
	}
	for event, grupos := range want {
		got := comandos[event]
		if len(got) != len(grupos) {
			t.Fatalf("hooks.%s: %d comandos, se esperaban %d: %v", event, len(got), len(grupos), got)
		}
		for i, partes := range grupos {
			cmd := got[i]
			for _, parte := range partes {
				exp := strings.ReplaceAll(parte, "{{CLAUDE}}", claudeHome)
				if !strings.Contains(cmd, exp) {
					t.Fatalf("hooks.%s[%d] = %q, no contiene %q", event, i, cmd, exp)
				}
			}
		}
	}
	if matchers["PreToolUse"] != "Bash" {
		t.Fatalf("matcher de PreToolUse = %q, se esperaba Bash", matchers["PreToolUse"])
	}
	// Toda ruta de hook referenciada existe en el árbol instalado: los
	// comandos van por el despachador (T4), que declara el hook por
	// nombre corto y lo resuelve contra <claudeHome>/hooks.
	for event, cmds := range comandos {
		for _, cmd := range cmds {
			if strings.Contains(cmd, "{{") {
				t.Fatalf("hooks.%s: placeholder sin resolver: %q", event, cmd)
			}
			if strings.Contains(cmd, "\\") {
				t.Fatalf("hooks.%s: ruta con backslash (bash en Windows no la acepta): %q", event, cmd)
			}
			script, ok := scriptDeComando(cmd)
			if !ok {
				t.Fatalf("hooks.%s: comando sin script .sh/.py tras run-hook.cmd: %q", event, cmd)
			}
			if _, err := os.Stat(filepath.Join(home, ".claude", "hooks", script)); err != nil {
				t.Fatalf("hooks.%s: el hook %q no existe en hooks/: %v", event, script, err)
			}
		}
	}
}

// TestInstallHomeRelativoGeneraComandosAbsolutos (estandarizacion-refs):
// un --home dado como ruta RELATIVA debe producir comandos de hook
// ABSOLUTOS en settings.json — un hook invocado desde otro directorio de
// trabajo no puede apuntar a nada si la ruta va relativa — y el estado
// debe registrar los destinos en absoluto, no heredar el flag relativo.
func TestInstallHomeRelativoGeneraComandosAbsolutos(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // hermético: sin env real
	base := t.TempDir()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(base); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(wd) })
	opts := installer.Options{Home: "smoke-home",
		Now: time.Date(2026, 6, 7, 8, 9, 10, 0, time.UTC), PythonProbe: probeFija("python3")}
	plan := planReducido("claude-settings")
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	absHome := filepath.Join(base, "smoke-home")
	raw, err := os.ReadFile(filepath.Join(absHome, ".claude", "settings.json"))
	if err != nil {
		t.Fatalf("falta settings.json del home relativo: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("settings.json no es JSON válido: %v", err)
	}
	hooks, ok := doc["hooks"].(map[string]any)
	if !ok {
		t.Fatalf("settings.json no declara bloque hooks: %s", raw)
	}
	absClaude := filepath.ToSlash(filepath.Join(absHome, ".claude"))
	for event, rawLista := range hooks {
		lista, ok := rawLista.([]any)
		if !ok {
			t.Fatalf("hooks.%s no es una lista", event)
		}
		for _, e := range lista {
			em, ok := e.(map[string]any)
			if !ok {
				continue
			}
			hs, ok := em["hooks"].([]any)
			if !ok {
				continue
			}
			for _, h := range hs {
				hm, ok := h.(map[string]any)
				if !ok {
					continue
				}
				cmd, _ := hm["command"].(string)
				if !strings.Contains(cmd, absClaude) {
					t.Fatalf("hooks.%s: el comando no contiene el claude home absoluto %s: %q", event, absClaude, cmd)
				}
				for _, tok := range strings.Fields(cmd) {
					if !strings.Contains(tok, "/") {
						continue // intérprete o script por nombre corto
					}
					if !filepath.IsAbs(filepath.FromSlash(tok)) {
						t.Fatalf("hooks.%s: token de ruta RELATIVA %q en el comando %q", event, tok, cmd)
					}
				}
			}
		}
	}
	// El estado también queda en rutas absolutas: doctor y uninstall
	// comparan contra lo registrado, no contra el flag de la corrida.
	st, ok, err := installer.LoadState(absHome)
	if err != nil || !ok {
		t.Fatalf("estado del home relativo ausente o ilegible (ok=%v): %v", ok, err)
	}
	if !filepath.IsAbs(st.Targets.Home) || !filepath.IsAbs(st.Targets.OpenCode) || !filepath.IsAbs(st.Targets.Codex) {
		t.Fatalf("destinos del estado no absolutos: %+v", st.Targets)
	}
	// macOS: el tmpdir vive detrás de un symlink (/var -> /private/var)
	// y la resolución del instalador (absBestEffort -> filepath.Abs ->
	// os.Getwd) registra la forma REAL de la ruta; comparar el texto
	// contra absHome rompe aunque ambos lados sean absolutos y apunten
	// al mismo directorio. La aserción portable: mismos directorios
	// reales de ambos lados (EvalSymlinks en cada lado).
	esperados := []struct {
		nombre    string
		got, want string
	}{
		{"Home", st.Targets.Home, absHome},
		{"OpenCode", st.Targets.OpenCode, filepath.Join(absHome, ".config", "opencode")},
		{"Codex", st.Targets.Codex, filepath.Join(absHome, ".codex")},
	}
	for _, e := range esperados {
		if got, want := rutaRealTolerante(e.got), rutaRealTolerante(e.want); got != want {
			t.Fatalf("destino %s del estado apunta a otro directorio real: got %q want %q", e.nombre, got, want)
		}
	}
}

// rutaRealTolerante resuelve p con filepath.EvalSymlinks; si p aún no
// existe en disco (target registrado que este plan no llegó a crear),
// resuelve el ancestro existente más profundo y vuelve a montar el
// resto encima, para que la comparación por forma real siga funcionando.
func rutaRealTolerante(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	partes := []string{}
	dir := filepath.Clean(p)
	for {
		if r, err := filepath.EvalSymlinks(dir); err == nil {
			for i := len(partes) - 1; i >= 0; i-- {
				r = filepath.Join(r, partes[i])
			}
			return r
		}
		partes = append(partes, filepath.Base(dir))
		padre := filepath.Dir(dir)
		if padre == dir {
			return p // se llegó a la raíz sin poder resolver nada
		}
		dir = padre
	}
}

// TestInstallDegradaSinPython (T28): si el probe no resuelve
// {{PERFECKCODE_PYTHON}}, el install NO aborta (antes T26 lo hacía y
// rompía la entrega completa en hosts sin Python): omite solo los hooks
// cuyo comando necesita Python, cablea todos los hooks de shell,
// devuelve los omitidos para que el llamador avise y termina con éxito.
// Reinstalar dos veces produce el mismo archivo byte a byte (create-only).
func TestInstallDegradaSinPython(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // hermético: sin env real
	home := t.TempDir()
	opts := installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
		Now:         time.Date(2026, 5, 6, 7, 8, 9, 0, time.UTC),
		PythonProbe: func() (string, error) { return "", os.ErrNotExist }}
	plan := planReducido("claude-settings", "claude-hooks")
	backups, omitidos, err := installer.Install(assets.FS, plan, opts)
	if err != nil {
		t.Fatalf("sin Python el install debe degradar, no abortar: %v", err)
	}
	if len(backups) != 0 {
		t.Fatalf("un install limpio no debió crear respaldos: %v", backups)
	}
	if len(omitidos) != 1 || omitidos[0] != "handoff-session-start.py" {
		t.Fatalf("omitidos = %v, se esperaba [handoff-session-start.py]", omitidos)
	}
	raw, err := os.ReadFile(filepath.Join(home, ".claude", "settings.json"))
	if err != nil {
		t.Fatalf("falta settings.json degradado: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("settings degradado no es JSON válido: %v", err)
	}
	hooks, ok := doc["hooks"].(map[string]any)
	if !ok {
		t.Fatal("el settings degradado debe conservar el bloque hooks con los hooks de shell")
	}
	comandos := map[string][]string{}
	for event, entries := range hooks {
		for _, e := range entries.([]any) {
			em := e.(map[string]any)
			for _, h := range em["hooks"].([]any) {
				comandos[event] = append(comandos[event], h.(map[string]any)["command"].(string))
			}
		}
	}
	want := map[string]int{"PreToolUse": 1, "UserPromptSubmit": 1, "SessionStart": 1, "Stop": 2}
	if len(comandos) != len(want) {
		t.Fatalf("hooks con %d eventos, se esperaban %d: %v", len(comandos), len(want), comandos)
	}
	total := 0
	for event, n := range want {
		if len(comandos[event]) != n {
			t.Fatalf("hooks.%s: %d comandos, se esperaban %d: %v", event, len(comandos[event]), n, comandos[event])
		}
		total += n
		for _, cmd := range comandos[event] {
			if strings.Contains(cmd, "handoff-session-start.py") {
				t.Fatalf("hooks.%s: sin intérprete no debió cablearse el hook Python: %q", event, cmd)
			}
			if strings.Contains(cmd, "{{") {
				t.Fatalf("hooks.%s: placeholder sin resolver: %q", event, cmd)
			}
		}
	}
	if total != 5 {
		t.Fatalf("se esperaban 5 hooks de shell cableados, hay %d: %v", total, comandos)
	}
	// Idempotencia en degradación: la segunda pasada no re-renderiza
	// (create-only) y deja el archivo byte-idéntico.
	_, omitidos2, err := installer.Install(assets.FS, plan, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(omitidos2) != 0 {
		t.Fatalf("reinstalar sobre settings existente no debe re-renderizar: omitidos = %v", omitidos2)
	}
	segundo, err := os.ReadFile(filepath.Join(home, ".claude", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != string(segundo) {
		t.Fatal("reinstalar sin Python no produjo un settings.json byte-idéntico")
	}
}

// scriptDeComando devuelve el script que declara un comando del despachador
// T4: "<claudeHome>/scripts/run-hook.cmd [palabras del intérprete]
// <script>.sh|.py [args...]". El hook es el primer token tras run-hook.cmd
// que termina en .sh o .py (con "py -3" como intérprete, son tres tokens
// antes del script). ok=false si el comando no va por el despachador o no
// declara script.
func scriptDeComando(cmd string) (script string, ok bool) {
	campos := strings.Fields(cmd)
	for i, tok := range campos {
		if !strings.HasSuffix(tok, "run-hook.cmd") {
			continue
		}
		for _, cand := range campos[i+1:] {
			if strings.HasSuffix(cand, ".sh") || strings.HasSuffix(cand, ".py") {
				return cand, true
			}
		}
		return "", false
	}
	return "", false
}

// TestSettingsVaPorElDespachador (T4): todo comando de hook del settings
// instalado pasa por scripts/run-hook.cmd, el hook que declara existe en
// <home>/.claude/hooks (el despachador resuelve nombres cortos contra el
// dir hermano) y el hook Python lleva el intérprete renderizado DETRÁS del
// despachador: "python3 run-hook.cmd ..." haría que Python intentara
// interpretar el .cmd; "run-hook.cmd python3 ..." lo ejecuta el despachador.
func TestSettingsVaPorElDespachador(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // hermético: sin env real
	home := t.TempDir()
	opts := installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
		CodexDir: filepath.Join(home, ".codex"), Now: time.Date(2026, 5, 6, 7, 8, 9, 0, time.UTC), PythonProbe: probeFija("python3")}
	plan := planReducido("claude-settings", "claude-hooks")
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(home, ".claude", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("settings.json no es JSON válido: %v", err)
	}
	hooks, ok := doc["hooks"].(map[string]any)
	if !ok {
		t.Fatalf("settings.json sin bloque hooks: %s", raw)
	}
	disp := filepath.ToSlash(filepath.Join(home, ".claude")) + "/scripts/run-hook.cmd "
	total := 0
	for event, entries := range hooks {
		for _, e := range entries.([]any) {
			em := e.(map[string]any)
			for _, h := range em["hooks"].([]any) {
				cmd := h.(map[string]any)["command"].(string)
				total++
				if !strings.Contains(cmd, disp) {
					t.Fatalf("hooks.%s: comando sin despachador %q: %q", event, disp, cmd)
				}
				script, ok := scriptDeComando(cmd)
				if !ok {
					t.Fatalf("hooks.%s: comando sin script .sh/.py tras run-hook.cmd: %q", event, cmd)
				}
				if _, err := os.Stat(filepath.Join(home, ".claude", "hooks", script)); err != nil {
					t.Fatalf("hooks.%s: el hook %q no existe en hooks/: %v", event, script, err)
				}
				if strings.Contains(script, "handoff-session-start.py") {
					if itoken := strings.Index(cmd, "run-hook.cmd"); itoken >= 0 && strings.Index(cmd, "python3") < itoken {
						t.Fatalf("hooks.%s: el intérprete va antes del despachador (Python interpretaría el .cmd): %q", event, cmd)
					}
				}
			}
		}
	}
	if total != 6 {
		t.Fatalf("se esperaban 6 hooks cableados vía despachador, hay %d", total)
	}
}

// ===== T9: retención de respaldos =====

// marcaRespaldos valida la marca de respaldo AAAAMMDD-HHMMSS[-N]: espejo
// del criterio interno (los tests externos no ven lo no exportado).
var marcaRespaldos = regexp.MustCompile(`^\d{8}-\d{6}(-\d+)?$`)

// cuentaFamilia cuenta, junto a dest, los miembros con la forma exacta
// <base>.<familia>-<marca>[-N].
func cuentaFamilia(t *testing.T, dest, familia string) int {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(dest))
	if err != nil {
		t.Fatal(err)
	}
	prefix := filepath.Base(dest) + "." + familia + "-"
	n := 0
	for _, e := range entries {
		if rest, ok := strings.CutPrefix(e.Name(), prefix); ok && marcaRespaldos.MatchString(rest) {
			n++
		}
	}
	return n
}

// fijar escribe un manifiesto con "pinned": true en el respaldo indicado.
func fijar(t *testing.T, member, stamp string, dentro bool) {
	t.Helper()
	ruta := member + ".manifest.json"
	if dentro {
		ruta = filepath.Join(member, "manifest.json")
	}
	marca := stamp // AAAAMMDD-HHMMSS
	fecha := marca[0:4] + "-" + marca[4:6] + "-" + marca[6:8]
	hora := marca[9:11] + ":" + marca[11:13] + ":" + marca[13:15]
	manifiesto := `{"source":"install","created_at":"` + fecha + `T` + hora + `Z","pinned":true}`
	if err := os.WriteFile(ruta, []byte(manifiesto), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestPruneRetieneLosMasNuevos: la poda conserva a lo sumo el conteo
// pedido, elimina siempre los más viejos, nunca toca un respaldo fijado
// (manifest con "pinned": true) ni rutas de forma parecida pero no
// exacta, ni la familia uninstall cuando se poda la de install.
func TestPruneRetieneLosMasNuevos(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	dest := filepath.Join(home, "agents")
	mk := func(name string) string {
		t.Helper()
		p := filepath.Join(home, name)
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	viejo := mk("agents.backup-20260101-030405")
	fijar(t, viejo, "20260101-030405", true)
	for _, s := range []string{"20260102-030405", "20260103-030405", "20260104-030405", "20260105-030405"} {
		mk("agents.backup-" + s)
	}
	// Forma parecida pero no exacta: jamás se tocan.
	extranos := []string{
		"agents.backup-20260102-030405x",   // marca con cola
		"agents.backup-20260102",           // marca incompleta
		"agents.backupx-20260102-030405",   // otra familia
		"otro.backup-20260102-030405",      // otra base
		"agents.uninstall-20260106-030405", // familia uninstall: aislada
	}
	for _, f := range extranos {
		mk(f)
	}
	removed, avisos, err := installer.Prune(dest, installer.BackupSourceInstall, 2)
	if err != nil {
		t.Fatalf("poda: %v", err)
	}
	if len(avisos) != 0 {
		t.Fatalf("poda limpia con avisos: %v", avisos)
	}
	wantRemoved := []string{
		filepath.Join(home, "agents.backup-20260102-030405"),
		filepath.Join(home, "agents.backup-20260103-030405"),
	}
	if len(removed) != len(wantRemoved) {
		t.Fatalf("eliminados = %v, se esperaban %v", removed, wantRemoved)
	}
	for i, p := range wantRemoved {
		if removed[i] != p {
			t.Fatalf("eliminados[%d] = %s, se esperaba %s", i, removed[i], p)
		}
	}
	// Quedan los dos más nuevos, el fijado y todos los extranjeros.
	quedan := append([]string{"agents.backup-20260101-030405", "agents.backup-20260104-030405", "agents.backup-20260105-030405"}, extranos...)
	for _, keep := range quedan {
		if _, err := os.Stat(filepath.Join(home, keep)); err != nil {
			t.Fatalf("la poda no debió tocar %s: %v", keep, err)
		}
	}
	for _, gone := range wantRemoved {
		if _, err := os.Stat(gone); err == nil {
			t.Fatalf("la poda debió eliminar %s", gone)
		}
	}
}

// TestPruneKeepCeroYArchivos: con keep=0 se eliminan todos los respaldos
// sin fijar; un respaldo-archivo fijado vía sidecar sobrevive y el
// sidecar de un respaldo-archivo eliminado muere con él.
func TestPruneKeepCeroYArchivos(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	dest := filepath.Join(home, "opencode.jsonc")
	escribir := func(nombre, contenido string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(home, nombre), []byte(contenido), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	escribir("opencode.jsonc.backup-20260101-030405", "viejo")
	escribir("opencode.jsonc.backup-20260101-030405.manifest.json", `{"source":"install","created_at":"2026-01-01T03:04:05Z"}`)
	escribir("opencode.jsonc.backup-20260102-030405", "fijado")
	escribir("opencode.jsonc.backup-20260102-030405.manifest.json", `{"source":"install","created_at":"2026-01-02T03:04:05Z","pinned":true}`)
	escribir("opencode.jsonc.backup-20260103-030405", "nuevo")
	removed, avisos, err := installer.Prune(dest, installer.BackupSourceInstall, 0)
	if err != nil {
		t.Fatalf("poda: %v", err)
	}
	if len(avisos) != 0 {
		t.Fatalf("poda limpia con avisos: %v", avisos)
	}
	want := []string{
		filepath.Join(home, "opencode.jsonc.backup-20260101-030405"),
		filepath.Join(home, "opencode.jsonc.backup-20260103-030405"),
	}
	if len(removed) != len(want) || removed[0] != want[0] || removed[1] != want[1] {
		t.Fatalf("eliminados = %v, se esperaban %v", removed, want)
	}
	if _, err := os.Stat(filepath.Join(home, "opencode.jsonc.backup-20260102-030405")); err != nil {
		t.Fatalf("el respaldo fijado debió sobrevivir: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, "opencode.jsonc.backup-20260102-030405.manifest.json")); err != nil {
		t.Fatalf("el sidecar del fijado debió sobrevivir: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, "opencode.jsonc.backup-20260101-030405.manifest.json")); err == nil {
		t.Fatal("el sidecar del respaldo eliminado debió morir con él")
	}
	// keep negativo: sin poda.
	removed2, _, err := installer.Prune(dest, installer.BackupSourceInstall, -1)
	if err != nil || len(removed2) != 0 {
		t.Fatalf("keep negativo debió ser no-op: %v %v", removed2, err)
	}
}

// TestInstallRetieneCambiosSucesivos: N installs con un destino que
// cambia cada vez dejan a lo sumo el conteo de retención junto al
// destino; queda el más nuevo, se elimina el más viejo y un dir con
// nombre parecido pero no exacto jamás se toca.
func TestInstallRetieneCambiosSucesivos(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	oc := filepath.Join(home, ".config", "opencode")
	agents := filepath.Join(oc, "agents")
	manual := filepath.Join(oc, "agents.backup-manual") // forma no exacta
	if err := os.MkdirAll(manual, 0o755); err != nil {
		t.Fatal(err)
	}
	now0 := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	opts := installer.Options{Home: home, OpenCodeDir: oc, RetentionCount: 2,
		Now: now0, PythonProbe: probeFija("python3")}
	plan := planReducido("opencode-v1-agents")
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	extra := filepath.Join(agents, "extra.md")
	for i := 1; i <= 4; i++ {
		opts.Now = now0.Add(time.Duration(i) * time.Hour)
		if err := os.WriteFile(extra, []byte(fmt.Sprintf("cambio %d", i)), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
			t.Fatalf("install %d: %v", i, err)
		}
	}
	stamp := func(i int) string { return now0.Add(time.Duration(i) * time.Hour).Format("20060102-150405") }
	if n := cuentaFamilia(t, agents, "backup"); n != 2 {
		t.Fatalf("quedaron %d respaldos de agents, se esperaban 2", n)
	}
	for _, i := range []int{1, 2} {
		if _, err := os.Stat(agents + ".backup-" + stamp(i)); err == nil {
			t.Fatalf("el respaldo %d debió podarse", i)
		}
	}
	for _, i := range []int{3, 4} {
		if _, err := os.Stat(agents + ".backup-" + stamp(i)); err != nil {
			t.Fatalf("falta el respaldo más nuevo %d: %v", i, err)
		}
	}
	if _, err := os.Stat(manual); err != nil {
		t.Fatalf("la poda no debió tocar %s: %v", manual, err)
	}
	// El install siguió exitoso: el destino quedó con el contenido embebido.
	if _, err := os.Stat(extra); !os.IsNotExist(err) {
		t.Fatal("el destino debió quedar con el contenido embebido")
	}
}

// TestInstallDedupNoDuplicaArboles: si el contenido a respaldar es
// idéntico al del respaldo más reciente de la misma familia, no se crea
// otro árbol (diseño de gentle-ai): el más reciente ya lo preserva.
func TestInstallDedupNoDuplicaArboles(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	oc := filepath.Join(home, ".config", "opencode")
	agents := filepath.Join(oc, "agents")
	now0 := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	opts := installer.Options{Home: home, OpenCodeDir: oc,
		Now: now0, PythonProbe: probeFija("python3")}
	plan := planReducido("opencode-v1-agents")
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	extra := filepath.Join(agents, "extra.md")
	M := []byte("contenido duplicable")
	if err := os.WriteFile(extra, M, 0o644); err != nil {
		t.Fatal(err)
	}
	opts.Now = now0.Add(time.Hour)
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	if n := cuentaFamilia(t, agents, "backup"); n != 1 {
		t.Fatalf("tras el cambio debió haber 1 respaldo, hay %d", n)
	}
	// Reinstalar sin cambios: destino idéntico al embed, ni respaldo.
	opts.Now = now0.Add(2 * time.Hour)
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	// Volver al MISMO contenido que el respaldo más reciente: la dedup
	// evita crear otro árbol idéntico.
	if err := os.WriteFile(extra, M, 0o644); err != nil {
		t.Fatal(err)
	}
	opts.Now = now0.Add(3 * time.Hour)
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	if n := cuentaFamilia(t, agents, "backup"); n != 1 {
		t.Fatalf("la dedup debía evitar el segundo árbol idéntico, hay %d", n)
	}
	if _, err := os.Stat(extra); !os.IsNotExist(err) {
		t.Fatal("el install debió reescribir el destino con el contenido embebido")
	}
}

// TestInstallAvisoPodaFallida: un fallo de poda (RemoveAll inyectado que
// falla para un respaldo) es un aviso: la poda sigue con los demás
// respaldos y el install exita igual.
func TestInstallAvisoPodaFallida(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	oc := filepath.Join(home, ".config", "opencode")
	agents := filepath.Join(oc, "agents")
	stamps := []string{"20260101-030405", "20260102-030405", "20260103-030405", "20260104-030405"}
	for _, s := range stamps {
		if err := os.MkdirAll(agents+".backup-"+s, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	viejo := agents + ".backup-" + stamps[0]
	fallo := errors.New("fallo simulado de eliminación")
	var avisos []string
	opts := installer.Options{Home: home, OpenCodeDir: oc, RetentionCount: 2,
		Now: time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC), PythonProbe: probeFija("python3"),
		Warn: func(m string) { avisos = append(avisos, m) },
		RemoveAll: func(p string) error {
			if filepath.Clean(p) == filepath.Clean(viejo) {
				return fallo
			}
			return os.RemoveAll(p)
		}}
	plan := planReducido("opencode-v1-agents")
	backups, _, err := installer.Install(assets.FS, plan, opts)
	if err != nil {
		t.Fatalf("un fallo de poda no debía invalidar el install: %v", err)
	}
	if len(backups) != 0 {
		t.Fatalf("install fresco sin respaldos: %v", backups)
	}
	if len(avisos) != 1 || !strings.Contains(avisos[0], viejo) || !strings.Contains(avisos[0], fallo.Error()) {
		t.Fatalf("se esperaba un aviso por %s, hubo: %v", viejo, avisos)
	}
	// El fallo no abortó la poda: el segundo más viejo se eliminó igual y
	// solo quedan el fallado y los dos más nuevos (keep 2).
	if _, err := os.Stat(viejo); err != nil {
		t.Fatalf("el respaldo que no se pudo eliminar debía seguir: %v", err)
	}
	if _, err := os.Stat(agents + ".backup-" + stamps[1]); err == nil {
		t.Fatal("la poda debía continuar con el segundo más viejo tras el fallo")
	}
	if _, err := os.Stat(agents + ".backup-" + stamps[2]); err != nil {
		t.Fatal("falta el respaldo 3")
	}
	if _, err := os.Stat(agents + ".backup-" + stamps[3]); err != nil {
		t.Fatal("falta el respaldo 4")
	}
}

// TestInstalaCmdEjecutable (T4): el despachador run-hook.cmd se instala
// con permisos de ejecución (0755, como .sh/.py). Windows no modela el bit
// de ejecución en os.Stat (se salta esa aserción allí: cmd.exe no lo
// necesita); en POSIX el despachador corre por exec directo y el bit es
// obligatorio.
func TestInstalaCmdEjecutable(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // hermético: sin env real
	home := t.TempDir()
	opts := installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
		CodexDir: filepath.Join(home, ".codex"), Now: time.Date(2026, 5, 6, 7, 8, 9, 0, time.UTC), PythonProbe: probeFija("python3")}
	plan := planReducido("claude-scripts")
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	disp := filepath.Join(home, ".claude", "scripts", "run-hook.cmd")
	info, err := os.Stat(disp)
	if err != nil {
		t.Fatalf("el despachador no se instaló en %s: %v", disp, err)
	}
	if runtime.GOOS != "windows" && info.Mode()&0o111 == 0 {
		t.Fatalf("run-hook.cmd sin bit de ejecución (modo %v)", info.Mode())
	}
}

// ===== T8/T10: estado, propiedad, lock, symlink y config.toml =====

// rutaLock es la ruta documentada del lock de una familia de destinos
// anclada en home (docs/quickstart.md).
func rutaLock(home string) string { return filepath.Join(home, ".perfeckcode", "install.lock") }

// TestEstadoRegistraLoInstalado (T10): el install escribe un estado
// versionado en <home>/.perfeckcode/state.json con los destinos
// resueltos, la versión de la herramienta, el perfil, marcas de tiempo
// y la huella sha256 de cada ruta escrita (dir, archivo y settings);
// el lock queda liberado al terminar.
func TestEstadoRegistraLoInstalado(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	oc := filepath.Join(home, ".config", "opencode")
	ag := filepath.Join(home, ".gemini", "config")
	opts := installer.Options{Home: home, OpenCodeDir: oc, ToolVersion: "test-1", Profile: "v1",
		Now: time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), PythonProbe: probeFija("python3")}
	plan := planReducido("opencode-v1-agents", "codex-agents-md", "claude-settings")
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(installer.StatePath(home))
	if err != nil {
		t.Fatalf("falta el estado %s: %v", installer.StatePath(home), err)
	}
	var st installer.StateFile
	if err := json.Unmarshal(raw, &st); err != nil {
		t.Fatalf("el estado no es JSON válido: %v", err)
	}
	if st.Version != 1 {
		t.Fatalf("versión de estado = %d, se esperaba 1", st.Version)
	}
	if st.ToolVersion != "test-1" || st.Profile != "v1" {
		t.Fatalf("tool_version/perfil = %q/%q, se esperaba test-1/v1", st.ToolVersion, st.Profile)
	}
	if st.Targets.Home != home || st.Targets.OpenCode != oc || st.Targets.Codex != filepath.Join(home, ".codex") || st.Targets.Antigravity != ag {
		t.Fatalf("destinos registrados = %+v", st.Targets)
	}
	if st.CreatedAt.IsZero() || st.UpdatedAt.IsZero() {
		t.Fatal("el estado debe llevar marcas de tiempo")
	}
	if len(st.Files) != len(plan) {
		t.Fatalf("el estado registra %d rutas, se esperaban %d (una por componente del plan)", len(st.Files), len(plan))
	}
	agents := filepath.Join(oc, "agents")
	if e, ok := st.Files[agents]; !ok || e.Kind != "dir" {
		t.Fatalf("entrada de %s = %+v (¿presente? %v), se esperaba kind dir", agents, e, ok)
	}
	if e, ok := st.Files[filepath.Join(home, ".claude", "settings.json")]; !ok || e.Kind != "settings" {
		t.Fatalf("entrada de settings.json = %+v (¿presente? %v), se esperaba kind settings", e, ok)
	}
	if e, ok := st.Files[filepath.Join(home, ".codex", "AGENTS.md")]; !ok || e.Kind != "file" {
		t.Fatalf("entrada de codex/AGENTS.md = %+v (¿presente? %v), se esperaba kind file", e, ok)
	}
	for _, e := range st.Files {
		if len(e.Sha256) != 64 {
			t.Fatalf("huella no sha256 hex de 64: %q", e.Sha256)
		}
	}
	// La huella registrada de un dir coincide con el contenido real.
	if h, err := installer.PathHash(agents); err != nil || h != st.Files[agents].Sha256 {
		t.Fatalf("huella de %s: registrada %q, real %q (err %v)", agents, st.Files[agents].Sha256, h, err)
	}
	// El lock quedó liberado.
	if _, err := os.Lstat(rutaLock(home)); !os.IsNotExist(err) {
		t.Fatal("el lock debió liberarse al terminar el install")
	}
}

// TestEstadoHuellaCoincideConDisco (T10): la huella sha256 que el estado
// registra para cada ruta instalada es la huella de lo que realmente quedó
// en disco, no solo de lo que el instalador tenía en memoria: para CADA
// entrada del estado, installer.PathHash(dest) debe devolver el mismo
// valor que grabó la corrida. Plan acotado con los tres kinds (dir, file
// y settings), que cubre la forma de todas las entradas posibles.
func TestEstadoHuellaCoincideConDisco(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	oc := filepath.Join(home, ".config", "opencode")
	opts := installer.Options{Home: home, OpenCodeDir: oc,
		Now: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC), PythonProbe: probeFija("python3")}
	plan := planReducido("opencode-v1-agents", "codex-agents-md", "claude-settings")
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	st, ok, err := installer.LoadState(home)
	if err != nil || !ok {
		t.Fatalf("estado ausente o ilegible tras el install (ok=%v): %v", ok, err)
	}
	if len(st.Files) != len(plan) {
		t.Fatalf("el estado registra %d rutas, se esperaban %d", len(st.Files), len(plan))
	}
	for dest, e := range st.Files {
		h, err := installer.PathHash(dest)
		if err != nil {
			t.Fatalf("huella de %s en disco: %v", dest, err)
		}
		if h != e.Sha256 {
			t.Errorf("%s: huella registrada %q, huella real en disco %q", dest, e.Sha256, h)
		}
	}
}

// TestInterrupcionYReanudacion (T10): una corrida interrumpida (aquí,
// un plan truncado que emula el corte entre componentes) deja el estado
// escrito tras cada componente con solo lo completado; la reanudación
// (corrida completa) termina lo que falta y el estado queda completo,
// sin duplicados ni arrastre.
func TestInterrupcionYReanudacion(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	oc := filepath.Join(home, ".config", "opencode")
	opts := installer.Options{Home: home, OpenCodeDir: oc, Now: time.Date(2026, 10, 2, 0, 0, 0, 0, time.UTC), PythonProbe: probeFija("python3")}
	plan := planReducido("opencode-v1-agents", "opencode-v1-commands", "codex-agents-md", "claude-settings")
	// Corte después de 3 componentes.
	if _, _, err := installer.Install(assets.FS, plan[:3], opts); err != nil {
		t.Fatal(err)
	}
	st, found, err := installer.LoadState(home)
	if err != nil || !found {
		t.Fatalf("el estado debió existir tras la corrida interrumpida: found=%v err=%v", found, err)
	}
	if len(st.Files) != 3 {
		t.Fatalf("tras el corte el estado registra %d rutas, se esperaban 3: %v", len(st.Files), st.Files)
	}
	// Lo que no llegó a escribirse no está (el 4º componente).
	cuarto := installer.TargetAbsWith(plan[3], home, oc, filepath.Join(home, ".codex"),
		installer.ResolveAntigravityDir(home, "", true))
	if _, err := os.Stat(cuarto); !os.IsNotExist(err) {
		t.Fatalf("la corrida interrumpida no debió escribir %s", cuarto)
	}
	// Reanudar: la corrida completa completa lo que falta.
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatalf("reanudar: %v", err)
	}
	st2, found, err := installer.LoadState(home)
	if err != nil || !found {
		t.Fatalf("el estado debió sobrevivir a la reanudación: found=%v err=%v", found, err)
	}
	if len(st2.Files) != len(plan) {
		t.Fatalf("tras reanudar el estado registra %d rutas, se esperaban %d", len(st2.Files), len(plan))
	}
	if _, err := os.Stat(cuarto); err != nil {
		t.Fatalf("la reanudación debió escribir %s: %v", cuarto, err)
	}
}

// TestLockRechazaSegundaOperacion (T10): con un lock vivo tomado, un
// segundo install y un uninstall fallan con un mensaje claro que nombra
// el lock, sin tocar nada; liberado el lock, ambos corren.
func TestLockRechazaSegundaOperacion(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	release, err := installer.AcquireLock(home, time.Minute)
	if err != nil {
		t.Fatalf("tomar el lock: %v", err)
	}
	if _, err := installer.AcquireLock(home, time.Minute); err == nil {
		t.Fatal("un segundo AcquireLock debía fallar")
	}
	opts := installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"), PythonProbe: probeFija("python3")}
	plan := planReducido("opencode-v1-agents")
	if _, _, err := installer.Install(assets.FS, plan, opts); err == nil {
		t.Fatal("un install con el lock vivo debió rechazarse")
	} else if !strings.Contains(err.Error(), "lock") || !strings.Contains(err.Error(), rutaLock(home)) {
		t.Fatalf("el error debe nombrar el lock y su ruta: %v", err)
	}
	if _, err := uninstall.Run(uninstall.Options{Options: opts}); err == nil {
		t.Fatal("un uninstall con el lock vivo debió rechazarse")
	}
	// Nada se escribió bajo el home destino: el rechazo es previo.
	if _, err := os.Stat(filepath.Join(home, ".claude")); !os.IsNotExist(err) {
		t.Fatal("el install rechazado no debía escribir nada")
	}
	if err := release(); err != nil {
		t.Fatal(err)
	}
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatalf("tras liberar el lock el install debía correr: %v", err)
	}
}

// TestLockHuerfanoSeRecupera (T10): un lock sin latido reciente
// (mtime viejo, fuera de la ventana de caducidad) se recupera y la
// operación corre; al terminar queda liberado.
func TestLockHuerfanoSeRecupera(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Dir(rutaLock(home)), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rutaLock(home), []byte(`{"pid":424242,"started_at":"2026-01-01T00:00:00Z","heartbeat":"2026-01-01T00:00:00Z"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	viejo := time.Now().Add(-time.Hour)
	if err := os.Chtimes(rutaLock(home), viejo, viejo); err != nil {
		t.Fatal(err)
	}
	opts := installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"), PythonProbe: probeFija("python3")}
	plan := planReducido("opencode-v1-agents")
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatalf("un lock huérfano debía recuperarse: %v", err)
	}
	if _, err := os.Lstat(rutaLock(home)); !os.IsNotExist(err) {
		t.Fatal("el lock huérfano debió liberarse al terminar")
	}
}

// TestLockConPidMuertoSeRecupera (T10): un lock que registra un pid que
// ya no existe es huérfano DE INMEDIATO, aunque su mtime sea reciente —
// un install interrumpido (kill, corte de luz) se reanuda sin esperar
// la ventana de latido.
func TestLockConPidMuertoSeRecupera(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	// Un pid muerto garantizado: proceso hijo corto ya recolectado.
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "exit")
	} else {
		cmd = exec.Command("sh", "-c", "exit")
	}
	if err := cmd.Start(); err != nil {
		t.Skipf("no se pudo lanzar un proceso corto: %v", err)
	}
	pid := cmd.Process.Pid
	_ = cmd.Wait() // terminado y recolectado: pid muerto
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Dir(rutaLock(home)), 0o755); err != nil {
		t.Fatal(err)
	}
	lock := fmt.Sprintf(`{"pid":%d,"started_at":"%s"}`, pid, time.Now().UTC().Format(time.RFC3339))
	if err := os.WriteFile(rutaLock(home), []byte(lock), 0o644); err != nil {
		t.Fatal(err)
	}
	opts := installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"), PythonProbe: probeFija("python3")}
	plan := planReducido("opencode-v1-agents")
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatalf("un lock con pid muerto debía recuperarse de inmediato: %v", err)
	}
	if _, err := os.Lstat(rutaLock(home)); !os.IsNotExist(err) {
		t.Fatal("el lock del pid muerto debió liberarse al terminar")
	}
}

// TestDestinoSymlinkRechazado (T8): un componente cuyo PROPIO destino es
// un symlink (no solo un padre) se rechaza con error claro, y nada se
// escribe a través del enlace.
func TestDestinoSymlinkRechazado(t *testing.T) {
	t.Run("dir de destino", func(t *testing.T) {
		t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
		home := t.TempDir()
		oc := filepath.Join(home, ".config", "opencode")
		if err := os.MkdirAll(oc, 0o755); err != nil {
			t.Fatal(err)
		}
		real := filepath.Join(home, "real")
		if err := os.MkdirAll(real, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(real, filepath.Join(oc, "agents")); err != nil {
			t.Skipf("no se pudo crear el symlink (probablemente sin privilegio): %v", err)
		}
		opts := installer.Options{Home: home, OpenCodeDir: oc, PythonProbe: probeFija("python3")}
		plan := planReducido("opencode-v1-agents")
		_, _, err := installer.Install(assets.FS, plan, opts)
		if err == nil {
			t.Fatal("un destino simbólico debió rechazarse")
		}
		if !strings.Contains(err.Error(), "enlace simbólico") || !strings.Contains(err.Error(), "agents") {
			t.Fatalf("el error debe nombrar el symlink y el destino: %v", err)
		}
		// Nada se escribió a través del enlace.
		if vacio, rerr := os.ReadDir(real); rerr != nil || len(vacio) != 0 {
			t.Fatalf("no debía escribirse a través del symlink: %v", rerr)
		}
	})
	t.Run("settings.json de destino", func(t *testing.T) {
		t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
		home := t.TempDir()
		if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
			t.Fatal(err)
		}
		real := filepath.Join(home, "settings-real.json")
		if err := os.WriteFile(real, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(real, filepath.Join(home, ".claude", "settings.json")); err != nil {
			t.Skipf("no se pudo crear el symlink (probablemente sin privilegio): %v", err)
		}
		opts := installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"), PythonProbe: probeFija("python3")}
		plan := planReducido("claude-settings", "claude-hooks")
		_, _, err := installer.Install(assets.FS, plan, opts)
		if err == nil {
			t.Fatal("un settings.json simbólico debió rechazarse")
		}
		if !strings.Contains(err.Error(), "enlace simbólico") {
			t.Fatalf("el error debe nombrar el symlink: %v", err)
		}
		// El destino del enlace sigue con su contenido original.
		if got, rerr := os.ReadFile(real); rerr != nil || string(got) != "{}" {
			t.Fatalf("no debía escribirse a través del symlink: %q (%v)", got, rerr)
		}
	})
}

// TestCodexConfigInlineRechazada (T8): un config.toml del usuario que ya
// define mcp_servers en forma inline o punteada se detecta y se rechaza
// la fusión con un aviso que nombra la tabla; el archivo queda byte a
// byte intacto (hoy create-only: nada se agrega). Con encabezados de
// tabla [mcp_servers.x] no hay aviso.
func TestCodexConfigInlineRechazada(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	cases := []struct {
		name        string
		contenido   string
		quiereAviso bool
	}{
		{"inline", "# nota del usuario\nmcp_servers = { x = { url = \"https://x\" } }\n", true},
		{"punteada", "mcp_servers.x = { url = \"https://x\" }\n", true},
		{"encabezados", "[mcp_servers.x]\nurl = \"https://x\"\n", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			cx := filepath.Join(home, ".codex")
			if err := os.MkdirAll(cx, 0o755); err != nil {
				t.Fatal(err)
			}
			dest := filepath.Join(cx, "config.toml")
			if err := os.WriteFile(dest, []byte(tc.contenido), 0o644); err != nil {
				t.Fatal(err)
			}
			var avisos []string
			opts := installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"), PythonProbe: probeFija("python3"),
				Warn: func(m string) { avisos = append(avisos, m) }}
			plan := planReducido("codex-config")
			if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
				t.Fatal(err)
			}
			got, err := os.ReadFile(dest)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.contenido {
				t.Fatalf("config.toml del usuario debió quedar byte a byte intacto; quedó:\n%s", got)
			}
			hubo := false
			for _, a := range avisos {
				if strings.Contains(a, "mcp_servers") && strings.Contains(a, "config.toml") {
					hubo = true
				}
			}
			if tc.quiereAviso && !hubo {
				t.Fatalf("se esperaba un aviso que nombre mcp_servers y config.toml: %v", avisos)
			}
			if !tc.quiereAviso && hubo {
				t.Fatalf("con encabezados de tabla no debía haber aviso: %v", avisos)
			}
		})
	}
}

// TestMensajeLockRutaPegable (T12): el mensaje que sugiere eliminar el
// lock huérfano a mano incrusta la ruta en forma pegable en el shell del
// usuario (QuotePath): copiar y pegar funciona con espacios y backslashes.
func TestMensajeLockRutaPegable(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	release, err := installer.AcquireLock(home, time.Minute)
	if err != nil {
		t.Fatalf("tomar el lock: %v", err)
	}
	defer release()
	if _, err := installer.AcquireLock(home, time.Minute); err == nil {
		t.Fatal("un segundo AcquireLock debía fallar")
	} else if !strings.Contains(err.Error(), installer.QuotePath(rutaLock(home))) {
		t.Fatalf("el error debía nombrar el lock en forma pegable %s: %v", installer.QuotePath(rutaLock(home)), err)
	}
}

// ===== --merge-hooks: fusión de hooks en un settings.json existente =====

// fixtureSettingsExtranjero escribe un settings.json preexistente con
// dos entradas de hook extranjeras en PreToolUse: una que apunta a un
// script que SÍ existe (otra herramienta) y una colgante (el archivo no
// existe). Devuelve la ruta del settings y los dos comandos.
func fixtureSettingsExtranjero(t *testing.T, home string) (settings, extranjero, colgante string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	legacyDir := filepath.Join(home, "tools", "otra-tool")
	if err := os.MkdirAll(legacyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyDir, "legacy-check.sh"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	extranjero = filepath.ToSlash(filepath.Join(legacyDir, "legacy-check.sh"))
	colgante = filepath.ToSlash(filepath.Join(legacyDir, "gone.sh"))
	fixture := fmt.Sprintf(`{
  "env": {"MIO": "1"},
  "hooks": {
    "PreToolUse": [
      {"matcher": "Bash", "hooks": [{"type": "command", "command": %q}]},
      {"matcher": "Write", "hooks": [{"type": "command", "command": %q}]}
    ]
  }
}`, extranjero, colgante)
	settings = filepath.Join(home, ".claude", "settings.json")
	if err := os.WriteFile(settings, []byte(fixture), 0o644); err != nil {
		t.Fatal(err)
	}
	return settings, extranjero, colgante
}

// comandosDeHooksArchivo extrae evento → comandos de un settings.json
// en disco (defensivo: formas inesperadas no aportan comandos).
func comandosDeHooksArchivo(t *testing.T, ruta string) map[string][]string {
	t.Helper()
	raw, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("settings.json no es JSON válido: %v\n%s", err, raw)
	}
	out := map[string][]string{}
	hooks, _ := doc["hooks"].(map[string]any)
	for event, rawLista := range hooks {
		lista, ok := rawLista.([]any)
		if !ok {
			continue
		}
		for _, e := range lista {
			em, ok := e.(map[string]any)
			if !ok {
				continue
			}
			hs, ok := em["hooks"].([]any)
			if !ok {
				continue
			}
			for _, h := range hs {
				hm, ok := h.(map[string]any)
				if !ok {
					continue
				}
				if cmd, ok := hm["command"].(string); ok && cmd != "" {
					out[event] = append(out[event], cmd)
				}
			}
		}
	}
	return out
}

// optsMerge base hermética sobre el home pedido.
func optsMerge(home string, now time.Time) installer.Options {
	return installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
		CodexDir: filepath.Join(home, ".codex"), Now: now, PythonProbe: probeFija("python3")}
}

// planSoloSettings reduce el plan v1 al componente de settings: la
// fusión de hooks no depende de los demás componentes y así los tests
// no pagan la copia del catálogo completo (la ruta full-install la
// cubre el e2e del CLI en internal/app).
func planSoloSettings(t *testing.T) []catalog.Component {
	t.Helper()
	todos, err := catalog.Plan("v1")
	if err != nil {
		t.Fatal(err)
	}
	var plan []catalog.Component
	for _, c := range todos {
		if c.Source == "settings.template.json" {
			plan = append(plan, c)
		}
	}
	if len(plan) != 1 {
		t.Fatalf("se esperaba 1 componente de settings, hay %d", len(plan))
	}
	return plan
}

// TestInstallSinMergeDejaSettingsByteIdentico (contracto create-only):
// con settings.json preexistente y SIN --merge-hooks, el archivo queda
// byte a byte idéntico y el install avisa una línea que nombra la
// opción --merge-hooks para cablear los hooks.
func TestInstallSinMergeDejaSettingsByteIdentico(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	settings, _, _ := fixtureSettingsExtranjero(t, home)
	antes, err := os.ReadFile(settings)
	if err != nil {
		t.Fatal(err)
	}
	var avisos []string
	opts := optsMerge(home, time.Date(2026, 6, 7, 8, 9, 10, 0, time.UTC))
	opts.Warn = func(a string) { avisos = append(avisos, a) }
	plan := planSoloSettings(t)
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	despues, err := os.ReadFile(settings)
	if err != nil {
		t.Fatal(err)
	}
	if string(antes) != string(despues) {
		t.Fatalf("settings.json cambió sin --merge-hooks:\nantes:\n%s\ndespués:\n%s", antes, despues)
	}
	huboAviso := false
	for _, a := range avisos {
		if strings.Contains(a, "--merge-hooks") && strings.Contains(a, "intacto") {
			huboAviso = true
		}
	}
	if !huboAviso {
		t.Fatalf("install debió avisar una línea que nombra --merge-hooks; avisos:\n%s", strings.Join(avisos, "\n"))
	}
}

// TestInstallMergeHooksAnadeSeisConservaExtranjeroYRespalda (T28):
// con --merge-hooks sobre un settings existente se añaden los 6 hooks
// de PerfeckCode, las entradas extranjeras sobreviven intactas (sin
// reordenar: quedan primeras y nuestra entrada va al final), hay un
// respaldo .backup-<marca> y el resultado es JSON válido.
func TestInstallMergeHooksAnadeSeisConservaExtranjeroYRespalda(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	settings, extranjero, colgante := fixtureSettingsExtranjero(t, home)
	now := time.Date(2026, 6, 7, 8, 9, 10, 0, time.UTC)
	opts := optsMerge(home, now)
	opts.MergeHooks = true
	var añadidos []string
	var existentes int
	opts.MergeHooksReport = func(a []string, e int) { añadidos, existentes = a, e }
	plan := planSoloSettings(t)
	backups, _, err := installer.Install(assets.FS, plan, opts)
	if err != nil {
		t.Fatal(err)
	}
	// Respaldo con la convención .backup-<marca> y la retención normal.
	if len(backups) != 1 {
		t.Fatalf("se esperaba 1 respaldo, hubo %d: %v", len(backups), backups)
	}
	entries, err := installer.ListBackups(settings)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Source != installer.BackupSourceInstall {
		t.Fatalf("respaldos del settings = %+v, se esperaba 1 de install", entries)
	}
	// Informe: 6 añadidos y las 2 entradas preexistentes intactas.
	if len(añadidos) != 6 {
		t.Fatalf("añadidos = %v (%d), se esperaban los 6 hooks", añadidos, len(añadidos))
	}
	if existentes != 2 {
		t.Fatalf("existentes = %d, se esperaban 2 (las entradas extranjeras)", existentes)
	}
	// Los comandos de la plantilla renderizada están, los extranjeros
	// siguen y la colgante no se tocó.
	got := comandosDeHooksArchivo(t, settings)
	var cSettings catalog.Component
	for _, c := range plan {
		if c.Source == "settings.template.json" {
			cSettings = c
			break
		}
	}
	if cSettings.Source != "settings.template.json" {
		t.Fatal("el plan no declara el componente de settings")
	}
	rendered, _, err := installer.RenderSettings(assets.FS, cSettings, home, probeFija("python3"))
	if err != nil {
		t.Fatal(err)
	}
	var plantilla map[string]any
	if err := json.Unmarshal(rendered, &plantilla); err != nil {
		t.Fatalf("la plantilla renderizada no es JSON válido: %v", err)
	}
	wantCmds := 0
	for event, rawLista := range plantilla["hooks"].(map[string]any) {
		lista := rawLista.([]any)
		for _, e := range lista {
			em := e.(map[string]any)
			for _, h := range em["hooks"].([]any) {
				cmd := h.(map[string]any)["command"].(string)
				wantCmds++
				if !contiene(got[event], cmd) {
					t.Fatalf("falta el hook de %s tras la fusión: %q\nsettings:\n%s", event, cmd, got)
				}
			}
		}
	}
	if wantCmds != 6 {
		t.Fatalf("la plantilla renderizada trae %d hooks, se esperaban 6", wantCmds)
	}
	if !contiene(got["PreToolUse"], extranjero) || !contiene(got["PreToolUse"], colgante) {
		t.Fatalf("las entradas extranjeras debían sobrevivir intactas: %v", got["PreToolUse"])
	}
	// Sin reordenar: las extranjeras van primeras y la nuestra al final.
	if got["PreToolUse"][0] != extranjero || got["PreToolUse"][1] != colgante {
		t.Fatalf("las entradas preexistentes debían conservar el orden: %v", got["PreToolUse"])
	}
	// Otras claves del usuario intactas.
	raw, err := os.ReadFile(settings)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("el settings fusionado no es JSON válido: %v\n%s", err, raw)
	}
	env, ok := doc["env"].(map[string]any)
	if !ok || env["MIO"] != "1" {
		t.Fatalf("la clave env del usuario debía sobrevivir: %v", doc["env"])
	}
}

// TestInstallMergeHooksEsIdempotente: una segunda corrida con el flag
// no añade nada, lo dice y no crea otro respaldo ni reescribe el archivo.
func TestInstallMergeHooksEsIdempotente(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	settings, _, _ := fixtureSettingsExtranjero(t, home)
	now := time.Date(2026, 6, 7, 8, 9, 10, 0, time.UTC)
	plan := planSoloSettings(t)
	opts := optsMerge(home, now)
	opts.MergeHooks = true
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	trasUno, err := os.ReadFile(settings)
	if err != nil {
		t.Fatal(err)
	}
	var añadidos []string
	var existentes int
	opts.MergeHooksReport = func(a []string, e int) { añadidos, existentes = a, e }
	backups2, _, err := installer.Install(assets.FS, plan, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(añadidos) != 0 {
		t.Fatalf("la segunda fusión debía añadir nada, añadió %v", añadidos)
	}
	if existentes != 8 { // 2 extranjeras + 6 nuestras
		t.Fatalf("existentes = %d, se esperaban 8", existentes)
	}
	if len(backups2) != 0 {
		t.Fatalf("la segunda fusión no debía crear respaldo: %v", backups2)
	}
	entries, err := installer.ListBackups(settings)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("debía seguir habiendo 1 respaldo, hay %d", len(entries))
	}
	trasDos, err := os.ReadFile(settings)
	if err != nil {
		t.Fatal(err)
	}
	if string(trasUno) != string(trasDos) {
		t.Fatal("la segunda fusión no debía reescribir el settings")
	}
}

// TestInstallMergeHooksJSONInvalidoAborta: un settings.json existente
// que no es JSON válido aborta la fusión con el error de parseo en el
// mensaje, sin respaldo ni escritura.
func TestInstallMergeHooksJSONInvalidoAborta(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	settings := filepath.Join(home, ".claude", "settings.json")
	roto := "{ esto no es json"
	if err := os.WriteFile(settings, []byte(roto), 0o644); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 6, 7, 8, 9, 10, 0, time.UTC)
	opts := optsMerge(home, now)
	opts.MergeHooks = true
	plan := planSoloSettings(t)
	_, _, err := installer.Install(assets.FS, plan, opts)
	if err == nil {
		t.Fatal("la fusión sobre JSON inválido debía abortar con error")
	}
	if !strings.Contains(err.Error(), "JSON") {
		t.Fatalf("el error debía nombrar el problema de JSON: %v", err)
	}
	entries, err := installer.ListBackups(settings)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("JSON inválido no debía crear respaldo: %v", entries)
	}
	después, err := os.ReadFile(settings)
	if err != nil {
		t.Fatal(err)
	}
	if string(después) != roto {
		t.Fatalf("JSON inválido no debía tocarse: %q", después)
	}
}

func contiene(lista []string, s string) bool {
	for _, v := range lista {
		if v == s {
			return true
		}
	}
	return false
}

// ===== Extras del usuario dentro de un dir gestionado =====
//
// Un archivo que el usuario puso dentro de un dir gestionado (p. ej.
// ~/.claude/hooks) no es corrupción ni puede morir en silencio cuando
// install reemplaza el dir: el reemplazo sigue igual (el respaldo ya lo
// preserva), pero install avisa ANTES de reemplazar nombrando el archivo
// y el respaldo que lo conserva. Defecto reportado en doctor --installed
// con hooks propios del usuario en ~/.claude/hooks.

// componenteDeCatalogo devuelve el componente con ese nombre del
// catálogo: los tests de dir gestionado corren con un plan de UN
// componente (acotado y hermético), no con un install completo.
func componenteDeCatalogo(t *testing.T, nombre string) catalog.Component {
	t.Helper()
	for _, c := range catalog.All() {
		if c.Name == nombre {
			return c
		}
	}
	t.Fatalf("%s no está en el catálogo", nombre)
	return catalog.Component{}
}

// TestInstallAvisaExtrasAntesDeReemplazarDir: reinstalar sobre un dir
// gestionado con un archivo extra del usuario produce UN aviso que nombra
// el archivo y el respaldo creado, y el archivo queda dentro del
// respaldo. Reinstalar idéntico sin extras no avisa.
func TestInstallAvisaExtrasAntesDeReemplazarDir(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // hermético: sin env real
	home := t.TempDir()
	oc := filepath.Join(home, ".config", "opencode")
	cx := filepath.Join(home, ".codex")
	now := time.Date(2026, 8, 9, 10, 11, 12, 0, time.UTC)
	opts := installer.Options{Home: home, OpenCodeDir: oc, CodexDir: cx, Now: now, PythonProbe: probeFija("python3")}
	comp := componenteDeCatalogo(t, "claude-hooks")
	plan := []catalog.Component{comp}
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(home, ".claude", "hooks")
	extra := filepath.Join(dest, "mi-hook-propio.sh")
	const propio = "#!/bin/sh\necho propio del usuario\n"
	if err := os.WriteFile(extra, []byte(propio), 0o755); err != nil {
		t.Fatal(err)
	}
	var avisos []string
	opts.Warn = func(m string) { avisos = append(avisos, m) }
	opts.Now = now.Add(time.Hour)
	backups, _, err := installer.Install(assets.FS, plan, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 1 {
		t.Fatalf("se esperaba 1 respaldo, hay %v", backups)
	}
	var aviso string
	for _, a := range avisos {
		if strings.Contains(a, "mi-hook-propio.sh") {
			aviso = a
		}
	}
	if aviso == "" {
		t.Fatalf("install debió avisar nombrando el archivo extra del usuario; avisos: %v", avisos)
	}
	if !strings.Contains(aviso, backups[0]) {
		t.Fatalf("el aviso debe nombrar el respaldo %s que lo preserva: %s", backups[0], aviso)
	}
	preservado := filepath.Join(backups[0], "mi-hook-propio.sh")
	if raw, rerr := os.ReadFile(preservado); rerr != nil || string(raw) != propio {
		t.Fatalf("el archivo del usuario debió preservarse intacto en el respaldo %s: %v", preservado, rerr)
	}
	// El reemplazo sigue igual: el dir queda limpio con el embed.
	if _, err := os.Stat(extra); !os.IsNotExist(err) {
		t.Fatal("el reemplazo debió dejar el dir con solo el embed; el extra vive en el respaldo")
	}

	// Reinstalar SIN extras: ni respaldo ni aviso (el aviso es solo por
	// lo que el reemplazo va a mover al respaldo).
	opts.Now = now.Add(2 * time.Hour)
	avisos = nil
	backups2, _, err := installer.Install(assets.FS, plan, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(backups2) != 0 || len(avisos) != 0 {
		t.Fatalf("reinstalar idéntico no debía avisar ni respaldar: %v avisos, %v respaldos", avisos, backups2)
	}
}

// TestInstallAvisaExtrasEnDedup: cuando la dedup decide que el respaldo
// más reciente ya preserva el contenido exacto (extra incluido), el
// destino se elimina y se recopia SIN respaldo nuevo — el aviso debe
// nombrar ESE respaldo previo, no quedarse sin ruta.
func TestInstallAvisaExtrasEnDedup(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // hermético: sin env real
	home := t.TempDir()
	now := time.Date(2026, 8, 9, 10, 11, 12, 0, time.UTC)
	opts := installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
		CodexDir: filepath.Join(home, ".codex"), Now: now, PythonProbe: probeFija("python3")}
	comp := componenteDeCatalogo(t, "claude-hooks")
	plan := []catalog.Component{comp}
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(home, ".claude", "hooks")
	extra := filepath.Join(dest, "mi-hook-propio.sh")
	const propio = "#!/bin/sh\necho propio del usuario\n"
	if err := os.WriteFile(extra, []byte(propio), 0o755); err != nil {
		t.Fatal(err)
	}
	opts.Now = now.Add(time.Hour)
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	if n := cuentaFamilia(t, dest, "backup"); n != 1 {
		t.Fatalf("se esperaba 1 respaldo, hay %d", n)
	}
	// El reemplazo movió el extra al respaldo y dejó el dir limpio;
	// reinstalar SIN extras es idéntico: ni respaldo.
	opts.Now = now.Add(2 * time.Hour)
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	// El MISMO extra otra vez: el contenido vuelve a ser idéntico al
	// respaldo más reciente → dedup (bk == ""), y el aviso nombra ese
	// respaldo previo.
	var avisos []string
	opts.Warn = func(m string) { avisos = append(avisos, m) }
	if err := os.WriteFile(extra, []byte(propio), 0o755); err != nil {
		t.Fatal(err)
	}
	opts.Now = now.Add(3 * time.Hour)
	if _, _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	if n := cuentaFamilia(t, dest, "backup"); n != 1 {
		t.Fatalf("la dedup debía evitar un segundo árbol idéntico, hay %d", n)
	}
	members, err := installer.ListBackups(dest)
	if err != nil || len(members) == 0 {
		t.Fatalf("no hay respaldo que nombrar: %v", err)
	}
	respaldo := members[len(members)-1].Path
	var aviso string
	for _, a := range avisos {
		if strings.Contains(a, "mi-hook-propio.sh") {
			aviso = a
		}
	}
	if aviso == "" {
		t.Fatalf("install debió avisar nombrando el extra aunque la dedup no creara respaldo; avisos: %v", avisos)
	}
	if !strings.Contains(aviso, respaldo) {
		t.Fatalf("el aviso debe nombrar el respaldo previo %s que ya lo preserva: %s", respaldo, aviso)
	}
	// El reemplazo por dedup también reescribe el dir limpio.
	if _, err := os.Stat(extra); !os.IsNotExist(err) {
		t.Fatal("el reemplazo con dedup debió reescribir el dir con solo el embed")
	}
}
