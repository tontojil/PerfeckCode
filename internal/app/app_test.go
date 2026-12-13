package app

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/tontojil/perfeckcode/internal/installer"
	"github.com/tontojil/perfeckcode/internal/upgrade"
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
		{"upgrade posicional", []string{"upgrade", "x"}, 1},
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

// TestDoctorInstalledSinVersionUsaEstado (regresión del falso FALLO):
// tras un install v2, `doctor --installed` SIN --version debe terminar 0:
// el perfil sale del estado de instalación, no del defecto v1 del flag.
// Antes fallaba con FALLO: opencode-v1-* (verificaba el catálogo completo).
func TestDoctorInstalledSinVersionUsaEstado(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "") // hermético: sin env real
	home := t.TempDir()
	oc := filepath.Join(home, ".config", "opencode")
	run := func(args ...string) (int, string, string) {
		var out, errb bytes.Buffer
		code := Run(args, &out, &errb)
		return code, out.String(), errb.String()
	}
	if code, o, e := run("install", "--version", "v2", "--home", home, "--opencode-dir", oc); code != 0 {
		t.Fatalf("install v2: exit %d\nstdout=%s\nstderr=%s", code, o, e)
	}
	code, o, e := run("doctor", "--home", home, "--opencode-dir", oc, "--installed")
	if code != 0 {
		t.Fatalf("doctor sin --version debió estar verde tras install v2: exit %d\nstdout=%s\nstderr=%s", code, o, e)
	}
	if strings.Contains(o+e, "FALLO") {
		t.Fatalf("doctor no debió reportar fallos:\nstdout=%s\nstderr=%s", o, e)
	}
	if !strings.Contains(o, "verde") {
		t.Fatalf("doctor debió reportar verde:\nstdout=%s", o)
	}
}

// TestInstallHomeRelativoComandosAbsolutosYDoctorVerde (e2e de los dos
// defectos de estandarizacion-refs): con --home RELATIVO, todo comando de
// hook en el settings generado es absoluto y `doctor --installed --home
// <relativo>` termina 0 (el estado registra destinos absolutos).
func TestInstallHomeRelativoComandosAbsolutosYDoctorVerde(t *testing.T) {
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
	run := func(args ...string) (int, string, string) {
		var out, errb bytes.Buffer
		code := Run(args, &out, &errb)
		return code, out.String(), errb.String()
	}
	if code, o, e := run("install", "--version", "v2", "--home", "smoke-home"); code != 0 {
		t.Fatalf("install con home relativo: exit %d\nstdout=%s\nstderr=%s", code, o, e)
	}
	raw, err := os.ReadFile(filepath.Join(base, "smoke-home", ".claude", "settings.json"))
	if err != nil {
		t.Fatalf("falta settings.json: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("settings.json no es JSON válido: %v", err)
	}
	hooks, ok := doc["hooks"].(map[string]any)
	if !ok {
		t.Fatalf("settings.json no declara hooks:\n%s", raw)
	}
	absClaude := filepath.ToSlash(filepath.Join(base, "smoke-home", ".claude"))
	vistos := 0
	for _, rawLista := range hooks {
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
				cmd, _ := hm["command"].(string)
				vistos++
				if !strings.Contains(cmd, absClaude) {
					t.Fatalf("comando de hook sin el claude home absoluto %s: %q", absClaude, cmd)
				}
				for _, tok := range strings.Fields(cmd) {
					if strings.Contains(tok, "/") && !filepath.IsAbs(filepath.FromSlash(tok)) {
						t.Fatalf("token de ruta relativa %q en el comando %q", tok, cmd)
					}
				}
			}
		}
	}
	if vistos < 6 {
		t.Fatalf("se esperaban al menos los 6 hooks cableados, hay %d:\n%s", vistos, raw)
	}
	if code, o, e := run("doctor", "--installed", "--home", "smoke-home"); code != 0 {
		t.Fatalf("doctor con home relativo debió terminar 0: exit %d\nstdout=%s\nstderr=%s", code, o, e)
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

// ===== T9: comando backups =====

// formasRespaldo valida la marca de respaldo AAAAMMDD-HHMMSS[-N]: espejo
// del criterio interno.
var formasRespaldo = regexp.MustCompile(`^\d{8}-\d{6}(-\d+)?$`)

// mkBackup crea un miembro de familia (dir) junto a dest; con fijado,
// le escribe un manifest.json con "pinned": true.
func mkBackup(t *testing.T, dest, familia, stamp string, fijado bool) string {
	t.Helper()
	p := dest + "." + familia + "-" + stamp
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
	if fijado {
		source := "install"
		if familia == "uninstall" {
			source = "uninstall"
		}
		if err := os.WriteFile(filepath.Join(p, "manifest.json"),
			[]byte(`{"source":"`+source+`","pinned":true}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

// lineasRespaldo extrae ruta→etiqueta de la salida de `backups`: toda
// línea no vacía debe ser "Respaldo: <ruta>[ (fijado)]" o
// "Reversible: <ruta>[ (fijado)]".
func lineasRespaldo(t *testing.T, salida string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, line := range strings.Split(salida, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		etiqueta, ruta, ok := strings.Cut(line, ": ")
		if !ok || (etiqueta != "Respaldo" && etiqueta != "Reversible") {
			t.Fatalf("línea inesperada en el listado: %q", line)
		}
		ruta = strings.TrimSuffix(ruta, " (fijado)")
		out[ruta] = etiqueta
	}
	return out
}

// contarFamilia cuenta miembros con forma exacta de una familia junto a
// dest.
func contarFamilia(dest, familia string) int {
	entries, err := os.ReadDir(filepath.Dir(dest))
	if err != nil {
		return -1
	}
	prefix := filepath.Base(dest) + "." + familia + "-"
	n := 0
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), prefix) {
			continue
		}
		if formasRespaldo.MatchString(e.Name()[len(prefix):]) {
			n++
		}
	}
	return n
}

// TestBackupsListaExactamenteLoQueConsidera: el listado imprime justo los
// miembros con forma exacta de ambas familias y jamás una ruta parecida
// pero no exacta; un respaldo fijado se anota con "(fijado)".
func TestBackupsListaExactamenteLoQueConsidera(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	oc := filepath.Join(home, ".config", "opencode")
	skills := filepath.Join(home, ".claude", "skills")
	agents := filepath.Join(oc, "agents")
	mkBackup(t, agents, "backup", "20260101-030405", false)
	mkBackup(t, agents, "backup", "20260102-030405", true)
	mkBackup(t, agents, "uninstall", "20260102-030405", false)
	mkBackup(t, skills, "backup", "20260101-030405", false)
	// Parecidos pero no exactos: jamás en el listado.
	parecidos := []string{
		agents + ".backup-20260102-030405x",
		agents + ".uninstall-20260102",
		skills + ".backup-20260101",
		skills + ".backupx-20260102-030405",
	}
	for _, p := range parecidos {
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	var out, errb bytes.Buffer
	if code := Run([]string{"backups", "--home", home, "--opencode-dir", oc}, &out, &errb); code != 0 {
		t.Fatalf("backups: exit %d\nstdout=%s\nstderr=%s", code, out.String(), errb.String())
	}
	if errb.String() != "" {
		t.Fatalf("backups no debía avisar nada: %q", errb.String())
	}
	lineas := lineasRespaldo(t, out.String())
	want := map[string]string{
		agents + ".backup-20260101-030405":    "Respaldo",
		agents + ".backup-20260102-030405":    "Respaldo",
		agents + ".uninstall-20260102-030405": "Reversible",
		skills + ".backup-20260101-030405":    "Respaldo",
	}
	if len(lineas) != len(want) {
		t.Fatalf("el listado debía imprimir %d rutas exactas, imprimió %d:\n%s", len(want), len(lineas), out.String())
	}
	for ruta, etiqueta := range want {
		if got, ok := lineas[ruta]; !ok || got != etiqueta {
			t.Fatalf("ruta %s: etiqueta %q (¿presente? %v), se esperaba %q", ruta, got, ok, etiqueta)
		}
	}
	// El fijado va anotado; los parecidos jamás aparecen.
	if !strings.Contains(out.String(), "agents.backup-20260102-030405 (fijado)") {
		t.Fatalf("el respaldo fijado debía anotarse:\n%s", out.String())
	}
	for _, p := range parecidos {
		// Ruta completa + fin de línea: una ruta legítima que EXTRENDE al
		// parecido (agents.uninstall-20260102-030405) no debe confundir
		// el chequeo; el parecido listado imprimiría su línea propia.
		if strings.Contains(out.String(), p+"\n") {
			t.Fatalf("una ruta no exacta no debía listarse: %s\n%s", p, out.String())
		}
	}
}

// TestBackupsPrune: --prune poda con la retención por defecto (5 por
// destino y familia, siempre los más viejos), --prune=N deja N,
// --prune=0 elimina todos los no fijados, las rutas eliminadas se
// informan y lo no exacto jamás se toca.
func TestBackupsPrune(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	t.Run("sin valor usa la retención por defecto", func(t *testing.T) {
		home := t.TempDir()
		oc := filepath.Join(home, ".config", "opencode")
		agents := filepath.Join(oc, "agents")
		stamps := []string{"20260101-030405", "20260102-030405", "20260103-030405", "20260104-030405", "20260105-030405", "20260106-030405", "20260107-030405"}
		for _, s := range stamps {
			mkBackup(t, agents, "backup", s, false)
		}
		xtra := agents + ".backup-20260108" // forma no exacta
		if err := os.MkdirAll(xtra, 0o755); err != nil {
			t.Fatal(err)
		}
		var out, errb bytes.Buffer
		if code := Run([]string{"backups", "--prune", "--home", home, "--opencode-dir", oc}, &out, &errb); code != 0 {
			t.Fatalf("backups --prune: exit %d\n%s\n%s", code, out.String(), errb.String())
		}
		if got := strings.Count(out.String(), "Podado: "); got != 2 {
			t.Fatalf("debían podarse 2, se informaron %d:\n%s", got, out.String())
		}
		for _, s := range stamps[:2] {
			if !strings.Contains(out.String(), "Podado: "+agents+".backup-"+s) {
				t.Fatalf("falta el aviso de poda del más viejo %s:\n%s", s, out.String())
			}
			if _, err := os.Stat(agents + ".backup-" + s); err == nil {
				t.Fatalf("el respaldo %s debió eliminarse", s)
			}
		}
		for _, s := range stamps[2:] {
			if _, err := os.Stat(agents + ".backup-" + s); err != nil {
				t.Fatalf("falta el respaldo más nuevo %s: %v", s, err)
			}
		}
		if _, err := os.Stat(xtra); err != nil {
			t.Fatal("la poda no debía tocar una ruta no exacta")
		}
	})
	t.Run("--prune=N deja N", func(t *testing.T) {
		home := t.TempDir()
		oc := filepath.Join(home, ".config", "opencode")
		agents := filepath.Join(oc, "agents")
		for _, s := range []string{"20260101-030405", "20260102-030405", "20260103-030405", "20260104-030405"} {
			mkBackup(t, agents, "backup", s, false)
		}
		var out, errb bytes.Buffer
		if code := Run([]string{"backups", "--prune=1", "--home", home, "--opencode-dir", oc}, &out, &errb); code != 0 {
			t.Fatalf("backups --prune=1: exit %d\n%s\n%s", code, out.String(), errb.String())
		}
		if got := strings.Count(out.String(), "Podado: "); got != 3 {
			t.Fatalf("debían podarse 3, se informaron %d:\n%s", got, out.String())
		}
		if _, err := os.Stat(agents + ".backup-20260104-030405"); err != nil {
			t.Fatalf("debía quedar el más nuevo: %v", err)
		}
		if n := contarFamilia(agents, "backup"); n != 1 {
			t.Fatalf("quedaron %d, se esperaba 1", n)
		}
	})
	t.Run("--prune=0 respeta lo fijado", func(t *testing.T) {
		home := t.TempDir()
		oc := filepath.Join(home, ".config", "opencode")
		agents := filepath.Join(oc, "agents")
		for _, s := range []string{"20260101-030405", "20260102-030405", "20260103-030405"} {
			mkBackup(t, agents, "backup", s, false)
		}
		mkBackup(t, agents, "backup", "20260104-030405", true)
		var out, errb bytes.Buffer
		if code := Run([]string{"backups", "--prune=0", "--home", home, "--opencode-dir", oc}, &out, &errb); code != 0 {
			t.Fatalf("backups --prune=0: exit %d\n%s\n%s", code, out.String(), errb.String())
		}
		if _, err := os.Stat(agents + ".backup-20260104-030405"); err != nil {
			t.Fatalf("el fijado jamás se elimina: %v", err)
		}
		if n := contarFamilia(agents, "backup"); n != 1 {
			t.Fatalf("quedaron %d, se esperaba solo el fijado", n)
		}
	})
}

// ===== T8/T10: estado, lock y propiedad en el CLI =====

// TestUsageDocumentsEstadoYPropiedad: la ayuda documenta el estado, el
// lock, la reanudación y la propiedad del uninstall.
func TestUsageDocumentsEstadoYPropiedad(t *testing.T) {
	for _, aguja := range []string{".perfeckcode/state.json", ".perfeckcode/install.lock", "huella"} {
		if !strings.Contains(usage, aguja) {
			t.Fatalf("la ayuda debe documentar %q", aguja)
		}
	}
}

// TestUninstallEstadoCorruptoAvisa (CLI): con un estado corrupto, el
// uninstall termina 0 e imprime un AVISO en stdout que nombra el estado
// y el comportamiento de catálogo; la retirada corre igual.
func TestUninstallEstadoCorruptoAvisa(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	home := t.TempDir()
	oc := filepath.Join(home, ".config", "opencode")
	run := func(args ...string) (int, string, string) {
		var out, errb bytes.Buffer
		code := Run(args, &out, &errb)
		return code, out.String(), errb.String()
	}
	if code, out, errb := run("install", "--version", "v1", "--home", home, "--opencode-dir", oc); code != 0 {
		t.Fatalf("install: exit %d\nstdout=%s\nstderr=%s", code, out, errb)
	}
	if err := os.WriteFile(installer.StatePath(home), []byte("{corrupto"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errb := run("uninstall", "--home", home, "--opencode-dir", oc)
	if code != 0 {
		t.Fatalf("uninstall con estado corrupto debía terminar 0: exit %d\nstdout=%s\nstderr=%s", code, out, errb)
	}
	if !strings.Contains(out, "AVISO") || !strings.Contains(out, "catálogo") {
		t.Fatalf("se esperaba un AVISO de degradación al catálogo:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(oc, "agents")); !os.IsNotExist(err) {
		t.Fatal("el comportamiento de catálogo debía retirar agents")
	}
}

// TestUsageDocumentsBackups: la ayuda documenta el comando y su poda.
func TestUsageDocumentsBackups(t *testing.T) {
	if !strings.Contains(usage, "perfeckcode backups") {
		t.Fatal("la ayuda debe documentar el comando backups")
	}
	if !strings.Contains(usage, "--prune") {
		t.Fatal("la ayuda debe documentar la poda de backups")
	}
}

// servidorUpgrade es una release fake estilo GitHub API (solo lo que
// upgrade consulta) para los tests herméticos del comando upgrade.
type servidorUpgrade struct {
	srv *httptest.Server
	URL string
}

func nuevaServidorUpgrade(t *testing.T, tag, nombreArtefacto string, cuerpo, suma []byte) *servidorUpgrade {
	t.Helper()
	descargas := map[string][]byte{nombreArtefacto: cuerpo, "checksums.txt": suma}
	s := &servidorUpgrade{}
	s.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/releases/latest"), strings.Contains(r.URL.Path, "/releases/tags/"):
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"tag_name":%q,"assets":[{"name":%q,"browser_download_url":"http://%s/download/%s"},{"name":"checksums.txt","browser_download_url":"http://%s/download/checksums.txt"}]}`,
				tag, nombreArtefacto, r.Host, nombreArtefacto, r.Host)
		case strings.HasPrefix(r.URL.Path, "/download/"):
			nombre := strings.TrimPrefix(r.URL.Path, "/download/")
			if cuerpo, ok := descargas[nombre]; ok {
				w.Write(cuerpo)
				return
			}
			http.NotFound(w, r)
		default:
			http.NotFound(w, r)
		}
	}))
	s.URL = s.srv.URL
	t.Cleanup(s.srv.Close)
	return s
}

// artefactoValido arma un artefacto real (zip en Windows, tar.gz en el
// resto) con el binario dentro, para que la verificación y la extracción
// lleguen hasta el reemplazo.
func artefactoValido(t *testing.T, goos string) []byte {
	t.Helper()
	miembro := "perfeckcode"
	if goos == "windows" {
		miembro = "perfeckcode.exe"
	}
	var buf bytes.Buffer
	if goos == "windows" {
		zw := zip.NewWriter(&buf)
		f, err := zw.Create(miembro)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte("BINARIO-NUEVO")); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
	} else {
		gz := gzip.NewWriter(&buf)
		tw := tar.NewWriter(gz)
		if err := tw.WriteHeader(&tar.Header{Name: miembro, Mode: 0o755, Size: int64(len("BINARIO-NUEVO"))}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte("BINARIO-NUEVO")); err != nil {
			t.Fatal(err)
		}
		if err := tw.Close(); err != nil {
			t.Fatal(err)
		}
		if err := gz.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return buf.Bytes()
}

// TestUpgradeCheckInformaSinEscribir: `upgrade --check` contra una release
// fake termina 0, informa ambas versiones y no escribe NADA junto al
// ejecutable inyectado.
func TestUpgradeCheckInformaSinEscribir(t *testing.T) {
	nombre := upgrade.AssetName(runtime.GOOS, runtime.GOARCH)
	cuerpo := artefactoValido(t, runtime.GOOS)
	hash := sha256.Sum256(cuerpo)
	suma := []byte(hex.EncodeToString(hash[:]) + "  " + nombre + "\n")
	srv := nuevaServidorUpgrade(t, "v1.0.0", nombre, cuerpo, suma)
	dir := t.TempDir()
	restore := upgradeOpts
	upgradeOpts = func() upgrade.Options {
		return upgrade.Options{BaseURL: srv.URL, ExePath: filepath.Join(dir, "perfeckcode")}
	}
	t.Cleanup(func() { upgradeOpts = restore })
	var out, errb bytes.Buffer
	if code := Run([]string{"upgrade", "--check"}, &out, &errb); code != 0 {
		t.Fatalf("upgrade --check: exit %d\nstdout=%s\nstderr=%s", code, out.String(), errb.String())
	}
	for _, fragmento := range []string{"Versión actual:", "Última publicación: v1.0.0"} {
		if !strings.Contains(out.String(), fragmento) {
			t.Errorf("stdout sin %q:\n%s", fragmento, out.String())
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("--check escribió junto al ejecutable: %v", entries)
	}
}

// TestUpgradeNoModificableReportaGestor: un destino no modificable da
// exit 1 con la remediation del gestor de paquetes y ninguna mutación.
func TestUpgradeNoModificableReportaGestor(t *testing.T) {
	nombre := upgrade.AssetName(runtime.GOOS, runtime.GOARCH)
	cuerpo := artefactoValido(t, runtime.GOOS)
	hash := sha256.Sum256(cuerpo)
	suma := []byte(hex.EncodeToString(hash[:]) + "  " + nombre + "\n")
	srv := nuevaServidorUpgrade(t, "v1.0.0", nombre, cuerpo, suma)
	dir := t.TempDir()
	archivo := filepath.Join(dir, "archivo")
	if err := os.WriteFile(archivo, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	restore := upgradeOpts
	upgradeOpts = func() upgrade.Options {
		return upgrade.Options{BaseURL: srv.URL, ExePath: filepath.Join(archivo, "perfeckcode"), Current: "v0.1.0"}
	}
	t.Cleanup(func() { upgradeOpts = restore })
	var out, errb bytes.Buffer
	code := Run([]string{"upgrade"}, &out, &errb)
	if code != 1 {
		t.Fatalf("upgrade a destino no modificable: exit %d, se esperaba 1\nstdout=%s\nstderr=%s", code, out.String(), errb.String())
	}
	for _, fragmento := range []string{"brew upgrade perfeckcode", "install.sh", "No se escribió nada"} {
		if !strings.Contains(errb.String(), fragmento) {
			t.Errorf("stderr sin la remediation %q:\n%s", fragmento, errb.String())
		}
	}
	if strings.Contains(out.String(), "Actualizado") {
		t.Errorf("falso éxito en stdout:\n%s", out.String())
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 || entries[0].Name() != "archivo" {
		t.Fatalf("el destino no modificable mutó archivos: %v", entries)
	}
}

// TestUsageDocumentsUpgrade: la ayuda documenta upgrade y la advertencia
// de que los artefactos no están firmados criptográficamente.
func TestUsageDocumentsUpgrade(t *testing.T) {
	for _, fragmento := range []string{
		"perfeckcode upgrade [--check] [--version vX.Y.Z] [--force]",
		"checksums.txt",
		"NO están firmados criptográficamente",
		".previous-<versión>",
	} {
		if !strings.Contains(usage, fragmento) {
			t.Errorf("la ayuda no menciona %q", fragmento)
		}
	}
}

// ===== --merge-hooks: fusión de hooks en un settings.json existente =====

// fixtureAppSettingsExtranjero escribe un settings.json preexistente con
// una entrada extranjera válida y una colgante (otra herramienta), y
// devuelve la ruta del settings y el comando extranjero.
func fixtureAppSettingsExtranjero(t *testing.T, home string) (settings, extranjero, colgante string) {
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

// TestUsageDocumentsMergeHooks: la ayuda documenta --merge-hooks.
func TestUsageDocumentsMergeHooks(t *testing.T) {
	if !strings.Contains(usage, "--merge-hooks") {
		t.Fatal("la ayuda debe documentar --merge-hooks")
	}
}

// TestInstallMergeHooksPuntaAPunta (T28, e2e del CLI): sin el flag el
// settings preexistente queda byte a byte idéntico y el install avisa
// que existe --merge-hooks; con el flag se añaden los 6 hooks sin tocar
// las entradas extranjeras y lo informa; una segunda corrida dice que no
// hubo nada por añadir.
func TestInstallMergeHooksPuntaAPunta(t *testing.T) {
	t.Setenv("ANTIGRAVITY_CONFIG_DIR", "")
	antes := pythonProbe
	pythonProbe = func() (string, error) { return "python3", nil }
	t.Cleanup(func() { pythonProbe = antes })
	home := t.TempDir()
	oc := filepath.Join(home, ".config", "opencode")
	settings, extranjero, _ := fixtureAppSettingsExtranjero(t, home)
	run := func(args ...string) (int, string, string) {
		var out, errb bytes.Buffer
		code := Run(args, &out, &errb)
		return code, out.String(), errb.String()
	}
	leer := func() string {
		raw, err := os.ReadFile(settings)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	// 1) Sin flag: intacto byte a byte + aviso que nombra --merge-hooks.
	contenidoAntes := leer()
	if code, o, e := run("install", "--version", "v1", "--home", home, "--opencode-dir", oc); code != 0 {
		t.Fatalf("install sin flag: exit %d\nstdout=%s\nstderr=%s", code, o, e)
	} else if !strings.Contains(o, "--merge-hooks") {
		t.Fatalf("el install debía avisar que --merge-hooks cablea los hooks:\n%s", o)
	}
	if got := leer(); got != contenidoAntes {
		t.Fatalf("sin --merge-hooks el settings cambió:\nantes:\n%s\ndespués:\n%s", contenidoAntes, got)
	}
	// 2) Con flag: 6 añadidos, las 2 entradas intactas, extranjero vivo.
	if code, o, e := run("install", "--version", "v1", "--home", home, "--opencode-dir", oc, "--merge-hooks"); code != 0 {
		t.Fatalf("install --merge-hooks: exit %d\nstdout=%s\nstderr=%s", code, o, e)
	} else {
		if n := strings.Count(o, "Añadido:"); n != 6 {
			t.Fatalf("el informe debía nombrar 6 hooks añadidos, nombró %d:\n%s", n, o)
		}
		if !strings.Contains(o, "Intactas: 2") {
			t.Fatalf("el informe debía decir qué quedó intacto:\n%s", o)
		}
	}
	despues := leer()
	if !strings.Contains(despues, extranjero) {
		t.Fatalf("la entrada extranjera debía sobrevivir:\n%s", despues)
	}
	if !strings.Contains(despues, "validate-safe-ops.sh") {
		t.Fatalf("los hooks de PerfeckCode debían añadirse:\n%s", despues)
	}
	// Respaldo del settings (solo la familia exacta, no el sidecar del
	// manifiesto).
	entradas, err := filepath.Glob(settings + ".backup-*")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range entradas {
		sufijo := strings.TrimPrefix(e, settings+".backup-")
		if formasRespaldo.MatchString(sufijo) {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("se esperaba 1 respaldo del settings: %v", entradas)
	}
	// 3) Segunda corrida: idempotente, lo dice y no reescribe.
	trasUno := despues
	if code, o, e := run("install", "--version", "v1", "--home", home, "--opencode-dir", oc, "--merge-hooks"); code != 0 {
		t.Fatalf("segundo install --merge-hooks: exit %d\nstdout=%s\nstderr=%s", code, o, e)
	} else if !strings.Contains(o, "nada por añadir") || strings.Contains(o, "Añadido:") {
		t.Fatalf("la segunda corrida debía decir que no añadió nada:\n%s", o)
	}
	if got := leer(); got != trasUno {
		t.Fatal("la segunda corrida no debía reescribir el settings")
	}
}
