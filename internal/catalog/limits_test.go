package catalog

import (
	"io/fs"
	"os"
	"path"
	"sort"
	"testing"

	"github.com/tontojil/perfeckcode/internal/assets"
)

// Tests del ratchet de límites por harness (limits.go + limits_baseline.json).
//
// Cada tope se aplica sobre el embed real (assets.FS) sin golden files, sin
// git y sin red. La deuda ya medida está congelada en limits_baseline.json:
// una entrada es un techo, no una aprobación, y solo puede bajar. En éxito
// cada test registra el valor máximo medido (t.Logf, visible con -v) para
// ver el crecimiento antes de que rompa.

// skillInfo es una skill hoja del embed: directorio con SKILL.md propio.
type skillInfo struct {
	Path     string // ruta en el embed, p. ej. "skills/api-claude"
	BodySize int    // bytes del SKILL.md completo, frontmatter incluido
	DirBytes int    // bytes de todo el directorio de la skill
}

// loadLimitBaseline lee el ratchet congelado desde el disco del paquete.
func loadLimitBaseline(t *testing.T) *LimitBaseline {
	t.Helper()
	raw, err := os.ReadFile("limits_baseline.json")
	if err != nil {
		t.Fatalf("no se puede leer limits_baseline.json: %v", err)
	}
	b, err := LoadLimitBaseline(raw)
	if err != nil {
		t.Fatalf("limits_baseline.json inválido: %v", err)
	}
	return b
}

// fileBytes devuelve el tamaño en bytes de un archivo del embed.
func fileBytes(t *testing.T, name string) int {
	t.Helper()
	raw, err := fs.ReadFile(assets.FS, name)
	if err != nil {
		t.Fatalf("no se puede leer %s en el embed: %v", name, err)
	}
	return len(raw)
}

// dirTotalBytes suma los bytes de todos los archivos bajo un directorio del embed.
func dirTotalBytes(t *testing.T, dir string) int {
	t.Helper()
	total := 0
	err := fs.WalkDir(assets.FS, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			info, err := d.Info()
			if err != nil {
				return err
			}
			total += int(info.Size())
		}
		return nil
	})
	if err != nil {
		t.Fatalf("no se puede recorrer %s en el embed: %v", dir, err)
	}
	return total
}

// enumerateSkills lista las skills hoja del embed. Un directorio de primer
// nivel con SKILL.md es una skill; uno sin SKILL.md es un contenedor
// (hoy skills/contrib) y se baja un nivel: cada subdirectorio debe ser una
// skill con SKILL.md propio.
func enumerateSkills(t *testing.T) []skillInfo {
	t.Helper()
	entries, err := fs.ReadDir(assets.FS, "skills")
	if err != nil {
		t.Fatalf("no se puede leer skills/ en el embed: %v", err)
	}
	var skills []skillInfo
	var containerDirs []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := "skills/" + e.Name()
		if _, err := fs.Stat(assets.FS, name+"/SKILL.md"); err == nil {
			skills = append(skills, skillInfo{Path: name})
			continue
		}
		// Contenedor: bajar un nivel y exigir SKILL.md en cada subdirectorio.
		subEntries, err := fs.ReadDir(assets.FS, name)
		if err != nil {
			t.Fatalf("no se puede leer el contenedor %s: %v", name, err)
		}
		for _, sub := range subEntries {
			if !sub.IsDir() {
				continue
			}
			subName := name + "/" + sub.Name()
			if _, err := fs.Stat(assets.FS, subName+"/SKILL.md"); err != nil {
				t.Fatalf("skills: %s/%s no tiene SKILL.md y %s tampoco es una skill", name, sub.Name(), name)
			}
			containerDirs = append(containerDirs, subName)
			skills = append(skills, skillInfo{Path: subName})
		}
	}
	if len(containerDirs) == 0 {
		t.Fatalf("skills: se esperaba al menos un contenedor de skills (skills/contrib) con skills anidadas")
	}
	sort.Slice(skills, func(i, j int) bool { return skills[i].Path < skills[j].Path })
	for i := range skills {
		skills[i].BodySize = fileBytes(t, path.Join(skills[i].Path, "SKILL.md"))
		skills[i].DirBytes = dirTotalBytes(t, skills[i].Path)
	}
	return skills
}

// baselineIndex indexa las entradas de un grupo por ruta.
func baselineIndex(entries []LimitBaselineEntry) map[string]int {
	m := make(map[string]int, len(entries))
	for _, e := range entries {
		m[e.Path] = e.FrozenBytes
	}
	return m
}

// TestLimitSkillBodyCap aplica el tope Codex de 8 KiB al cuerpo de cada
// skill: quien lo supere debe estar en el baseline y no pasar de su techo.
func TestLimitSkillBodyCap(t *testing.T) {
	baseline := loadLimitBaseline(t)
	frozen := baselineIndex(baseline.SkillBodies)
	skills := enumerateSkills(t)
	largest, largestPath := 0, ""
	for _, s := range skills {
		if s.BodySize > largest {
			largest, largestPath = s.BodySize, s.Path
		}
		if !ExceedsBytes(s.BodySize, SkillBodyCapBytes) {
			continue
		}
		ceiling, ok := frozen[s.Path+"/SKILL.md"]
		if !ok {
			t.Errorf("%s/SKILL.md mide %d B y supera el tope Codex de %d B (8 KiB): o se parte el cuerpo en references/ o se congela en limits_baseline.json; no hay entrada para esta ruta", s.Path, s.BodySize, SkillBodyCapBytes)
			continue
		}
		if s.BodySize > ceiling {
			t.Errorf("%s/SKILL.md mide %d B, más que su techo congelado de %d B (tope %d B): el ratchet solo permite bajar", s.Path, s.BodySize, ceiling, SkillBodyCapBytes)
		}
	}
	t.Logf("cuerpo de skill más grande: %s con %d B (tope %d B)", largestPath, largest, SkillBodyCapBytes)
}

// TestLimitSkillDirBudget aplica el presupuesto estructural de 512 KiB al
// total de cada directorio de skill: quien lo supere debe estar en el
// baseline sin pasar de su techo, y el máximo global solo puede bajar.
func TestLimitSkillDirBudget(t *testing.T) {
	baseline := loadLimitBaseline(t)
	frozen := baselineIndex(baseline.SkillDirs)
	skills := enumerateSkills(t)
	largest, largestPath := 0, ""
	for _, s := range skills {
		if s.DirBytes > largest {
			largest, largestPath = s.DirBytes, s.Path
		}
		if !ExceedsBytes(s.DirBytes, SkillDirBudgetBytes) {
			continue
		}
		ceiling, ok := frozen[s.Path]
		if !ok {
			t.Errorf("el directorio %s suma %d B y supera el presupuesto de %d B (512 KiB): se congela en limits_baseline.json o se reduce", s.Path, s.DirBytes, SkillDirBudgetBytes)
			continue
		}
		if s.DirBytes > ceiling {
			t.Errorf("el directorio %s suma %d B, más que su techo congelado de %d B (presupuesto %d B): el ratchet solo permite bajar", s.Path, s.DirBytes, ceiling, SkillDirBudgetBytes)
		}
	}
	if largest > baseline.LargestSkillDirBytes {
		t.Errorf("el directorio de skill más grande mide %d B (%s), más que el máximo global congelado de %d B: el ratchet solo permite bajar", largest, largestPath, baseline.LargestSkillDirBytes)
	}
	t.Logf("directorio de skill más grande: %s con %d B (presupuesto %d B, máximo congelado %d B)", largestPath, largest, SkillDirBudgetBytes, baseline.LargestSkillDirBytes)
}

// TestLimitNewSkillUnderCaps exige que toda skill fuera del baseline (una
// skill nueva, o una que ya bajó de los topes) quepa bajo el tope de cuerpo
// y el presupuesto de directorio.
func TestLimitNewSkillUnderCaps(t *testing.T) {
	baseline := loadLimitBaseline(t)
	bodies := baselineIndex(baseline.SkillBodies)
	dirs := baselineIndex(baseline.SkillDirs)
	for _, s := range enumerateSkills(t) {
		if _, ok := bodies[s.Path+"/SKILL.md"]; ok {
			continue
		}
		if _, ok := dirs[s.Path]; ok {
			continue
		}
		if ExceedsBytes(s.BodySize, SkillBodyCapBytes) {
			t.Errorf("skill nueva (fuera del baseline) %s: SKILL.md mide %d B y supera el tope Codex de %d B (8 KiB)", s.Path, s.BodySize, SkillBodyCapBytes)
		}
		if ExceedsBytes(s.DirBytes, SkillDirBudgetBytes) {
			t.Errorf("skill nueva (fuera del baseline) %s: el directorio suma %d B y supera el presupuesto de %d B (512 KiB)", s.Path, s.DirBytes, SkillDirBudgetBytes)
		}
	}
}

// TestLimitBaselineRot mantiene el baseline a la baja: toda entrada cuya
// skill ya no supera su tope está podrida y debe borrarse, y toda entrada
// que apunte a una skill que ya no existe está vencida.
func TestLimitBaselineRot(t *testing.T) {
	baseline := loadLimitBaseline(t)
	skills := enumerateSkills(t)
	currentBody := map[string]int{}
	currentDir := map[string]int{}
	for _, s := range skills {
		currentBody[s.Path+"/SKILL.md"] = s.BodySize
		currentDir[s.Path] = s.DirBytes
	}
	for _, group := range []struct {
		name    string
		entries []LimitBaselineEntry
		current map[string]int
		cap     int
	}{
		{"skill_bodies", baseline.SkillBodies, currentBody, SkillBodyCapBytes},
		{"skill_dirs", baseline.SkillDirs, currentDir, SkillDirBudgetBytes},
	} {
		for _, e := range group.entries {
			size, ok := group.current[e.Path]
			if !ok {
				t.Errorf("baseline podrido: %s congeló %s (%d B) pero esa ruta ya no existe en el embed; bórrala del baseline", group.name, e.Path, e.FrozenBytes)
				continue
			}
			if !ExceedsBytes(size, group.cap) {
				t.Errorf("baseline podrido: %s mide hoy %d B, ya no supera su tope de %d B (congelado en %d B): borra la entrada para que el baseline solo baje", e.Path, size, group.cap, e.FrozenBytes)
			}
		}
	}
}

// TestLimitCodexAgentsMD aplica el tope de 32 KiB que Codex usa al recorrer
// AGENTS.md.
func TestLimitCodexAgentsMD(t *testing.T) {
	size := fileBytes(t, "codex/AGENTS.md")
	if ExceedsBytes(size, ContextFileCapBytes) {
		t.Errorf("codex/AGENTS.md mide %d B y supera el tope Codex de %d B (32 KiB): Codex lo trunca al recorrerlo", size, ContextFileCapBytes)
	}
	t.Logf("codex/AGENTS.md: %d B (tope %d B)", size, ContextFileCapBytes)
}

// TestLimitContextFileLines aplica el presupuesto de autoría de 150 líneas a
// los archivos de contexto por harness. Los AGENTS.md que viven dentro de un
// directorio de skill (vercel-react-best-practices, vercel-composition-
// patterns) quedan fuera a propósito: son contenido de la skill, no contexto
// del harness.
func TestLimitContextFileLines(t *testing.T) {
	contextFiles := []string{
		"codex/AGENTS.md",
		"opencode/v1/AGENTS.md",
		"opencode/v2/AGENTS.md",
	}
	largest, largestPath := 0, ""
	for _, name := range contextFiles {
		lines := CountLines(mustReadEmbed(t, name))
		if lines > largest {
			largest, largestPath = lines, name
		}
		if ExceedsLines(lines, ContextFileCapLines) {
			t.Errorf("%s tiene %d líneas y supera el presupuesto de autoría de %d líneas", name, lines, ContextFileCapLines)
		}
	}
	t.Logf("archivo de contexto con más líneas: %s con %d (presupuesto %d)", largestPath, largest, ContextFileCapLines)
}

// mustReadEmbed lee un archivo del embed o aborta el test.
func mustReadEmbed(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := fs.ReadFile(assets.FS, name)
	if err != nil {
		t.Fatalf("no se puede leer %s en el embed: %v", name, err)
	}
	return raw
}

// TestLimitEverySkillHasSkillMD verifica la estructura que hace medibles los
// topes: todo directorio de skill tiene SKILL.md propio, bajando un nivel en
// los contenedores (skills/contrib).
func TestLimitEverySkillHasSkillMD(t *testing.T) {
	skills := enumerateSkills(t)
	if len(skills) == 0 {
		t.Fatal("skills: no se encontró ninguna skill con SKILL.md en el embed")
	}
	t.Logf("skills con SKILL.md: %d", len(skills))
}
