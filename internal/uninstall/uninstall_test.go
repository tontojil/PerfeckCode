package uninstall_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/tontojil/perfeckcode/internal/installer"
	"github.com/tontojil/perfeckcode/internal/uninstall"
)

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
