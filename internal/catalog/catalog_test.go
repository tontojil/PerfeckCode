package catalog

import (
	"encoding/json"
	"io/fs"
	"os"
	"testing"

	"github.com/tontojil/perfeckcode/internal/assets"
)

// TestManifestMatchesEmbed verifica el contrato de tres vías:
// contracts/manifest.json == catalog.Expected == contenido real del embed.
func TestManifestMatchesEmbed(t *testing.T) {
	raw, err := os.ReadFile("../../contracts/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var manifest ExpectedCounts
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest != Expected {
		t.Fatalf("contracts/manifest.json (%+v) != catalog.Expected (%+v)", manifest, Expected)
	}
	got := ExpectedCounts{
		AgentsV1:       countTop(t, "opencode/v1/agents"),
		AgentsV2:       countTop(t, "opencode/v2/agents"),
		AgentsClaude:   countTop(t, "claude/agents"),
		CommandsV1:     countTop(t, "opencode/v1/commands"),
		CommandsV2:     countTop(t, "opencode/v2/commands"),
		CommandsClaude: countTop(t, "claude/commands"),
		SkillsBase:     countSkills(t, "skills"),
		SkillsContrib:  countSkills(t, "skills/contrib"),
		Hooks:          countTop(t, "claude/hooks"),
		Templates:      countTop(t, "claude/templates"),
		RulesCommon:    countTop(t, "claude/rules/common"),
	}
	if got != Expected {
		t.Fatalf("conteo del embed (%+v) != Expected (%+v)", got, Expected)
	}
	// Toda fuente del catálogo existe en el embed.
	for _, c := range All() {
		if _, err := fs.Stat(assets.FS, c.Source); err != nil {
			t.Fatalf("componente %s: fuente %s no está en el embed: %v", c.Name, c.Source, err)
		}
	}
}

func countTop(t *testing.T, dir string) int {
	t.Helper()
	entries, err := fs.ReadDir(assets.FS, dir)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range entries {
		if !e.IsDir() {
			n++
		}
	}
	return n
}

func countSkills(t *testing.T, dir string) int {
	t.Helper()
	entries, err := fs.ReadDir(assets.FS, dir)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range entries {
		if e.IsDir() {
			if _, err := fs.Stat(assets.FS, dir+"/"+e.Name()+"/SKILL.md"); err == nil {
				n++
			}
		}
	}
	return n
}

// TestPlanVersions garantiza que V1 no recibe extras de V2 y viceversa.
func TestPlanVersions(t *testing.T) {
	v1, err := Plan("v1")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range v1 {
		if c.Target == "cli.json" || c.Target == "themes" || c.Target == "plugins" {
			t.Fatalf("plan v1 no debe incluir %s", c.Target)
		}
	}
	v2, err := Plan("v2")
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]bool{}
	for _, c := range v2 {
		found[c.Target] = true
	}
	for _, want := range []string{"cli.json", "package.json", "themes", "plugins", ".claude/skills"} {
		if !found[want] {
			t.Fatalf("plan v2 debe incluir %s", want)
		}
	}
	if _, err := Plan("v3"); err == nil {
		t.Fatal("Plan(v3) debió fallar")
	}
	// UninstallPlan no incluye settings.json y deduplica opencode.
	for _, c := range UninstallPlan() {
		if c.Kind == KindSettings {
			t.Fatal("UninstallPlan no debe incluir settings")
		}
	}
}
