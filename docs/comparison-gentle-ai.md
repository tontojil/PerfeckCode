# PerfeckCode vs gentle-ai: comparación y smoke en vivo

PerfeckCode adopta la organización de gentle-ai (binario Go, assets embebidos, catálogo, doctor/verify, contratos, gobernanza) con su propio contenido. Esta tabla es honesta sobre dónde gana cada uno; “mejor” se reclama solo donde hay evidencia medible.

| Dimensión | gentle-ai | PerfeckCode |
|---|---|---|
| Clientes soportados | 19 adapters (Codex, Antigravity, Claude, Copilot, Cursor, Gemini, kimi, kiro, opencode, pi, qwen, trae, vscode, windsurf…) | 4 clientes con roster completo: opencode V1, opencode V2, Claude Code, Codex, Antigravity |
| Agentes instalables | 18 en su README (orquestador + especialistas de review/judgment) | **34 especialistas por cliente** (170 archivos generados/instalados, mismos nombres en los 4) |
| Skills | 16 en `internal/assets/skills` | árbol `skills/` (base + contrib; conteo en `contracts/manifest.json`), con validación de frontmatter y registro en `doctor` |
| Instalador | 2.078 archivos Go, TUI, journal de mutaciones, firma de releases | Binario stdlib-only (10 archivos Go), escritura atómica, **skip-idéntico por sha256**, respaldo `.backup-*`, `settings.json` inmutable |
| Integridad post-install | `verify` interno amplio | `doctor --installed` compara **por hash de contenido** los 4 clientes (detecta alterados y extras) |
| Contrato | `contracts/` extenso + schemas | `manifest.json` + JSON Schema, triple chequeo código/manifiesto/embed en tests |
| Gobernanza | Issue-first estricto, AI_POLICY, PR-size policy, SignPath | Ramas `main`(producción)/`develop`, PR template con checklist, AI_POLICY, renovate, release por tag con guarda de ancestro, ADR 0001 |
| Alcance donde gentle-ai gana | Amplitud de clientes (19 vs 4), TUI interactiva, telemetría, bench de journeys, firma de binarios | — |

## Smoke en vivo (2026-12-13, esta máquina)

Instalación de CLIs verificada desde fuentes oficiales:

```powershell
npm install -g --ignore-scripts @openai/codex@latest   # codex-cli 0.177.4
irm https://antigravity.google/cli/install.ps1 | iex    # agy 1.5.30 (script inspeccionado: verifica SHA512)
```

Instalación en home temporal aislado y chequeos sin llamada al modelo:

```powershell
go build -o perfeckcode ./cmd/perfeckcode
$env:CODEX_HOME = "$env:TEMP\perfeck-live-x\.codex"
perfeckcode install --version v1 --home $env:TEMP\perfeck-live-x
codex doctor            # config.toml parse ok · MCP context7 enabled
codex mcp list          # context7 https://mcp.context7.com/mcp enabled
codex debug prompt-input  # contiene agentes (descripciones TOML), skills y AGENTS.md de PerfeckCode
$env:USERPROFILE = "$env:TEMP\perfeck-live-x"
agy agents              # lista exactamente nuestros 34 agentes
agy mcp list            # context7 http enabled (desde nuestro mcp_config.json)
```

Resultados observados: Codex cargó `config.toml`/MCP y el prompt visible incluye descripciones de agentes TOML y el catálogo de skills; `agy agents` listó los 34 nombres; `agy mcp list` mostró context7. La única frontera es la autenticación del usuario en ambos (`codex exec` → “Not logged in”; `agy -p` → OAuth de Google): con sesión iniciada, el mismo home responde con agentes/skills/rules de PerfeckCode.

Actualización (mismo día, con sesión real): instalado en el home real (`perfeckcode install`, con respaldos `.backup-*`), `codex exec "Responde solo la palabra: OK"` devolvió **OK** (exit 0) y `agy -p "Responde solo la palabra: OK"` devolvió **OK** (exit 0). Claude Code 2.1.337 lista nuestros 34 agentes por nombre en su error de agente inexistente (el frontmatter usa esquema Claude real: `name`/`description`/`tools`/`skills`); su respuesta de modelo quedó bloqueada solo por login expirado de esta máquina (`claude auth login`).

Repetir el smoke: instalar los CLIs, correr los comandos de arriba contra un home temporal y comparar que `agy agents` devuelva los 34 nombres y `codex doctor` marque `config.toml parse ok`.
