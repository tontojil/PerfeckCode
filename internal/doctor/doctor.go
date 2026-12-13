// Paquete doctor: verifica el embed y, opcionalmente, lo instalado.
//
// Espejo en Go de scripts/doctor.ps1 (que sigue para uso sin binario):
// conteos del catálogo, agentes primarios por versión y archivos clave.
package doctor

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/tontojil/perfeckcode/internal/catalog"
	"github.com/tontojil/perfeckcode/internal/installer"
)

// Problem es un hallazgo del diagnóstico. Warning=true es aviso (no
// falla el doctor): lo usa la revisión de hooks para señalar un
// settings.json sin wiring sin declarar roja la instalación.
type Problem struct {
	Message string
	Warning bool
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
		*problems = append(*problems, Problem{Message: fmt.Sprintf("%s: no se pudo leer (%v)", nombre, err)})
		return
	}
	if got != want {
		*problems = append(*problems, Problem{Message: fmt.Sprintf("%s: tiene %d, se esperaban %d", nombre, got, want)})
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
		{"codex/agents", func() (int, error) { return countTop(fsys, "codex/agents") }, e.AgentsCodex},
		{"antigravity/agents", func() (int, error) { return countTop(fsys, "antigravity/agents") }, e.AgentsAntigravity},
		{"antigravity/rules", func() (int, error) { return countTop(fsys, "antigravity/rules") }, e.RulesAntigravity},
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
			problems = append(problems, Problem{Message: fmt.Sprintf("falta %s en el embed", clave)})
		}
	}
	// Toda fuente del catálogo debe existir en el embed.
	for _, c := range catalog.All() {
		if _, err := fs.Stat(fsys, c.Source); err != nil {
			problems = append(problems, Problem{Message: fmt.Sprintf("componente %s: fuente %s no existe en el embed", c.Name, c.Source)})
		}
	}
	// Gobernanza de skills (patrón skillregistry de gentle-ai): frontmatter
	// válido (name == carpeta, description no trivial) y registro al día.
	problems = append(problems, verifySkills(fsys)...)
	problems = append(problems, verifyCodexAgents(fsys)...)
	problems = append(problems, verifyAntigravityAgents(fsys)...)
	problems = append(problems, verifyAgentDrift(fsys)...)
	return problems
}

// bodyAfterFrontmatter devuelve el cuerpo (trim) tras el fence de cierre
// del frontmatter YAML, normalizando CRLF.
func bodyAfterFrontmatter(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return ""
	}
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			return strings.TrimSpace(strings.Join(lines[i+1:], "\n"))
		}
	}
	return ""
}

// codexInstructions extrae el literal multilínea de developer_instructions
// del TOML de un agente Codex (mismo formato que escribe gen-agents.mjs).
func codexInstructions(text string) string {
	t := strings.ReplaceAll(text, "\r\n", "\n")
	const marker = "developer_instructions = '''\n"
	i := strings.Index(t, marker)
	if i < 0 {
		return ""
	}
	rest := t[i+len(marker):]
	j := strings.Index(rest, "\n'''")
	if j < 0 {
		return ""
	}
	return strings.TrimSpace(rest[:j])
}

// verifyAgentDrift es la puerta de drift de agentes (T5): claude/agents es
// la fuente única y los demás árboles se derivan de ella. antigravity y
// codex los genera gen-agents.mjs (cuerpo completo); opencode v1 embebe
// el cuerpo completo con su propio frontmatter; opencode v2 usa wrappers
// que apuntan a ~/.claude/agents/<nombre>.md (más agentes propios V2 sin
// base en claude, que se dejan fuera de la comparación). Los mensajes
// nombran al agente ofensor y qué lado derivó.
func verifyAgentDrift(fsys fs.FS) []Problem {
	var problems []Problem
	base := map[string]string{}
	entries, err := fs.ReadDir(fsys, "claude/agents")
	if err != nil {
		return []Problem{{Message: fmt.Sprintf("claude/agents: no legible (%v)", err)}}
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		raw, err := fs.ReadFile(fsys, "claude/agents/"+e.Name())
		if err != nil {
			problems = append(problems, Problem{Message: fmt.Sprintf("claude/agents/%s: no legible", e.Name())})
			continue
		}
		base[strings.TrimSuffix(e.Name(), ".md")] = bodyAfterFrontmatter(string(raw))
	}
	// Igualdad de set y de cuerpo para los árboles espejo exactos.
	espejos := []struct {
		dir, ext, lado string
		cuerpo         func(string) string
	}{
		{"antigravity/agents", ".md", "antigravity", bodyAfterFrontmatter},
		{"codex/agents", ".toml", "codex", codexInstructions},
		{"opencode/v1/agents", ".md", "opencode v1", bodyAfterFrontmatter},
	}
	for _, m := range espejos {
		entries, err := fs.ReadDir(fsys, m.dir)
		if err != nil {
			problems = append(problems, Problem{Message: fmt.Sprintf("%s: no legible (%v)", m.dir, err)})
			continue
		}
		vistos := map[string]bool{}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), m.ext) {
				continue
			}
			name := strings.TrimSuffix(e.Name(), m.ext)
			vistos[name] = true
			cuerpoBase, enBase := base[name]
			if !enBase {
				problems = append(problems, Problem{Message: fmt.Sprintf("%s/%s: extra, no existe en claude/agents (drift en %s)", m.dir, e.Name(), m.lado)})
				continue
			}
			raw, err := fs.ReadFile(fsys, m.dir+"/"+e.Name())
			if err != nil {
				problems = append(problems, Problem{Message: fmt.Sprintf("%s/%s: no legible", m.dir, e.Name())})
				continue
			}
			if m.cuerpo(string(raw)) != cuerpoBase {
				problems = append(problems, Problem{Message: fmt.Sprintf("%s/%s: el cuerpo no coincide con claude/agents/%s.md (drift en %s)", m.dir, e.Name(), name, m.lado)})
			}
		}
		for name := range base {
			if !vistos[name] {
				problems = append(problems, Problem{Message: fmt.Sprintf("%s/%s%s: falta, derivado de claude/agents (drift en %s)", m.dir, name, m.ext, m.lado)})
			}
		}
	}
	// opencode v2: wrapper de apuntador. Si el cuerpo referencia la base
	// de claude, debe apuntar a su propio agente, no a otro.
	entries, err = fs.ReadDir(fsys, "opencode/v2/agents")
	if err != nil {
		problems = append(problems, Problem{Message: fmt.Sprintf("opencode/v2/agents: no legible (%v)", err)})
	} else {
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
				continue
			}
			raw, err := fs.ReadFile(fsys, "opencode/v2/agents/"+e.Name())
			if err != nil {
				problems = append(problems, Problem{Message: fmt.Sprintf("opencode/v2/agents/%s: no legible", e.Name())})
				continue
			}
			name := strings.TrimSuffix(e.Name(), ".md")
			body := bodyAfterFrontmatter(string(raw))
			if !strings.Contains(body, "claude/agents/") {
				continue // agente propio V2 (perfeck y similares)
			}
			if !strings.Contains(body, "claude/agents/"+name+".md") {
				problems = append(problems, Problem{Message: fmt.Sprintf("opencode/v2/agents/%s: el apuntador debe referenciar claude/agents/%s.md (drift en opencode v2)", e.Name(), name)})
			}
		}
	}
	return problems
}

// verifyCodexAgents comprueba la estructura mínima de cada agente TOML
// de Codex: name/description declarados y developer_instructions con
// cierre del literal multilínea (”' ... ”').
func verifyCodexAgents(fsys fs.FS) []Problem {
	var problems []Problem
	entries, err := fs.ReadDir(fsys, "codex/agents")
	if err != nil {
		return []Problem{{Message: fmt.Sprintf("codex/agents: no legible (%v)", err)}}
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".toml") {
			continue
		}
		raw, err := fs.ReadFile(fsys, "codex/agents/"+e.Name())
		if err != nil {
			problems = append(problems, Problem{Message: fmt.Sprintf("codex/agents/%s: no legible", e.Name())})
			continue
		}
		text := string(raw)
		wantName := strings.TrimSuffix(e.Name(), ".toml")
		if !strings.Contains(text, "name = \""+wantName+"\"") ||
			!strings.Contains(text, "description = \"") ||
			!strings.Contains(text, "developer_instructions = '''") ||
			strings.Count(text, "'''") < 2 {
			problems = append(problems, Problem{Message: fmt.Sprintf("codex/agents/%s: TOML incompleto (name/description/developer_instructions)", e.Name())})
		}
	}
	return problems
}

// verifyAntigravityAgents comprueba que cada agente MD de Antigravity
// declare name == nombre de archivo y description no trivial.
func verifyAntigravityAgents(fsys fs.FS) []Problem {
	var problems []Problem
	entries, err := fs.ReadDir(fsys, "antigravity/agents")
	if err != nil {
		return []Problem{{Message: fmt.Sprintf("antigravity/agents: no legible (%v)", err)}}
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		raw, err := fs.ReadFile(fsys, "antigravity/agents/"+e.Name())
		if err != nil {
			problems = append(problems, Problem{Message: fmt.Sprintf("antigravity/agents/%s: no legible", e.Name())})
			continue
		}
		name, desc := parseFrontmatter(string(raw))
		if name != strings.TrimSuffix(e.Name(), ".md") {
			problems = append(problems, Problem{Message: fmt.Sprintf("antigravity/agents/%s: name '%s' no coincide con el archivo", e.Name(), name)})
		}
		if len([]rune(desc)) < 10 {
			problems = append(problems, Problem{Message: fmt.Sprintf("antigravity/agents/%s: description ausente o trivial", e.Name())})
		}
	}
	return problems
}

var registryTokenRe = regexp.MustCompile(`[A-Za-z0-9_-]+`)

// verifySkills valida el frontmatter de cada SKILL.md y que skill-registry.md
// liste todas las skills instalables.
func verifySkills(fsys fs.FS) []Problem {
	var problems []Problem
	registry, err := fs.ReadFile(fsys, "skill-registry.md")
	if err != nil {
		return []Problem{{Message: "skill-registry.md no legible en el embed"}}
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
			problems = append(problems, Problem{Message: fmt.Sprintf("%s: no legible (%v)", dir, err)})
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
				problems = append(problems, Problem{Message: fmt.Sprintf("skill %s: name '%s' no coincide con la carpeta", e.Name(), name)})
			}
			if len([]rune(desc)) < 10 {
				problems = append(problems, Problem{Message: fmt.Sprintf("skill %s: description ausente o trivial", e.Name())})
			}
			if !registered[e.Name()] {
				problems = append(problems, Problem{Message: fmt.Sprintf("skill %s: no registrada en skill-registry.md", e.Name())})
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
	inDesc := false // dentro de description (inline o block scalar)
	for i := start + 1; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], "\r")
		if strings.TrimSpace(line) == "---" {
			break
		}
		// Línea en blanco dentro de description: no corta la recolección
		// (block scalars con párrafos separados por blank lines).
		if inDesc && strings.TrimSpace(line) == "" {
			continue
		}
		// Continuaciones indentadas: block scalar (>-) o escalar plano
		// multilínea sin marcador. Ambas pertenecen a description.
		if inDesc && (blockScalar || strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) && strings.TrimSpace(line) != "" {
			if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
				desc += " " + strings.TrimSpace(line)
				continue
			}
		}
		blockScalar = false
		inDesc = false
		key, value, found := strings.Cut(line, ":")
		if !found {
			continue
		}
		value = strings.TrimSpace(value)
		switch key {
		case "name":
			name = strings.Trim(value, `"'`)
		case "description":
			inDesc = true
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

// normalizePerfil normaliza el perfil pedido igual que app.normalizeVersion
// ("2"→v2, "1"→v1, vacío→v1): doctor acepta lo mismo que install.
func normalizePerfil(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	switch v {
	case "v2", "2":
		return "v2"
	case "v1", "1", "":
		return "v1"
	default:
		return v
	}
}

// VerifyInstalled comprueba que lo instalado coincide con el embed.
// T10 (estandarizacion-refs): con un estado de instalación legible
// (<home>/.perfeckcode/state.json) verifica SOLO el perfil y los
// destinos que install registró: el perfil sale del estado grabado (un
// --version explícito lo pinnear por encima, para comprobar a mano qué
// perfil quedó instalado) y los destinos se resuelven con los targets
// grabados, no con los flags de esta corrida. Sin estado legible
// (ausente o corrupto) degrada al comportamiento de catálogo — el plan
// completo del perfil — con un aviso que nombra la causa, para que la
// discrepancia sea explicable. El árbol de Antigravity se resuelve como
// install/uninstall (T27) en el modo catálogo.
func VerifyInstalled(fsys fs.FS, version string, opts installer.Options) []Problem {
	home, ocDir, codexDir, err := opts.Resolve()
	if err != nil {
		return []Problem{{Message: err.Error()}}
	}
	agDir := installer.ResolveAntigravityDir(home, opts.AntigravityDir, opts.Home != "")
	state, found, serr := installer.LoadState(home)
	if serr != nil || !found {
		motivo := "no existe"
		if serr != nil {
			motivo = serr.Error()
		}
		perfil := version
		if perfil == "" {
			perfil = "v1"
		}
		perfil = normalizePerfil(perfil)
		plan, perr := catalog.Plan(perfil)
		if perr != nil {
			return []Problem{{Message: perr.Error()}}
		}
		aviso := Problem{Warning: true, Message: fmt.Sprintf(
			"no hay estado de instalación legible en %s (%s): se verifica el catálogo completo del perfil %s; los hallazgos pueden incluir componentes que install no escribió",
			installer.StatePath(home), motivo, perfil)}
		return append([]Problem{aviso}, verifyPlan(fsys, plan, home, ocDir, codexDir, agDir, opts)...)
	}
	// Con estado: el perfil grabado manda; --version explícito lo pinnear.
	perfil := state.Profile
	if version != "" {
		perfil = version
	}
	if perfil == "" {
		perfil = "v1"
	}
	perfil = normalizePerfil(perfil)
	plan, perr := catalog.Plan(perfil)
	if perr != nil {
		return []Problem{{Message: perr.Error()}}
	}
	// Los destinos se resuelven con los targets grabados por install:
	// el estado es la verdad de dónde se instaló, aunque esta corrida
	// pase otros flags de resolución.
	t := state.Targets
	return verifyPlan(fsys, plan, t.Home, t.OpenCode, t.Codex, t.Antigravity, opts)
}

// verifyPlan verifica un plan contra los destinos resueltos. Lo
// comparten el modo estado (targets grabados por install) y el modo
// catálogo (flags de esta corrida). KindSettings siempre pasa por
// verifySettings (create-only: puede existir sin haber sido escrito por
// install).
func verifyPlan(fsys fs.FS, plan []catalog.Component, home, ocDir, codexDir, agDir string, opts installer.Options) []Problem {
	var problems []Problem
	for _, c := range plan {
		dest := installer.TargetAbsWith(c, home, ocDir, codexDir, agDir)
		if c.Kind == catalog.KindSettings {
			problems = append(problems, verifySettings(fsys, c, dest, home, opts)...) // T26
			continue
		}
		info, err := os.Stat(dest)
		if err != nil {
			problems = append(problems, Problem{Message: fmt.Sprintf("%s no instalado: %s", c.Name, dest)})
			continue
		}
		if c.Kind == catalog.KindDir && !info.IsDir() {
			problems = append(problems, Problem{Message: fmt.Sprintf("%s: se esperaba un directorio en %s", c.Name, dest)})
			continue
		}
		if c.Kind != catalog.KindDir && info.IsDir() {
			problems = append(problems, Problem{Message: fmt.Sprintf("%s: se esperaba un archivo en %s", c.Name, dest)})
			continue
		}
		// Integridad por contenido (sha256), no solo conteo, por TRES
		// conjuntos (DirDiff): los archivos que PerfeckCode instaló y
		// faltan o cambiaron son un fallo con el mensaje de hoy; los
		// archivos extra del usuario dentro del dir gestionado NO son
		// corrupción — un install los mueve al respaldo y doctor los
		// avisa nombrándolos, sin declarar roja la instalación.
		if c.Kind == catalog.KindDir {
			faltan, cambiados, extra, derr := installer.DirDiff(fsys, c, dest)
			if derr != nil {
				// Sin lectura no hay comparación: mismo hallazgo que hoy
				// con ComponentEqual falso (p. ej. destino ilegible).
				problems = append(problems, Problem{Message: fmt.Sprintf("%s: el contenido instalado no coincide con el embed (bytes o archivos extra)", c.Name)})
				continue
			}
			if len(faltan) > 0 || len(cambiados) > 0 {
				problems = append(problems, Problem{Message: fmt.Sprintf("%s: el contenido instalado no coincide con el embed (bytes o archivos extra)", c.Name)})
			}
			if len(extra) > 0 {
				problems = append(problems, Problem{Warning: true, Message: fmt.Sprintf(
					"%s: %d archivo(s) extra dentro de %s que PerfeckCode no instala (propios del usuario, no son corrupción); si reinstala, install los respalda en <destino>.backup-<fecha> antes de reemplazar el dir: %s",
					c.Name, len(extra), dest, strings.Join(extra, ", "))})
			}
			continue
		}
		if !installer.ComponentEqual(fsys, c, dest) {
			problems = append(problems, Problem{Message: fmt.Sprintf("%s: el contenido instalado no coincide con el embed (bytes o archivos extra)", c.Name)})
		}
	}
	return problems
}

// verifySettings revisa el settings.json instalado (T26): JSON válido y,
// si declara hooks, que cada comando apunte a un archivo existente (con
// la ruta exacta en el hallazgo) y que el wiring coincida con la
// plantilla RENDERIZADA (nunca la cruda: un install correcto debe
// verificar verde). Un settings sin hooks es aviso, no fallo: el
// settings es del usuario (nunca se sobrescribe).
func verifySettings(fsys fs.FS, c catalog.Component, dest, home string, opts installer.Options) []Problem {
	if c.Source != "settings.template.json" {
		// Los otros KindSettings (config.toml, mcp_config.json) son
		// create-only sin hooks: la revisión JSON/hooks es solo de Claude.
		return nil
	}
	if _, err := os.Stat(dest); err != nil {
		if os.IsNotExist(err) {
			return nil // create-only: sin settings.json no hay wiring que revisar
		}
		return []Problem{{Message: fmt.Sprintf("%s: no se pudo leer %s: %v", c.Name, dest, err)}}
	}
	disk, err := os.ReadFile(dest)
	if err != nil {
		return []Problem{{Message: fmt.Sprintf("%s: no se pudo leer %s: %v", c.Name, dest, err)}}
	}
	var parsed map[string]any
	if err := json.Unmarshal(disk, &parsed); err != nil {
		return []Problem{{Message: fmt.Sprintf("%s no es JSON válido: %v", dest, err)}}
	}
	declarados := hookCommands(parsed["hooks"])
	if len(declarados) == 0 {
		return []Problem{{
			Message: "hooks: settings.json existe pero no declara hooks; los hooks instalados no se ejecutan (añádalos con 'perfeckcode install --merge-hooks', que no toca sus entradas)",
			Warning: true,
		}}
	}
	var problems []Problem
	// (a) todo hook referenciado debe existir en disco. Los comandos que
	// van por el despachador (T4) declaran el hook por NOMBRE CORTO detrás
	// de run-hook.cmd (con el intérprete opcional de por medio): se
	// resuelve contra el dir hooks hermano del despachador, igual que lo
	// hace el propio run-hook.cmd. Los demás comandos (propios del
	// usuario) siguen revisando tokens .sh/.py directos. T28: los
	// colgantes se acumulan en UNA lista propia, separada de los hooks
	// de PerfeckCode faltantes, para que el usuario pueda actuar sobre
	// cada lista por separado (incluye entradas de otra herramienta).
	var colgantes []string
	for event, cmds := range declarados {
		for _, cmd := range cmds {
			ruta, despachado := hookRutaDeComando(cmd)
			if despachado {
				if ruta == "" {
					problems = append(problems, Problem{Message: fmt.Sprintf(
						"hooks: el comando de %s va por run-hook.cmd pero no declara un script .sh o .py: %s", event, cmd)})
					continue
				}
				if _, err := os.Stat(ruta); err != nil {
					colgantes = append(colgantes, fmt.Sprintf("%s → %s", event, filepath.ToSlash(ruta)))
				}
				continue
			}
			for _, tok := range strings.Fields(cmd) {
				if !strings.HasSuffix(tok, ".sh") && !strings.HasSuffix(tok, ".py") {
					continue
				}
				if _, err := os.Stat(tok); err != nil {
					colgantes = append(colgantes, fmt.Sprintf("%s → %s", event, tok))
				}
			}
		}
	}
	if len(colgantes) > 0 {
		problems = append(problems, Problem{Message: fmt.Sprintf(
			"hooks: settings.json referencia %d script(s) que NO existen (de otra herramienta o borrados): %s",
			len(colgantes), strings.Join(colgantes, "; "))})
	}
	// (b) wiring contra la plantilla renderizada: todo hook que la
	// plantilla declara debe seguir cableado (hooks extra del usuario no
	// molestan; hooks de PerfeckCode quitados sí), con la degradación
	// T28: un hook omitido por falta de Python es aviso con remediación,
	// nunca un fallo.
	rendered, omitidos, err := installer.RenderSettings(fsys, c, home, opts.ProbePython())
	if err != nil {
		return append(problems, Problem{Message: fmt.Sprintf("%s: no se pudo renderizar la plantilla: %v", c.Name, err)})
	}
	if len(omitidos) > 0 {
		problems = append(problems, Problem{Message: fmt.Sprintf(
			"hooks: se omitió %s del wiring porque falta un intérprete Python (python3, python o py en PATH); para habilitarlo instale Python, borre settings.json y vuelva a ejecutar install (settings.json es create-only: nunca se sobrescribe)",
			strings.Join(omitidos, ", ")), Warning: true})
	}
	// Hooks de la plantilla que dependen de Python (render forzado sin
	// intérprete, T28): si el settings instalado no los tiene pero ahora
	// hay Python disponible, es aviso con la remediación exacta, no
	// fallo: el settings es create-only y pudo haberse generado en una
	// máquina sin Python.
	_, dependenDePython, err := installer.RenderSettings(fsys, c, home, func() (string, error) {
		return "", fmt.Errorf("probe sin intérprete (degradación T28)")
	})
	if err != nil {
		return append(problems, Problem{Message: fmt.Sprintf("%s: no se pudo renderizar la plantilla degradada: %v", c.Name, err)})
	}
	python := map[string]bool{}
	for _, nombre := range dependenDePython {
		python[nombre] = true
	}
	var rparsed map[string]any
	if err := json.Unmarshal(rendered, &rparsed); err != nil {
		return append(problems, Problem{Message: fmt.Sprintf("%s: la plantilla no es JSON válido: %v", c.Name, err)})
	}
	// T28: los hooks de PerfeckCode faltantes van en UNA lista propia,
	// separada de los colgantes de arriba, con la remediación exacta.
	var faltanNuestros []string
	for event, want := range hookCommands(rparsed["hooks"]) {
		for _, cmd := range want {
			if containsString(declarados[event], cmd) {
				continue
			}
			if nombre := installer.HookScriptName(cmd); python[nombre] {
				problems = append(problems, Problem{Message: fmt.Sprintf(
					"hooks: el wiring instalado no tiene %s y ya hay un intérprete Python disponible; para habilitarlo, borre settings.json y vuelva a ejecutar install (settings.json es create-only: nunca se sobrescribe), o use 'perfeckcode install --merge-hooks'", nombre), Warning: true})
				continue
			}
			faltanNuestros = append(faltanNuestros, fmt.Sprintf("%s → %s", event, cmd))
		}
	}
	if len(faltanNuestros) > 0 {
		problems = append(problems, Problem{Message: fmt.Sprintf(
			"hooks: faltan %d hook(s) de PerfeckCode en settings.json (añádalos con 'perfeckcode install --merge-hooks', que no toca sus entradas): %s",
			len(faltanNuestros), strings.Join(faltanNuestros, "; "))})
	}
	return problems
}

// hookRutaDeComando resuelve el hook que ejecuta un comando del
// despachador T4: "<claudeHome>/scripts/run-hook.cmd [palabras del
// intérprete] <script>.sh|.py [args...]". Un nombre corto (sin barras) se
// resuelve contra el dir hooks hermano del despachador, igual que lo hace
// run-hook.cmd. Devuelve la ruta resuelta ("" si el comando va por el
// despachador pero no declara script) y si el comando va por el
// despachador (su token ejecutable termina en run-hook.cmd).
func hookRutaDeComando(cmd string) (ruta string, despachado bool) {
	campos := strings.Fields(cmd)
	for i, tok := range campos {
		if !strings.HasSuffix(strings.ToLower(tok), "run-hook.cmd") {
			continue
		}
		for _, script := range campos[i+1:] {
			if strings.HasSuffix(script, ".sh") || strings.HasSuffix(script, ".py") {
				base := filepath.Dir(filepath.FromSlash(tok))
				return filepath.Join(base, "..", "hooks", filepath.FromSlash(script)), true
			}
		}
		return "", true
	}
	return "", false
}

// hookCommands extrae evento → comandos de un bloque hooks de settings
// (evento → [{matcher, hooks: [{type: "command", command: ...}]}]).
// Defensivo: un bloque con forma inesperada no aporta comandos.
func hookCommands(raw any) map[string][]string {
	out := map[string][]string{}
	m, ok := raw.(map[string]any)
	if !ok {
		return out
	}
	for event, entries := range m {
		list, ok := entries.([]any)
		if !ok {
			continue
		}
		for _, e := range list {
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
				if cmd, ok := hm["command"].(string); ok && cmd != "" {
					out[event] = append(out[event], cmd)
				}
			}
		}
	}
	return out
}

func containsString(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}
