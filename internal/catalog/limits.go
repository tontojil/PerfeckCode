// Paquete catalog: límites por harness de los assets embebidos.
//
// Los 4 CLI de destino no aplican los mismos topes. .refs/wshobson_agents
// los documenta (docs/harnesses.md y tools/adapters/capabilities.py) y
// PerfeckCode no aplica ninguno al generar assets, así que un asset que
// crece de más se trunca en silencio solo para los usuarios de ese CLI:
// Codex corta el cuerpo de una skill a 8 KiB al cargarla y recorre
// AGENTS.md con un tope de 32 KiB. Este archivo centraliza los números y
// los helpers de medición, sin política: limits_test.go los aplica como
// ratchet sobre el embed y limits_baseline.json congela la deuda ya medida.
package catalog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
)

// Topes por artifact. KiB = 1024 B, como los documenta wshobson/agents.
const (
	// SkillBodyCapBytes: Codex trunca el cuerpo de una skill (SKILL.md
	// completo, frontmatter incluido) a 8 KiB al cargarla.
	SkillBodyCapBytes = 8 * 1024
	// ContextFileCapBytes: Codex recorre AGENTS.md con un tope de 32 KiB.
	ContextFileCapBytes = 32 * 1024
	// ContextFileCapLines: presupuesto de autoría para archivos de contexto
	// (AGENTS.md / CLAUDE.md), aplicado por CI en el repositorio de origen.
	ContextFileCapLines = 150
	// SkillDirBudgetBytes: presupuesto estructural propio para el total de
	// un directorio de skill. No es un tope de ningún harness; es la valla
	// para skill nuevas. El máximo real medido (1364472 B) queda congelado
	// en limits_baseline.json y solo puede bajar.
	SkillDirBudgetBytes = 512 * 1024
)

// Limit es una fila de la tabla de topes: qué harness, qué artifact, qué
// número y de dónde sale.
type Limit struct {
	Harness  string // "codex", "todos" (presupuesto de autoría) o "perfeckcode" (tope estructural propio)
	Artifact string // qué se mide
	CapBytes int    // tope en bytes; 0 = no aplica
	CapLines int    // tope en líneas; 0 = no aplica
	Source   string // de dónde sale el número
}

// Limits es la tabla documentada de topes por harness.
var Limits = []Limit{
	{
		Harness:  "codex",
		Artifact: "cuerpo de skill (SKILL.md)",
		CapBytes: SkillBodyCapBytes,
		Source:   `wshobson/agents docs/harnesses.md: "Skill body hard cap: none | 8 KB (Codex)"; capabilities.py: skill_body_max_bytes=8*1024, trunca al cargar`,
	},
	{
		Harness:  "codex",
		Artifact: "archivo de contexto (AGENTS.md)",
		CapBytes: ContextFileCapBytes,
		Source:   `wshobson/agents capabilities.py, notes de codex: "AGENTS.md walked root->cwd with 32 KiB cap"`,
	},
	{
		Harness:  "todos",
		Artifact: "archivo de contexto (AGENTS.md, en líneas)",
		CapLines: ContextFileCapLines,
		Source:   `wshobson/agents capabilities.py: context_file_max_lines=150 ("Authoring cap (CI enforces)") para los 7 harness`,
	},
	{
		Harness:  "perfeckcode",
		Artifact: "total del directorio de skill",
		CapBytes: SkillDirBudgetBytes,
		Source:   "tope estructural propio (512 KiB) para skill nuevas; el máximo real medido hoy es 1364472 B y queda congelado a la baja en limits_baseline.json",
	},
}

// ExceedsBytes dice si size supera capBytes (un tope de 0 no aplica).
func ExceedsBytes(size, capBytes int) bool {
	return capBytes > 0 && size > capBytes
}

// ExceedsLines dice si lines supera capLines (un tope de 0 no aplica).
func ExceedsLines(lines, capLines int) bool {
	return capLines > 0 && lines > capLines
}

// CountLines cuenta las líneas de un archivo de contexto: cada '\n' cierra
// una línea y una última línea sin salto final cuenta igual.
func CountLines(data []byte) int {
	n := bytes.Count(data, []byte("\n"))
	if len(data) > 0 && data[len(data)-1] != '\n' {
		n++
	}
	return n
}

// LimitBaselineEntry es una entrada congelada del ratchet: la ruta medida y
// el techo congelado en bytes.
type LimitBaselineEntry struct {
	Path        string `json:"path"`
	FrozenBytes int    `json:"frozen_bytes"`
}

// LimitBaseline es el ratchet congelado (limits_baseline.json): la deuda ya
// medida. Una entrada congela el techo actual de un asset que hoy supera su
// tope; no es una aprobación para crecer, es un máximo que solo puede bajar.
type LimitBaseline struct {
	Note                 string               `json:"note"`
	LargestSkillDirBytes int                  `json:"largest_skill_dir_bytes"`
	DirBudgetNote        string               `json:"dir_budget_note"`
	SkillBodies          []LimitBaselineEntry `json:"skill_bodies"`
	SkillDirs            []LimitBaselineEntry `json:"skill_dirs"`
}

// LoadLimitBaseline lee y valida el ratchet congelado: cada array ordenado
// por ruta, sin rutas repetidas y sin techos no positivos.
func LoadLimitBaseline(raw []byte) (*LimitBaseline, error) {
	var b LimitBaseline
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, fmt.Errorf("limits_baseline.json no es JSON válido: %w", err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("limits_baseline.json está vacío")
	}
	for _, group := range []struct {
		name    string
		entries []LimitBaselineEntry
	}{
		{"skill_bodies", b.SkillBodies},
		{"skill_dirs", b.SkillDirs},
	} {
		if !sort.SliceIsSorted(group.entries, func(i, j int) bool {
			return group.entries[i].Path < group.entries[j].Path
		}) {
			return nil, fmt.Errorf("%s no está ordenado por ruta", group.name)
		}
		seen := map[string]bool{}
		for _, e := range group.entries {
			if e.Path == "" {
				return nil, fmt.Errorf("%s: entrada sin ruta", group.name)
			}
			if seen[e.Path] {
				return nil, fmt.Errorf("%s: ruta repetida %s", group.name, e.Path)
			}
			seen[e.Path] = true
			if e.FrozenBytes <= 0 {
				return nil, fmt.Errorf("%s: techo no positivo para %s (%d)", group.name, e.Path, e.FrozenBytes)
			}
		}
	}
	if b.LargestSkillDirBytes <= 0 {
		return nil, fmt.Errorf("largest_skill_dir_bytes no es positivo (%d)", b.LargestSkillDirBytes)
	}
	return &b, nil
}
