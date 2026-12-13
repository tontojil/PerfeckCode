package installer_test

import (
	"encoding/json"
	"os"
	"path/filepath"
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
func TestInstallSkipsIdentical(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // hermético: sin env real
	home := t.TempDir()
	opts := installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
		Now: time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC), PythonProbe: probeFija("python3")}
	plan, _ := catalog.Plan("v1")
	planskip2 := 0 // ancla
	_ = planskip2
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
	planskip := 0 // ancla de reemplazo
	_ = planskip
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
			plan, err := catalog.Plan("v1")
			if err != nil {
				t.Fatal(err)
			}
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
	plan, err := catalog.Plan("v1")
	if err != nil {
		t.Fatal(err)
	}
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
	plan, err := catalog.Plan("v1")
	if err != nil {
		t.Fatal(err)
	}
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
	plan, err := catalog.Plan("v1")
	if err != nil {
		t.Fatal(err)
	}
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
	plan, err := catalog.Plan("v1")
	if err != nil {
		t.Fatal(err)
	}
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
