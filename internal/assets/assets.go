// Paquete assets: única fuente de verdad instalable de PerfeckCode.
//
// Todo lo que el instalador copia al home del usuario vive bajo
// internal/assets/ y se embebe en el binario con go:embed, igual que
// gentle-ai. El árbol opencode/v2/tests/ y bun.lock quedan fuera a
// propósito: son tests de bun, no assets instalables.
package assets

import "embed"

//go:embed all:claude all:skills all:opencode/v1
//go:embed all:opencode/v2/agents all:opencode/v2/commands all:opencode/v2/plugins all:opencode/v2/themes
//go:embed opencode/v2/AGENTS.md opencode/v2/opencode.jsonc opencode/v2/cli.json opencode/v2/package.json
//go:embed all:codex/agents all:antigravity/agents all:antigravity/rules
//go:embed codex/AGENTS.md codex/config.toml antigravity/mcp_config.json
//go:embed skill-registry.md settings.template.json
var FS embed.FS
