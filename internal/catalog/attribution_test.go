package catalog

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/tontojil/perfeckcode/internal/assets"
)

// TestAttribution aplica S5 (atribución de terceros) sobre el embed real.
//
// (a) Toda skill adaptada de un tercero lleva NOTICE.md que nombra el
// repositorio upstream de GitHub y su licencia (MIT o Apache).
// (b) Todo asset instalado que duplica la escalera de minimalismo nombra
// su origen (DietrichGebert/ponytail, MIT) en su propio texto, en
// minúscula para que la búsqueda del origen sea literal.
func TestAttribution(t *testing.T) {
	licencia := regexp.MustCompile(`(?i)\b(mit|apache)\b`)

	// (a) Skills adaptadas: NOTICE.md con origen upstream y licencia.
	porSkill := []string{
		"anuncios-pagos",
		"compliance-cl",
		"desarrollo-con-subagentes",
		"diagram-design",
		"minimalismo",
		"simplify-codebase",
		"test-value",
	}
	for _, name := range porSkill {
		ruta := "skills/" + name + "/NOTICE.md"
		raw, err := fs.ReadFile(assets.FS, ruta)
		if err != nil {
			t.Errorf("%s: falta NOTICE.md en el embed: %v", name, err)
			continue
		}
		aviso := string(raw)
		if !strings.Contains(aviso, "https://github.com/") {
			t.Errorf("%s: NOTICE.md no nombra un repositorio upstream de GitHub (S5)", name)
		}
		if !licencia.MatchString(aviso) {
			t.Errorf("%s: NOTICE.md no declara licencia MIT o Apache (S5)", name)
		}
	}

	// (b) La escalera de minimalismo vive en cinco assets instalados:
	// cada uno que traiga la escalera debe nombrar a ponytail.
	conEscalera := []string{
		"claude/rules/common/minimalismo.md",
		"codex/AGENTS.md",
		"opencode/v1/AGENTS.md",
		"opencode/v2/AGENTS.md",
		"antigravity/rules/perfeckcode-core.md",
	}
	for _, name := range conEscalera {
		raw, err := fs.ReadFile(assets.FS, name)
		if err != nil {
			t.Errorf("%s: no se puede leer en el embed: %v", name, err)
			continue
		}
		asset := string(raw)
		if !strings.Contains(asset, "escalera") && !strings.Contains(asset, "Ladder") {
			t.Errorf("%s: ya no contiene la escalera de minimalismo: el test quedó huérfano, revisarlo", name)
		}
		if !strings.Contains(asset, "ponytail") {
			t.Errorf("%s: duplica la escalera de minimalismo sin atribuir su origen (DietrichGebert/ponytail, MIT)", name)
		}
	}
}
