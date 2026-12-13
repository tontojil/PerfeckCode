// Paquete catalog: catálogo declarativo de componentes instalables.
//
// Cada componente mapea una ruta dentro del embed.FS (assets) a una ruta
// destino relativa a la raíz de su Route (home, dir de opencode, dir de
// Codex o dir de Antigravity). Es la única lista que instalador, doctor
// y uninstall comparten: si un componente no está aquí, no se instala ni
// se desinstala.
package catalog

import "fmt"

// Kind describe cómo se trata un componente al instalarlo.
type Kind string

const (
	KindDir      Kind = "dir"      // directorio completo
	KindFile     Kind = "file"     // archivo único, siempre con respaldo
	KindSettings Kind = "settings" // solo se crea si el destino no existe
)

// Route es la raíz bajo la que se resuelve Target. Va explícita en cada
// componente: no hay booleanos implícitos ni Route vacía (el test de
// rutas del instalador rechaza un Component sin Route).
type Route string

const (
	RouteHome        Route = "home"        // bajo el home (~/.claude, ...)
	RouteOpenCode    Route = "opencode"    // bajo el dir de configuración de opencode
	RouteCodex       Route = "codex"       // bajo el dir de Codex (~/.codex o CODEX_HOME)
	RouteAntigravity Route = "antigravity" // bajo el dir de Antigravity: --antigravity-dir, $ANTIGRAVITY_CONFIG_DIR, el dir legado ~/.gemini/antigravity-cli si ya existe, o ~/.gemini/config
)

// Componente es una unidad instalable.
type Component struct {
	Name     string
	Source   string   // ruta en el embed.FS (con / como separador)
	Target   string   // ruta destino relativa a la raíz de Route
	Kind     Kind     //
	Versions []string // "v1", "v2" o "all"
	Route    Route    // raíz bajo la que se resuelve Target
}

// opencodeComponents lista los perfiles V1 y V2. V2 suma cli.json,
// package.json, themes/ y plugins/ sobre la misma base.
func opencodeComponents() []Component {
	base := func(version, prefix string) []Component {
		return []Component{
			{Name: "opencode-" + version + "-agents", Source: prefix + "/agents", Target: "agents", Kind: KindDir, Versions: []string{version}, Route: RouteOpenCode},
			{Name: "opencode-" + version + "-commands", Source: prefix + "/commands", Target: "commands", Kind: KindDir, Versions: []string{version}, Route: RouteOpenCode},
			{Name: "opencode-" + version + "-agents-md", Source: prefix + "/AGENTS.md", Target: "AGENTS.md", Kind: KindFile, Versions: []string{version}, Route: RouteOpenCode},
			{Name: "opencode-" + version + "-config", Source: prefix + "/opencode.jsonc", Target: "opencode.jsonc", Kind: KindFile, Versions: []string{version}, Route: RouteOpenCode},
		}
	}
	v2extra := []Component{
		{Name: "opencode-v2-cli", Source: "opencode/v2/cli.json", Target: "cli.json", Kind: KindFile, Versions: []string{"v2"}, Route: RouteOpenCode},
		{Name: "opencode-v2-package", Source: "opencode/v2/package.json", Target: "package.json", Kind: KindFile, Versions: []string{"v2"}, Route: RouteOpenCode},
		{Name: "opencode-v2-themes", Source: "opencode/v2/themes", Target: "themes", Kind: KindDir, Versions: []string{"v2"}, Route: RouteOpenCode},
		{Name: "opencode-v2-plugins", Source: "opencode/v2/plugins", Target: "plugins", Kind: KindDir, Versions: []string{"v2"}, Route: RouteOpenCode},
	}
	return append(base("v1", "opencode/v1"), append(base("v2", "opencode/v2"), v2extra...)...)
}

// claudeComponents lista lo que va a ~/.claude, igual que install.ps1.
func claudeComponents() []Component {
	dir := func(name, source, target string) Component {
		return Component{Name: name, Source: source, Target: target, Kind: KindDir, Versions: []string{"all"}, Route: RouteHome}
	}
	return []Component{
		dir("claude-agents", "claude/agents", ".claude/agents"),
		dir("claude-commands", "claude/commands", ".claude/commands"),
		dir("claude-hooks", "claude/hooks", ".claude/hooks"),
		dir("claude-output-styles", "claude/output-styles", ".claude/output-styles"),
		dir("claude-rules", "claude/rules", ".claude/rules"),
		dir("claude-templates", "claude/templates", ".claude/templates"),
		dir("claude-scripts", "claude/scripts", ".claude/scripts"),
		dir("skills", "skills", ".claude/skills"),
		{Name: "skill-registry", Source: "skill-registry.md", Target: ".claude/skill-registry.md", Kind: KindFile, Versions: []string{"all"}, Route: RouteHome},
		{Name: "claude-settings", Source: "settings.template.json", Target: ".claude/settings.json", Kind: KindSettings, Versions: []string{"all"}, Route: RouteHome},
	}
}

// codexComponents: Codex lee ~/.codex/AGENTS.md (mayúsculas), agentes
// custom TOML en ~/.codex/agents/ y skills en ~/.codex/skills/ (mismo
// árbol SKILL.md). config.toml va como KindSettings: solo se crea si
// no existe, para no pisar la configuración MCP del usuario.
func codexComponents() []Component {
	return []Component{
		{Name: "codex-agents-md", Source: "codex/AGENTS.md", Target: "AGENTS.md", Kind: KindFile, Versions: []string{"all"}, Route: RouteCodex},
		{Name: "codex-agents", Source: "codex/agents", Target: "agents", Kind: KindDir, Versions: []string{"all"}, Route: RouteCodex},
		{Name: "codex-skills", Source: "skills", Target: "skills", Kind: KindDir, Versions: []string{"all"}, Route: RouteCodex},
		{Name: "codex-config", Source: "codex/config.toml", Target: "config.toml", Kind: KindSettings, Versions: []string{"all"}, Route: RouteCodex},
	}
}

// antigravityComponents: agy (CLI 1.4+) y desktop comparten el dir de
// Antigravity (por defecto ~/.gemini/config): rules/ always-on, agents/
// MD, skills/ y mcp_config.json. Target va relativo a esa raíz (la
// resolución del dir vive en installer.ResolveAntigravityDir).
// mcp_config va KindSettings (solo si no existe).
func antigravityComponents() []Component {
	dir := func(name, source, target string) Component {
		return Component{Name: name, Source: source, Target: target, Kind: KindDir, Versions: []string{"all"}, Route: RouteAntigravity}
	}
	return []Component{
		dir("antigravity-rules", "antigravity/rules", "rules"),
		dir("antigravity-agents", "antigravity/agents", "agents"),
		dir("antigravity-skills", "skills", "skills"),
		{Name: "antigravity-mcp", Source: "antigravity/mcp_config.json", Target: "mcp_config.json", Kind: KindSettings, Versions: []string{"all"}, Route: RouteAntigravity},
	}
}

// All devuelve todos los componentes conocidos.
func All() []Component {
	out := opencodeComponents()
	out = append(out, claudeComponents()...)
	out = append(out, codexComponents()...)
	out = append(out, antigravityComponents()...)
	return out
}

// Plan devuelve los componentes a instalar para una versión ("v1" o "v2").
func Plan(version string) ([]Component, error) {
	if version != "v1" && version != "v2" {
		return nil, fmt.Errorf("versión no soportada: %s (use v1 o v2)", version)
	}
	var out []Component
	for _, c := range All() {
		for _, v := range c.Versions {
			if v == version || v == "all" {
				out = append(out, c)
				break
			}
		}
	}
	return out, nil
}

// UninstallPlan devuelve destinos únicos de desinstalación: los de opencode
// son los mismos en V1 y V2 (mismo directorio destino), así que se deduplican.
func UninstallPlan() []Component {
	seen := map[string]bool{}
	var out []Component
	for _, c := range All() {
		if c.Kind == KindSettings {
			continue // settings.json jamás se elimina
		}
		key := fmt.Sprintf("%s/%s", c.Route, c.Target)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, c)
	}
	return out
}

// ExpectedCounts es el contrato de conteos. contracts/manifest.json lo
// espeja para consumidores fuera de Go y catalog_test verifica que las
// tres fuentes (código, manifiesto, embed) coincidan.
type ExpectedCounts struct {
	AgentsV1          int `json:"agents_v1"`
	AgentsV2          int `json:"agents_v2"`
	AgentsClaude      int `json:"agents_claude"`
	AgentsCodex       int `json:"agents_codex"`
	AgentsAntigravity int `json:"agents_antigravity"`
	CommandsV1        int `json:"commands_v1"`
	CommandsV2        int `json:"commands_v2"`
	CommandsClaude    int `json:"commands_claude"`
	SkillsBase        int `json:"skills_base"`
	SkillsContrib     int `json:"skills_contrib"`
	Hooks             int `json:"hooks"`
	Templates         int `json:"templates"`
	RulesCommon       int `json:"rules_common"`
	RulesAntigravity  int `json:"rules_antigravity"`
}

// Expected es el conteo verificado del repositorio actual.
var Expected = ExpectedCounts{
	AgentsV1: 34, AgentsV2: 34, AgentsClaude: 34,
	AgentsCodex: 34, AgentsAntigravity: 34,
	CommandsV1: 6, CommandsV2: 6, CommandsClaude: 4,
	SkillsBase: 103, SkillsContrib: 24,
	Hooks: 6, Templates: 11, RulesCommon: 5, RulesAntigravity: 2,
}
