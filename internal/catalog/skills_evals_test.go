package catalog

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/tontojil/perfeckcode/internal/assets"
)

// Evals de enrutamiento de skills (T17): el archivo vive en evals/ como
// artefacto del repositorio, NO como asset instalable; el embed no cambia.
const (
	skillsRoutingPath   = "../../evals/skills-routing.json"
	skillsRoutingSchema = "../../evals/skills-routing.schema.json"
	skillsRoutingMin    = 12
	skillsRoutingPrompt = 20 // largo mínimo del prompt, en caracteres
)

type skillsRoutingCase struct {
	ID            string `json:"id"`
	Prompt        string `json:"prompt"`
	ExpectedSkill string `json:"expected_skill"`
	ShouldTrigger *bool  `json:"should_trigger"` // puntero: falta != false
	Notes         string `json:"notes"`
}

type skillsRoutingFile struct {
	Schema      string              `json:"$schema"`
	Description string              `json:"description"`
	Cases       []skillsRoutingCase `json:"cases"`
}

// skillEvalsIDs devuelve los nombres reales de skills embebidas: toda
// carpeta de skills/ o skills/contrib/ que tenga SKILL.md.
func skillEvalsIDs(t *testing.T) map[string]bool {
	t.Helper()
	valid := map[string]bool{}
	for _, root := range []string{"skills", "skills/contrib"} {
		entries, err := fs.ReadDir(assets.FS, root)
		if err != nil {
			t.Fatalf("embed sin %s: %v", root, err)
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			if _, err := fs.Stat(assets.FS, root+"/"+e.Name()+"/SKILL.md"); err == nil {
				valid[e.Name()] = true
			}
		}
	}
	return valid
}

// TestSkillsRouting verifica el archivo de evals de enrutamiento:
// JSON válido, schema presente, ids únicos, expected_skill real en el
// embed, should_trigger presente, prompts suficientemente largos y al
// menos 12 casos. Cada defecto se reporta con el id del caso ofensor.
func TestSkillsRouting(t *testing.T) {
	// El schema debe existir y ser un JSON Schema draft 2020-12 usable.
	schemaRaw, err := os.ReadFile(skillsRoutingSchema)
	if err != nil {
		t.Fatalf("no se puede leer %s: %v", skillsRoutingSchema, err)
	}
	var schema struct {
		Schema      string                     `json:"$schema"`
		Required    []string                   `json:"required"`
		Properties  map[string]json.RawMessage `json:"properties"`
		Definitions map[string]json.RawMessage `json:"$defs"`
	}
	if err := json.Unmarshal(schemaRaw, &schema); err != nil {
		t.Fatalf("%s no es JSON válido: %v", skillsRoutingSchema, err)
	}
	if !strings.Contains(schema.Schema, "2020-12") {
		t.Fatalf("%s debe declarar draft 2020-12, tiene %q", skillsRoutingSchema, schema.Schema)
	}
	if len(schema.Required) == 0 {
		t.Fatalf("%s sin campos required en la raíz", skillsRoutingSchema)
	}

	raw, err := os.ReadFile(skillsRoutingPath)
	if err != nil {
		t.Fatalf("no se puede leer %s: %v", skillsRoutingPath, err)
	}
	var routing skillsRoutingFile
	if err := json.Unmarshal(raw, &routing); err != nil {
		t.Fatalf("%s no es JSON válido: %v", skillsRoutingPath, err)
	}
	if len(routing.Cases) < skillsRoutingMin {
		t.Errorf("solo %d casos, el mínimo es %d", len(routing.Cases), skillsRoutingMin)
	}

	valid := skillEvalsIDs(t)
	seen := map[string]bool{}
	idPattern := regexp.MustCompile(`^sr-[0-9]{3}$`)
	var defects []string
	flag := func(id, format string, args ...any) {
		defects = append(defects, fmt.Sprintf("  %s: %s", id, fmt.Sprintf(format, args...)))
	}
	for _, c := range routing.Cases {
		id := c.ID
		if id == "" {
			id = "(sin id)"
		}
		if !idPattern.MatchString(c.ID) {
			flag(id, "id %q no cumple el patrón sr-###", c.ID)
		}
		if seen[c.ID] {
			flag(id, "id repetido")
		}
		seen[c.ID] = true
		if c.ShouldTrigger == nil {
			flag(id, "should_trigger faltante")
		}
		if utf8.RuneCountInString(c.Prompt) < skillsRoutingPrompt {
			flag(id, "prompt demasiado corto (%d caracteres, mínimo %d)", utf8.RuneCountInString(c.Prompt), skillsRoutingPrompt)
		}
		if !valid[c.ExpectedSkill] {
			flag(id, "expected_skill %q no es una skill real del embed (skills/ o skills/contrib/ con SKILL.md)", c.ExpectedSkill)
		}
		if strings.TrimSpace(c.Notes) == "" {
			flag(id, "notes vacío: cada caso debe explicar por qué enruta ahí")
		}
	}
	if len(defects) > 0 {
		t.Errorf("evals de enrutamiento inválidos (%d defecto(s)):\n%s", len(defects), strings.Join(defects, "\n"))
	}
}
