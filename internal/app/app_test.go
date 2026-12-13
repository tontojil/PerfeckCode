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
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // hermético: sin env real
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

// TestInstallSinPythonAvisaYExitCero (T28): sin intérprete Python el
// CLI termina exit 0, imprime un aviso que nombra los hooks omitidos y
// cómo habilitarlos después, y el settings generado cablea solo los
// hooks de shell; doctor --installed sobre ese install es verde con
// aviso (mismo probe inyectado), nunca un fallo.
func TestInstallSinPythonAvisaYExitCero(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // hermético: sin env real
	antes := pythonProbe
	pythonProbe = func() (string, error) { return "", os.ErrNotExist }
	t.Cleanup(func() { pythonProbe = antes })
	home := t.TempDir()
	oc := filepath.Join(home, ".config", "opencode")
	var out, errb bytes.Buffer
	if code := Run([]string{"install", "--version", "v1", "--home", home, "--opencode-dir", oc}, &out, &errb); code != 0 {
		t.Fatalf("install sin Python debió terminar 0: exit %d\nstdout=%s\nstderr=%s", code, out.String(), errb.String())
	}
	salida := out.String() + errb.String()
	if !strings.Contains(salida, "AVISO") || !strings.Contains(salida, "handoff-session-start.py") {
		t.Fatalf("install debió avisar el hook omitido:\n%s", salida)
	}
	if !strings.Contains(salida, "borre") {
		t.Fatalf("el aviso debe explicar cómo habilitar los hooks después:\n%s", salida)
	}
	raw, err := os.ReadFile(filepath.Join(home, ".claude", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "handoff-session-start.py") {
		t.Fatalf("sin Python el settings no debió cablear el hook Python:\n%s", raw)
	}
	if !strings.Contains(string(raw), "validate-safe-ops.sh") {
		t.Fatalf("el settings degradado debe conservar los hooks de shell:\n%s", raw)
	}
	// Doctor sobre el install degradado: verde con aviso, nunca fallo.
	out.Reset()
	errb.Reset()
	if code := Run([]string{"doctor", "--version", "v1", "--home", home, "--opencode-dir", oc, "--installed"}, &out, &errb); code != 0 {
		t.Fatalf("doctor sobre install degradado debió terminar 0: exit %d\nstdout=%s\nstderr=%s", code, out.String(), errb.String())
	}
	if !strings.Contains(out.String(), "AVISO") || !strings.Contains(out.String(), "handoff-session-start.py") {
		t.Fatalf("doctor debió avisar el hook omitido:\n%s", out.String())
	}
}

// TestUsageDocumentsDegradacionSinPython (T28): la ayuda documenta la
// degradación y la remediación.
func TestUsageDocumentsDegradacionSinPython(t *testing.T) {
	if !strings.Contains(usage, "create-only") {
		t.Fatal("la ayuda debe documentar que settings.json es create-only y la remediación sin Python")
	}
}

// TestInstallAntigravityDirFlag (tabla): --antigravity-dir gana a la
// env; con --home explícito y sin flag, la env no se honra (instala en
// <home>/.gemini/config), igual que XDG y CODEX_HOME con --home.
func TestInstallAntigravityDirFlag(t *testing.T) {
	cases := []struct {
		name    string
		useFlag bool
	}{
		{"flag gana a la env", true},
		{"home explicito gana a la env", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			envDir := filepath.Join(home, "ag-por-env")
			flagDir := filepath.Join(home, "ag-por-flag")
			t.Setenv("ANTIGRAVITY_CONFIG_DIR", envDir)
			oc := filepath.Join(home, ".config", "opencode")
			args := []string{"install", "--version", "v1", "--home", home, "--opencode-dir", oc}
			want := filepath.Join(home, ".gemini", "config")
			other := envDir
			if tc.useFlag {
				args = append(args, "--antigravity-dir", flagDir)
				want = flagDir
				other = envDir
			}
			var out, errb bytes.Buffer
			if code := Run(args, &out, &errb); code != 0 {
				t.Fatalf("exit %d\nstdout=%s\nstderr=%s", code, out.String(), errb.String())
			}
			if _, err := os.Stat(filepath.Join(want, "rules", "perfeckcode-core.md")); err != nil {
				t.Fatalf("falta rules en %s: %v", want, err)
			}
			if _, err := os.Stat(filepath.Join(want, "mcp_config.json")); err != nil {
				t.Fatalf("falta mcp_config.json en %s: %v", want, err)
			}
			if _, err := os.Stat(filepath.Join(other, "rules")); !os.IsNotExist(err) {
				t.Fatalf("no debió instalar en %s", other)
			}
		})
	}
}

// TestUsageDocumentsAntigravityFlag: la ayuda documenta el nuevo flag.
func TestUsageDocumentsAntigravityFlag(t *testing.T) {
	if !strings.Contains(usage, "--antigravity-dir") {
		t.Fatal("la ayuda debe documentar --antigravity-dir")
	}
}

// TestUsageDocumentsDoctorAntigravityDir (T27): la línea de doctor/verify
// documenta --antigravity-dir, igual que install y uninstall.
func TestUsageDocumentsDoctorAntigravityDir(t *testing.T) {
	if !strings.Contains(usage, "--antigravity-dir DIR] [--installed]") {
		t.Fatal("la línea de doctor debe documentar --antigravity-dir antes de --installed")
	}
}

// TestDoctorAntigravityDirFlag (T27): doctor acepta --antigravity-dir y
// verifica el árbol instalado con ese flag (verde), y con --home explícito
// verifica <home>/.gemini/config aunque la env apunte a otro árbol (cierra
// la limitación de T7).
func TestDoctorAntigravityDirFlag(t *testing.T) {
	run := func(args ...string) (int, string) {
		var out, errb bytes.Buffer
		code := Run(args, &out, &errb)
		return code, out.String() + errb.String()
	}
	t.Run("flag compartido con install", func(t *testing.T) {
		home := t.TempDir()
		ag := filepath.Join(home, "ag-por-flag")
		oc := filepath.Join(home, ".config", "opencode")
		t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
		if code, out := run("install", "--version", "v1", "--home", home, "--opencode-dir", oc, "--antigravity-dir", ag); code != 0 {
			t.Fatalf("install: exit %d\n%s", code, out)
		}
		if code, out := run("doctor", "--version", "v1", "--home", home, "--opencode-dir", oc, "--antigravity-dir", ag, "--installed"); code != 0 {
			t.Fatalf("doctor con --antigravity-dir: exit %d\n%s", code, out)
		}
	})
	t.Run("home explicito gana a la env (T7)", func(t *testing.T) {
		home := t.TempDir()
		otro := filepath.Join(home, "ag-por-env")
		oc := filepath.Join(home, ".config", "opencode")
		t.Setenv("ANTIGRAVITY_CONFIG_DIR", otro)
		if code, out := run("install", "--version", "v1", "--home", home, "--opencode-dir", oc); code != 0 {
			t.Fatalf("install: exit %d\n%s", code, out)
		}
		// doctor sin --antigravity-dir: con --home explícito debe verificar
		// <home>/.gemini/config (donde instaló), no el árbol de la env.
		if code, out := run("doctor", "--version", "v1", "--home", home, "--opencode-dir", oc, "--installed"); code != 0 {
			t.Fatalf("doctor debió verificar el árbol de install: exit %d\n%s", code, out)
		}
	})
}

// TestUninstallAntigravityDirFlag (tabla): --antigravity-dir en
// uninstall retira del mismo destino que install usó con el mismo flag;
// y --home explícito gana a la env en ambos comandos.
func TestUninstallAntigravityDirFlag(t *testing.T) {
	oc := func(home string) string { return filepath.Join(home, ".config", "opencode") }
	cases := []struct {
		name string
		args func(home string) []string
		ag   func(home string) string // destino esperado de Antigravity
		otro func(home string) string // destino que no debe tocarse
	}{
		{"flag", func(home string) []string {
			return []string{"--antigravity-dir", filepath.Join(home, "ag-por-flag")}
		}, func(home string) string { return filepath.Join(home, "ag-por-flag") },
			func(home string) string { return filepath.Join(home, "ag-por-env") }},
		{"home gana a la env", func(home string) []string {
			return nil
		}, func(home string) string { return filepath.Join(home, ".gemini", "config") },
			func(home string) string { return filepath.Join(home, "ag-por-env") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
			home := t.TempDir()
			t.Setenv("ANTIGRAVITY_CONFIG_DIR", filepath.Join(home, "ag-por-env"))
			ag, otro := tc.ag(home), tc.otro(home)
			// Install respeta la misma precedencia: nada debe caer en otro.
			installArgs := append([]string{"install", "--version", "v1", "--home", home, "--opencode-dir", oc(home)}, tc.args(home)...)
			var out, errb bytes.Buffer
			if code := Run(installArgs, &out, &errb); code != 0 {
				t.Fatalf("install: exit %d\nstdout=%s\nstderr=%s", code, out.String(), errb.String())
			}
			if _, err := os.Stat(filepath.Join(ag, "rules", "perfeckcode-core.md")); err != nil {
				t.Fatalf("falta rules en %s: %v", ag, err)
			}
			if _, err := os.Stat(filepath.Join(otro, "rules")); !os.IsNotExist(err) {
				t.Fatalf("no debió instalar en %s", otro)
			}
			// Uninstall con los mismos flags: retira del mismo destino.
			unArgs := append([]string{"uninstall", "--home", home, "--opencode-dir", oc(home)}, tc.args(home)...)
			out.Reset()
			errb.Reset()
			if code := Run(unArgs, &out, &errb); code != 0 {
				t.Fatalf("uninstall: exit %d\nstdout=%s\nstderr=%s", code, out.String(), errb.String())
			}
			if _, err := os.Stat(filepath.Join(ag, "rules")); !os.IsNotExist(err) {
				t.Fatalf("uninstall debió retirar rules de %s", ag)
			}
			if _, err := os.Stat(filepath.Join(otro, "rules")); !os.IsNotExist(err) {
				t.Fatalf("uninstall no debió tocar %s", otro)
			}
			// mcp_config.json (KindSettings) queda intacto en ambos casos.
			if _, err := os.Stat(filepath.Join(ag, "mcp_config.json")); err != nil {
				t.Fatalf("uninstall no debe retirar mcp_config.json de %s: %v", ag, err)
			}
		})
	}
}
