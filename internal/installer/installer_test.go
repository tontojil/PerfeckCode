package installer_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/tontojil/perfeckcode/internal/assets"
	"github.com/tontojil/perfeckcode/internal/catalog"
	"github.com/tontojil/perfeckcode/internal/installer"
	"github.com/tontojil/perfeckcode/internal/uninstall"
)

// TestInstallSkipsIdentical verifica la optimización: reinstalar lo
// idéntico no crea respaldos ni recopia.
func TestInstallSkipsIdentical(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // hermético: sin env real
	home := t.TempDir()
	opts := installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
		Now: time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)}
	plan, _ := catalog.Plan("v1")
	if _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	backups, err := installer.Install(assets.FS, plan, opts)
	if err != nil {
		t.Fatal(err)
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
	opts := installer.Options{Home: home, OpenCodeDir: ocDir, Now: now}

	plan, err := catalog.Plan("v1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := installer.Install(assets.FS, plan, opts); err != nil {
		t.Fatal(err)
	}
	// Agentes y primario V1.
	if _, err := os.Stat(filepath.Join(ocDir, "agents", "tonto-jil.md")); err != nil {
		t.Fatalf("falta primario v1: %v", err)
	}
	if _, err := os.Stat(filepath.Join(ocDir, "cli.json")); !os.IsNotExist(err) {
		t.Fatal("V1 no debe instalar cli.json")
	}
	// settings.json creado desde la plantilla.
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
	backups, err := installer.Install(assets.FS, plan2, opts)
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
				CodexDir: filepath.Join(home, ".codex"), Now: now}, legacy
		}},
		{"flag", func(t *testing.T, home string) (installer.Options, string) {
			ag := filepath.Join(home, "ag-por-flag")
			return installer.Options{Home: home, OpenCodeDir: filepath.Join(home, ".config", "opencode"),
				CodexDir: filepath.Join(home, ".codex"), AntigravityDir: ag, Now: now}, ag
		}},
		{"home explícito gana a la env", func(t *testing.T, home string) (installer.Options, string) {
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
			plan, err := catalog.Plan("v1")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := installer.Install(assets.FS, plan, opts); err != nil {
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
