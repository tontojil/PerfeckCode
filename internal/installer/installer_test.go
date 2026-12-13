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
