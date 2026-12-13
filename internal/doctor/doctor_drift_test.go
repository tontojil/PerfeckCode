package doctor

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/tontojil/perfeckcode/internal/assets"
)

// fixtureArbol construye un embed mínimo con un agente en los 4 árboles
// derivados. cada llamada puede alterar una copia para provocar drift.
func fixtureArbol(claudeBody, agyBody, codexBody, v1Body, v2Body string) fstest.MapFS {
	return fstest.MapFS{
		"claude/agents/a.md":            {Data: []byte("---\nname: a\ndescription: Agente A\n---\n\n" + claudeBody + "\n")},
		"antigravity/agents/a.md":       {Data: []byte("---\nname: a\ndescription: Agente A\n---\n\n" + agyBody + "\n")},
		"codex/agents/a.toml":           {Data: []byte("name = \"a\"\ndescription = \"Agente A\"\ndeveloper_instructions = '''\n" + codexBody + "\n'''\n")},
		"opencode/v1/agents/a.md":       {Data: []byte("---\ndescription: Agente A\nmode: subagent\n---\n\n" + v1Body + "\n")},
		"opencode/v2/agents/a.md":       {Data: []byte("---\ndescription: Agente A\nmode: subagent\n---\n\n" + v2Body + "\n")},
		"opencode/v2/agents/perfeck.md": {Data: []byte("---\ndescription: Primario V2\nmode: primary\n---\n\nCuerpo propio V2.\n")},
	}
}

const cuerpoBase = "Usted es el agente A.\n\n## Skills\n\n- `x`: hace x."

func TestVerifyAgentDriftEmbedLimpio(t *testing.T) {
	problems := verifyAgentDrift(assets.FS)
	if len(problems) != 0 {
		t.Fatalf("el embed real no debería tener drift, pero doctor reportó:\n%s",
			strings.Join(problemas(problems), "\n"))
	}
}

func problemas(ps []Problem) []string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = p.Message
	}
	return out
}

func TestVerifyAgentDriftDetectaDrift(t *testing.T) {
	casos := []struct {
		nombre   string
		arbol    fstest.MapFS
		contiene []string
	}{
		{
			nombre:   "antigravity con cuerpo distinto",
			arbol:    fixtureArbol(cuerpoBase, "Cuerpo editado a mano en antigravity.", cuerpoBase, cuerpoBase, "Lee ~/.claude/agents/a.md"),
			contiene: []string{"antigravity", "a", "claude/agents/a.md"},
		},
		{
			nombre: "codex con developer_instructions distinto",
			arbol: fixtureArbol(cuerpoBase, cuerpoBase,
				"Cuerpo editado a mano en el TOML de codex.", cuerpoBase,
				"Lee ~/.claude/agents/a.md"),
			contiene: []string{"codex", "a", "claude/agents/a.md"},
		},
		{
			nombre:   "opencode v1 con cuerpo distinto",
			arbol:    fixtureArbol(cuerpoBase, cuerpoBase, cuerpoBase, "Cuerpo editado a mano en v1.", "Lee ~/.claude/agents/a.md"),
			contiene: []string{"opencode/v1", "a", "claude/agents/a.md"},
		},
		{
			nombre:   "opencode v2 con apuntador cruzado",
			arbol:    fixtureArbol(cuerpoBase, cuerpoBase, cuerpoBase, cuerpoBase, "Lee ~/.claude/agents/perfeck.md"),
			contiene: []string{"opencode/v2", "a", "claude/agents/a.md"},
		},
		{
			nombre: "antigravity sin el archivo derivado",
			arbol: fstest.MapFS{
				"claude/agents/a.md":      {Data: []byte("---\nname: a\ndescription: A\n---\n\n" + cuerpoBase)},
				"claude/agents/b.md":      {Data: []byte("---\nname: b\ndescription: B\n---\n\n" + cuerpoBase)},
				"antigravity/agents/a.md": {Data: []byte("---\nname: a\ndescription: A\n---\n\n" + cuerpoBase)},
			},
			contiene: []string{"antigravity", "b.md"},
		},
		{
			nombre: "codex con archivo extra",
			arbol: fstest.MapFS{
				"claude/agents/a.md":  {Data: []byte("---\nname: a\ndescription: A\n---\n\n" + cuerpoBase)},
				"codex/agents/a.toml": {Data: []byte("name = \"a\"\ndescription = \"A\"\ndeveloper_instructions = '''\n" + cuerpoBase + "\n'''\n")},
				"codex/agents/z.toml": {Data: []byte("name = \"z\"\ndescription = \"Z\"\ndeveloper_instructions = '''\n" + cuerpoBase + "\n'''\n")},
			},
			contiene: []string{"codex", "z.toml"},
		},
	}
	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			problems := verifyAgentDrift(tc.arbol)
			if len(problems) == 0 {
				t.Fatal("se esperaba drift, doctor no reportó nada")
			}
			for _, want := range tc.contiene {
				found := false
				for _, p := range problems {
					if strings.Contains(p.Message, want) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("ningún problema menciona %q; problemas:\n%s", want, strings.Join(problemas(problems), "\n"))
				}
			}
		})
	}
}

func TestVerifyAgentDriftArbolLimpio(t *testing.T) {
	arbol := fixtureArbol(cuerpoBase, cuerpoBase, cuerpoBase, cuerpoBase, "Usted lee y aplica ~/.claude/agents/a.md al pie de la letra.")
	if problems := verifyAgentDrift(arbol); len(problems) != 0 {
		t.Fatalf("fixture sin drift reportó problemas:\n%s", strings.Join(problemas(problems), "\n"))
	}
}
