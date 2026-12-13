// Genera los agentes de Codex (TOML) y Antigravity (MD) desde los agentes
// fuente de Claude (internal/assets/claude/agents/*.md).
//
// Uso: node internal/assets/codex/tools/gen-agents.mjs   (o bun run)
// No forma parte del embed: solo regenera internal/assets/codex/agents/*.toml
// e internal/assets/antigravity/agents/*.md. Correr tras editar un agente
// fuente; doctor valida conteos y formato en CI.
import { readdirSync, readFileSync, writeFileSync, mkdirSync } from "node:fs"
import { join, resolve, dirname } from "node:path"
import { fileURLToPath } from "node:url"

const here = dirname(fileURLToPath(import.meta.url))
const assets = resolve(here, "../..")
const sourceDir = join(assets, "claude/agents")
const codexOut = join(assets, "codex/agents")
const agyOut = join(assets, "antigravity/agents")
mkdirSync(codexOut, { recursive: true })
mkdirSync(agyOut, { recursive: true })

// Extrae description y cuerpo tras el frontmatter YAML.
function parseAgent(text) {
  const lines = text.replace(/\r\n/g, "\n").split("\n")
  if (lines[0]?.trim() !== "---") throw new Error("sin fence inicial")
  let end = -1
  let description = ""
  let capturing = false
  for (let i = 1; i < lines.length; i++) {
    if (lines[i].trim() === "---") { end = i; break }
    const m = /^([A-Za-z_-]+):\s*(.*)$/.exec(lines[i])
    if (m && !/^\s/.test(lines[i])) {
      capturing = m[1] === "description"
      if (capturing) description = m[2].trim().replace(/^["']|["']$/g, "")
      continue
    }
    if (capturing && /^\s+/.test(lines[i])) description += " " + lines[i].trim()
  }
  if (end < 0) throw new Error("sin fence de cierre")
  return { description: description.trim(), body: lines.slice(end + 1).join("\n").trim() }
}

function tomlBasic(s) {
  return '"' + s.replace(/\\/g, "\\\\").replace(/"/g, '\\"') + '"'
}

let n = 0
for (const file of readdirSync(sourceDir).filter((f) => f.endsWith(".md")).sort()) {
  const name = file.replace(/\.md$/, "")
  const { description, body } = parseAgent(readFileSync(join(sourceDir, file), "utf8"))
  if (!description) throw new Error(`${file}: sin description`)
  if (body.includes("'''")) throw new Error(`${file}: cuerpo contiene ''' (terminaría el literal TOML)`)
  // Codex: agente custom TOML en ~/.codex/agents/<nombre>.toml.
  // developer_instructions como literal multilínea (sin escapes).
  const toml = `# Agente ${name} de PerfeckCode para Codex. Generado por tools/gen-agents.mjs desde claude/agents/${file}; no editar a mano.
name = ${tomlBasic(name)}
description = ${tomlBasic(description)}
developer_instructions = '''
${body}
'''
`
  writeFileSync(join(codexOut, `${name}.toml`), toml)
  // Antigravity: agente MD en ~/.gemini/config/agents/<nombre>.md (frontmatter name/description).
  const md = `---
name: ${name}
description: ${description}
---

${body}
`
  writeFileSync(join(agyOut, `${name}.md`), md)
  n++
}
console.log(`generados ${n} agentes Codex (TOML) y ${n} de Antigravity (MD)`)
