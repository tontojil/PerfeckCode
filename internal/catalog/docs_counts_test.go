package catalog

import (
	"encoding/json"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/tontojil/perfeckcode/internal/assets"
)

// TestGuardedDocumentCounts aplica la spec S3 (odd/tasks/gobernanza-raiz.md):
// ningún documento repite un conteo que pueda desviarse del contrato sin que
// un test lo detecte. La política es: los documentos no restaten conteos; si
// uno queda deliberadamente en prosa (porque aporta y no puede enlazarse),
// debe tener una entrada aquí. Cada entrada es (archivo, patrón, claves):
// el patrón captura los números y cada captura se compara con la clave
// correspondiente de contracts/manifest.json (o con una clave derivada:
// "skills_total" = base + contrib; "mcp_servers" = servidores declarados en
// opencode.jsonc del embed, que no es un conteo del manifiesto).
//
// Si un guardia deja de matchear, el documento cambió: se actualiza el
// guardia o se quita el conteo de la prosa. Un guardia sin match falla.

type docGuard struct {
	file    string   // ruta relativa a la raíz del repo
	pattern string   // regexp con un grupo de captura por clave
	keys    []string // clave del contrato por grupo, en orden
}

var guardedCounts = []docGuard{
	// README.md: tabla de features y bloque de conteos verificados.
	{file: "README.md", pattern: `(\d+) agentes por perfil`, keys: []string{"agents_claude"}},
	{file: "README.md", pattern: `(\d+) agentes en Claude Code`, keys: []string{"agents_claude"}},
	{file: "README.md", pattern: `(\d+) agentes custom TOML`, keys: []string{"agents_codex"}},
	{file: "README.md", pattern: `(\d+) agentes MD`, keys: []string{"agents_antigravity"}},
	{file: "README.md", pattern: `(\d+) rules always-on`, keys: []string{"rules_antigravity"}},
	{file: "README.md", pattern: `(\d+) comandos (?:opencode )?por perfil`, keys: []string{"commands_v1"}},
	{file: "README.md", pattern: `(\d+) comandos en`, keys: []string{"commands_claude"}},
	{file: "README.md", pattern: `(\d+) skills base`, keys: []string{"skills_base"}},
	{file: "README.md", pattern: `\(\+ (\d+) contrib\)`, keys: []string{"skills_contrib"}},
	{file: "README.md", pattern: `(\d+) reglas en`, keys: []string{"rules_common"}},
	{file: "README.md", pattern: `(\d+) rules de Antigravity`, keys: []string{"rules_antigravity"}},
	{file: "README.md", pattern: `(\d+) hooks`, keys: []string{"hooks"}},
	{file: "README.md", pattern: `(\d+) plantillas`, keys: []string{"templates"}},
	// README.md: MCP no es un conteo del manifiesto; la fuente de verdad es
	// el opencode.jsonc del embed, que se parsea en countMCPServers.
	{file: "README.md", pattern: `(\d+) definidos en`, keys: []string{"mcp_servers"}},
	// Otros documentos que conservan conteos verificados.
	{file: "docs/architecture.md", pattern: `(\d+) agentes custom \*\*TOML\*\*`, keys: []string{"agents_codex"}},
	{file: "docs/architecture.md", pattern: `(\d+) rules always-on`, keys: []string{"rules_antigravity"}},
	{file: "docs/architecture.md", pattern: `(\d+) agentes MD generados`, keys: []string{"agents_antigravity"}},
	{file: "docs/comparison-gentle-ai.md", pattern: `(\d+) especialistas por cliente`, keys: []string{"agents_claude"}},
}

func contractCounts(t *testing.T) map[string]int {
	t.Helper()
	raw, err := os.ReadFile("../../contracts/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	counts := make(map[string]int, len(m))
	for k, v := range m {
		n, ok := v.(float64)
		if !ok {
			continue // claves no numéricas (description)
		}
		counts[k] = int(n)
	}
	counts["skills_total"] = counts["skills_base"] + counts["skills_contrib"]
	counts["mcp_servers"] = countMCPServers(t)
	return counts
}

// countMCPServers parsea el opencode.jsonc del embed y cuenta los servidores
// MCP declarados en mcp.servers. JSONC: en este archivo todos los comentarios
// ocupan una línea completa (empiezan con //), así que basta con descartar
// esas líneas sin tocar URLs ("https://...").
func countMCPServers(t *testing.T) int {
	t.Helper()
	raw, err := jsonFSRead(t, "opencode/v2/opencode.jsonc")
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, line := range strings.Split(raw, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "//") {
			continue
		}
		lines = append(lines, line)
	}
	var cfg struct {
		MCP struct {
			Servers map[string]json.RawMessage `json:"servers"`
		} `json:"mcp"`
	}
	if err := json.Unmarshal([]byte(strings.Join(lines, "\n")), &cfg); err != nil {
		t.Fatalf("opencode.jsonc del embed no parsea tras quitar comentarios: %v", err)
	}
	if len(cfg.MCP.Servers) == 0 {
		t.Fatal("opencode.jsonc sin servidores MCP declarados")
	}
	return len(cfg.MCP.Servers)
}

func jsonFSRead(t *testing.T, name string) (string, error) {
	t.Helper()
	b, err := assets.FS.ReadFile(name)
	return string(b), err
}

func TestGuardedDocumentCounts(t *testing.T) {
	contract := contractCounts(t)
	for _, g := range guardedCounts {
		re, err := regexp.Compile(g.pattern)
		if err != nil {
			t.Fatalf("guardia %s: patrón inválido: %v", g.file, err)
		}
		if re.NumSubexp() != len(g.keys) {
			t.Fatalf("guardia %s %q: %d claves para %d grupos de captura", g.file, g.pattern, len(g.keys), re.NumSubexp())
		}
		body, err := os.ReadFile(path.Join("../..", g.file))
		if err != nil {
			t.Fatalf("guardia %s: %v", g.file, err)
		}
		matches := re.FindAllStringSubmatch(string(body), -1)
		if len(matches) == 0 {
			t.Errorf("guardia %s: el patrón %q no matchea nada; el documento cambió: actualizá el guardia o quitá el conteo de la prosa", g.file, g.pattern)
			continue
		}
		for _, match := range matches {
			for i, key := range g.keys {
				want, ok := contract[key]
				if !ok {
					t.Fatalf("clave %q no existe en contracts/manifest.json", key)
				}
				got, convErr := strconv.Atoi(match[i+1])
				if convErr != nil {
					t.Errorf("guardia %s %q: captura %q no es número: %v", g.file, g.pattern, match[i+1], convErr)
					continue
				}
				if got != want {
					t.Errorf("guardia %s: %q dice %d pero %s = %d según contracts/manifest.json", g.file, g.pattern, got, key, want)
				}
			}
		}
	}
}
