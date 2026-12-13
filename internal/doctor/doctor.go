// Paquete doctor: verifica el embed y, opcionalmente, lo instalado.
//
// Espejo en Go de scripts/doctor.ps1 (que sigue para uso sin binario):
// conteos del catálogo, agentes primarios por versión y archivos clave.
package doctor

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/tontojil/perfeckcode/internal/catalog"
	"github.com/tontojil/perfeckcode/internal/installer"
)

// Problem es un hallazgo del diagnóstico.
type Problem struct {
	Message string
}

func (p Problem) String() string { return p.Message }

// countTop cuenta archivos directos (no recursivo) bajo un dir del embed.
func countTop(fsys fs.FS, dir string) (int, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() {
			n++
		}
	}
	return n, nil
}

// countSkills cuenta directorios con SKILL.md bajo un dir del embed.
func countSkills(fsys fs.FS, dir string) (int, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if _, err := fs.Stat(fsys, dir+"/"+e.Name()+"/SKILL.md"); err == nil {
			n++
		}
	}
	return n, nil
}

func expect(problems *[]Problem, nombre string, got, want int, err error) {
	if err != nil {
		*problems = append(*problems, Problem{fmt.Sprintf("%s: no se pudo leer (%v)", nombre, err)})
		return
	}
	if got != want {
		*problems = append(*problems, Problem{fmt.Sprintf("%s: tiene %d, se esperaban %d", nombre, got, want)})
	}
}

// VerifyEmbed verifica conteos y archivos clave dentro del embed.FS.
func VerifyEmbed(fsys fs.FS) []Problem {
	var problems []Problem
	e := catalog.Expected
	cases := []struct {
		nombre string
		fn     func() (int, error)
		want   int
	}{
		{"opencode/v1/agents", func() (int, error) { return countTop(fsys, "opencode/v1/agents") }, e.AgentsV1},
		{"opencode/v2/agents", func() (int, error) { return countTop(fsys, "opencode/v2/agents") }, e.AgentsV2},
		{"claude/agents", func() (int, error) { return countTop(fsys, "claude/agents") }, e.AgentsClaude},
		{"opencode/v1/commands", func() (int, error) { return countTop(fsys, "opencode/v1/commands") }, e.CommandsV1},
		{"opencode/v2/commands", func() (int, error) { return countTop(fsys, "opencode/v2/commands") }, e.CommandsV2},
		{"claude/commands", func() (int, error) { return countTop(fsys, "claude/commands") }, e.CommandsClaude},
		{"skills (base)", func() (int, error) { return countSkills(fsys, "skills") }, e.SkillsBase},
		{"skills/contrib", func() (int, error) { return countSkills(fsys, "skills/contrib") }, e.SkillsContrib},
		{"claude/hooks", func() (int, error) { return countTop(fsys, "claude/hooks") }, e.Hooks},
		{"claude/templates", func() (int, error) { return countTop(fsys, "claude/templates") }, e.Templates},
		{"claude/rules/common", func() (int, error) { return countTop(fsys, "claude/rules/common") }, e.RulesCommon},
	}
	for _, tc := range cases {
		got, err := tc.fn()
		expect(&problems, tc.nombre, got, tc.want, err)
	}
	// Archivos clave y agentes primarios de cada perfil.
	for _, clave := range []string{
		"opencode/v1/AGENTS.md", "opencode/v1/opencode.jsonc", "opencode/v1/agents/tonto-jil.md",
		"opencode/v2/AGENTS.md", "opencode/v2/opencode.jsonc", "opencode/v2/cli.json",
		"opencode/v2/package.json", "opencode/v2/agents/perfeck.md",
		"opencode/v2/themes/perfeckcode.json", "opencode/v2/plugins/guard.js",
		"opencode/v2/plugins/perfeck-banner.js", "opencode/v2/plugins/perfeckcode/tui.tsx",
		"settings.template.json", "skill-registry.md",
	} {
		if _, err := fs.Stat(fsys, clave); err != nil {
			problems = append(problems, Problem{fmt.Sprintf("falta %s en el embed", clave)})
		}
	}
	// Toda fuente del catálogo debe existir en el embed.
	for _, c := range catalog.All() {
		if _, err := fs.Stat(fsys, c.Source); err != nil {
			problems = append(problems, Problem{fmt.Sprintf("componente %s: fuente %s no existe en el embed", c.Name, c.Source)})
		}
	}
	// Gobernanza de skills (patrón skillregistry de gentle-ai): frontmatter
	// válido (name == carpeta, description no trivial) y registro al día.
	problems = append(problems, verifySkills(fsys)...)
	return problems
}

var registryTokenRe = regexp.MustCompile(`[A-Za-z0-9_-]+`)

// verifySkills valida el frontmatter de cada SKILL.md y que skill-registry.md
// liste todas las skills instalables.
func verifySkills(fsys fs.FS) []Problem {
	var problems []Problem
	registry, err := fs.ReadFile(fsys, "skill-registry.md")
	if err != nil {
		return []Problem{{"skill-registry.md no legible en el embed"}}
	}
	// Tokens exactos del registro: un Contains por subcadena daría por
	// registrada a `pdf` si solo existiera `pdf-forms`.
	registered := map[string]bool{}
	for _, tok := range registryTokenRe.FindAllString(string(registry), -1) {
		registered[tok] = true
	}
	for _, dir := range []string{"skills", "skills/contrib"} {
		entries, err := fs.ReadDir(fsys, dir)
		if err != nil {
			problems = append(problems, Problem{fmt.Sprintf("%s: no legible (%v)", dir, err)})
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			raw, err := fs.ReadFile(fsys, dir+"/"+e.Name()+"/SKILL.md")
			if err != nil {
				continue // sin SKILL.md: ya lo cubre el conteo esperado
			}
			name, desc := parseFrontmatter(string(raw))
			if name != e.Name() {
				problems = append(problems, Problem{fmt.Sprintf("skill %s: name '%s' no coincide con la carpeta", e.Name(), name)})
			}
			if len([]rune(desc)) < 10 {
				problems = append(problems, Problem{fmt.Sprintf("skill %s: description ausente o trivial", e.Name())})
			}
			if !registered[e.Name()] {
				problems = append(problems, Problem{fmt.Sprintf("skill %s: no registrada en skill-registry.md", e.Name())})
			}
		}
	}
	return problems
}

// parseFrontmatter extrae name y description del primer bloque --- ... ---.
// Soporta block scalars YAML (>-, >, |) uniéndose con espacios.
func parseFrontmatter(text string) (name, desc string) {
	lines := strings.Split(text, "\n")
	start := -1
	for i, l := range lines {
		if strings.TrimSpace(l) == "---" {
			start = i
			break
		}
	}
	if start < 0 {
		return "", ""
	}
	blockScalar := false
	for i := start + 1; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], "\r")
		if strings.TrimSpace(line) == "---" {
			break
		}
		if blockScalar && (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) {
			desc += " " + strings.TrimSpace(line)
			continue
		}
		blockScalar = false
		key, value, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		value = strings.TrimSpace(value)
		switch key {
		case "name":
			name = strings.Trim(value, `"'`)
		case "description":
			if value == "" || value == ">" || value == ">-" || value == ">+" || value == "|" || value == "|-" || value == "|+" {
				// Block scalar explícito (>) o implícito por indentación (sin >).
				blockScalar = true
			} else {
				desc = strings.Trim(value, `"'`)
			}
		}
	}
	return name, strings.TrimSpace(desc)
}

// countFiles cuenta archivos recursivamente bajo un dir del embed.
func countFilesEmbed(fsys fs.FS, root string) (int, error) {
	n := 0
	err := fs.WalkDir(fsys, root, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			n++
		}
		return nil
	})
	return n, err
}

// countFilesDisk cuenta archivos recursivamente bajo un dir en disco.
func countFilesDisk(root string) (int, error) {
	n := 0
	err := filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			n++
		}
		return nil
	})
	return n, err
}

// VerifyInstalled comprueba que lo instalado coincide en conteo con el embed.
func VerifyInstalled(fsys fs.FS, version string, opts installer.Options) []Problem {
	plan, err := catalog.Plan(version)
	if err != nil {
		return []Problem{{err.Error()}}
	}
	home, ocDir, err := opts.Resolve()
	if err != nil {
		return []Problem{{err.Error()}}
	}
	var problems []Problem
	for _, c := range plan {
		if c.Kind == catalog.KindSettings {
			continue
		}
		dest := installer.TargetAbs(c, home, ocDir)
		info, err := os.Stat(dest)
		if err != nil {
			problems = append(problems, Problem{fmt.Sprintf("%s no instalado: %s", c.Name, dest)})
			continue
		}
		if c.Kind == catalog.KindDir {
			want, werr := countFilesEmbed(fsys, c.Source)
			got, gerr := countFilesDisk(dest)
			if werr != nil || gerr != nil {
				problems = append(problems, Problem{fmt.Sprintf("%s: error contando archivos", c.Name)})
				continue
			}
			if got != want {
				problems = append(problems, Problem{fmt.Sprintf("%s: instalado tiene %d archivos, el embed %d", c.Name, got, want)})
			}
		} else if info.IsDir() {
			problems = append(problems, Problem{fmt.Sprintf("%s: se esperaba un archivo en %s", c.Name, dest)})
		}
	}
	return problems
}
