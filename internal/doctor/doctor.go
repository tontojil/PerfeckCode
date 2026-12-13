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
	return problems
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
