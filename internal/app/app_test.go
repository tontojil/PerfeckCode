package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestExitCodes fija el contrato de códigos: uso incorrecto (sin
// subcomando o desconocido) es 1; help/version son 0. Hallazgos OCR de la PR #8.
func TestExitCodes(t *testing.T) {
	cases := []struct {
		name string
		args []string
		Code int
	}{
		{"sin subcomando", nil, 1},
		{"help", []string{"help"}, 0},
		{"version flag", []string{"--version"}, 0},
		{"desconocido", []string{"nope"}, 1},
		{"verify", []string{"verify"}, 0},
		{"install v3", []string{"install", "--version", "v3"}, 1},
		{"install -h", []string{"install", "-h"}, 0},
		{"doctor --help", []string{"doctor", "--help"}, 0},
		{"install posicional", []string{"install", "v2"}, 1},
		{"help posicional", []string{"help", "xyz"}, 1},
		{"version posicional", []string{"-v", "install"}, 1},
		{"doctor posicional", []string{"doctor", "x"}, 1},
	}
	for _, tc := range cases {
		var out, errb bytes.Buffer
		if got := Run(tc.args, &out, &errb); got != tc.Code {
			t.Fatalf("%s: exit = %d, se esperaba %d (out=%q err=%q)", tc.name, got, tc.Code, out.String(), errb.String())
		}
	}
}

// TestRunFullCycle es el e2e del CLI contra un home temporal:
// install -> doctor --installed -> uninstall, con settings.json intacto.
func TestRunFullCycle(t *testing.T) {
	home := t.TempDir()
	run := func(args ...string) int {
		var out, errb bytes.Buffer
		code := Run(args, &out, &errb)
		if code != 0 {
			t.Fatalf("%v: exit %d\nstdout=%s\nstderr=%s", args, code, out.String(), errb.String())
		}
		return code
	}
	// --opencode-dir explícito: con solo --home, un XDG_CONFIG_HOME seteado
	// en el entorno (CI) movería opencode fuera del home temporal.
	ocDir := filepath.Join(home, ".config", "opencode")
	run("install", "--version", "v1", "--home", home, "--opencode-dir", ocDir)
	run("doctor", "--version", "v1", "--home", home, "--opencode-dir", ocDir, "--installed")
	if _, err := os.Stat(filepath.Join(home, ".config", "opencode", "agents", "tonto-jil.md")); err != nil {
		t.Fatalf("falta agente instalado: %v", err)
	}
	// Codex y Antigravity quedan instalados por el mismo comando.
	for _, rel := range []string{
		filepath.Join(".codex", "AGENTS.md"),
		filepath.Join(".codex", "agents", "depurador.toml"),
		filepath.Join(".codex", "config.toml"),
		filepath.Join(".gemini", "config", "rules", "perfeckcode-core.md"),
		filepath.Join(".gemini", "config", "agents", "depurador.md"),
		filepath.Join(".gemini", "config", "mcp_config.json"),
	} {
		if _, err := os.Stat(filepath.Join(home, rel)); err != nil {
			t.Fatalf("falta %s tras install: %v", rel, err)
		}
	}
	run("uninstall", "--home", home, "--opencode-dir", ocDir)
	if _, err := os.Stat(filepath.Join(home, ".claude", "settings.json")); err != nil {
		t.Fatalf("uninstall no debe tocar settings.json: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, ".config", "opencode", "agents")); !os.IsNotExist(err) {
		t.Fatal("uninstall debió retirar agents")
	}
	// Los MCP de Codex/Antigravity son KindSettings: uninstall no los toca.
	for _, rel := range []string{filepath.Join(".codex", "config.toml"), filepath.Join(".gemini", "config", "mcp_config.json")} {
		if _, err := os.Stat(filepath.Join(home, rel)); err != nil {
			t.Fatalf("uninstall no debe retirar %s: %v", rel, err)
		}
	}
	if _, err := os.Stat(filepath.Join(home, ".codex", "agents")); !os.IsNotExist(err) {
		t.Fatal("uninstall debió retirar los agentes de Codex")
	}
}

// TestVerifyHelpMatchesFlags garantiza que la ayuda no promete que
// verify carece de --installed: ambos subcomandos comparten flags.
func TestVerifyHelpMatchesFlags(t *testing.T) {
	if !strings.Contains(usage, "Alias de doctor") {
		t.Fatal("la ayuda de verify debe describir el alias con los mismos flags")
	}
}
