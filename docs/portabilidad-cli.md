# Portabilidad de acciones: Claude Code, Codex, OpenCode y Antigravity

Las skills de PerfeckCode hablan en **acciones** ("despachar un subagente",
"editar archivo", "mantener la lista de tareas") y no en herramientas: eso es lo
que permite que el mismo cuerpo corra en los cuatro CLI que este repositorio
instala. Cada CLI resuelve cada accion con su propia herramienta o llamada.

Este documento mapea cada accion a la herramienta concreta de cada CLI. Las
tablas marcan con **no disponible** las celdas sin nombre verificado en las
fuentes auditadas de este repositorio; cubre dos casos: el CLI no ofrece la
accion en esas fuentes, o la fuente no nombra la herramienta concreta. En
ambos casos **no invente un nombre**: consulte la lista real de herramientas de
su sesion (obra/superpowers recomienda pedirle a la sesion: "lista los nombres
exactos de cada herramienta que puedes llamar, una por linea" y usar lo que
reporte).

Fuentes de las tablas: `obra/superpowers` (MIT), en particular las tablas de
mapeo por CLI de `skills/using-superpowers/references/` (`codex-tools.md`,
`antigravity-tools.md`, `claude-code-tools.md`) y `.opencode/INSTALL.md`; las
herramientas de OpenCode 2.x se contrastaron con `docs/opencode-agents.md` de
este repositorio (OpenCode 2.1.2) y `apply_patch` de Codex con
`openai/codex-security` (MIT).

## Despachar un subagente

| Caso | Claude Code | Codex CLI | OpenCode v1 | OpenCode v2 | Antigravity |
|---|---|---|---|---|---|
| Despachar con contexto limpio | herramienta `Agent` (el subagente arranca sin el historial de la sesion) | `spawn_agent` con `fork_turns: "none"` | `task` con `subagent_type: "general"` (o `"explore"`) | `subagent` con `agent: "general"` | `invoke_subagent` con un `TypeName` incorporado: `self` para trabajo de capacidad completa, `research` para solo lectura |
| Despachar con todo el historial | no disponible | `fork_turns: "all"` copia el transcript completo del padre al hijo | no disponible | no disponible | no disponible |
| Reanudar o mensajear un subagente vivo | no disponible | `followup_task` entrega el mensaje y dispara un turno; recarga transparente si el harness expulso al hijo | no disponible | `subagent` pasando `sessionID` para continuar un subagente previo | no disponible |
| Esperar resultados | la llamada a `Agent` devuelve el resultado cuando el subagente termina | `wait_agent` con `timeout_ms` de 300000-600000 ms; ver "Esperar en Codex" abajo | la llamada `task` devuelve el resultado al terminar | la llamada `subagent` devuelve el resultado al terminar | no disponible |
| Listar subagentes vivos | no disponible | `list_agents` | no disponible | no disponible | no disponible |
| Cerrar un subagente | no disponible | sin `close_agent` en V2: los hijos terminados se expulsan automaticos y dejarlos abiertos no cuesta nada (solo V1 tiene `close_agent`) | no disponible | no disponible | no disponible |
| Elegir el modelo del hijo | no disponible | siempre declare `model` **y** `reasoning_effort`; los forks `fork_turns: "all"` rechazan `model`, `reasoning_effort` y `agent_type` | hereda el modelo del padre salvo configuracion del usuario | hereda el modelo del padre salvo configuracion del usuario | no disponible |

### Esperar en Codex

`wait_agent` es una suscripcion a eventos, no un sondeo: una espera larga
despierta en cuanto el hijo produce actividad de mailbox, con la misma latencia
que una corta. Reglas:

- Mientras tenga trabajo local (actualizar el libro mayor, armar el paquete de
  revision, leer reportes), no espere: la respuesta final de un hijo terminado
  llega a su mailbox con su siguiente turno.
- Cuando este genuinamente ocioso con hijos en vuelo, espere en tramos
  acotados: `wait_agent` con `timeout_ms` de 300000-600000 (5-10 minutos).
  Tras cada tramo — despierto o por timeout — publique una linea de estado,
  corra `list_agents` y persiga a cualquier hijo que termino sin reportar.
- Nunca apile sondeos de menos de cinco minutos: no compran nada y cuestan una
  llamada y un re-billing de contexto por sondeo.

### Configuracion `[agents]` de Codex

Pida al humano un respaldo a nivel maquina en `~/.codex/config.toml`, para que
cualquier despacho que se escape enrute a un nivel deliberado en vez de heredar
el modelo mas caro de la sesion:

```toml
[agents]
default_subagent_model = "<un modelo de nivel medio de su allowlist de despacho>"
default_subagent_reasoning_effort = "medium"
```

Nunca copie un nombre de modelo desde una skill o una tabla a `spawn_agent`
sin verificarlo contra la allowlist de despacho actual: V2 solo acepta presets
capaces de V2 y falla de forma dura con el resto.

En Codex 0.145+, los archivos de rol bajo `~/.codex/agents/` se adhieren a
forks aislados via `agent_type`.

### Orquestacion anidada en Claude Code

Claude Code soporta subagentes anidados (tres capas bajo la conversacion
principal por defecto; `CLAUDE_CODE_MAX_SUBAGENT_SPAWN_DEPTH` lo ajusta). Solo
a pedido del humano — o cuando el modelo de la sesion es demasiado caro para
coordinar — despache UN subagente orquestador en un modelo de nivel medio con
la ruta del plan y la instruccion de ejecutar el ciclo completo de
`desarrollo-con-subagentes`. El mensaje final del orquestador debe llevar las
listas "Rulings que tome" y "Menores diferidos" textuales: esas listas son
como las decisiones llegan al humano. Solo para un plan completo; anidar el
despacho de una sola tarea no compra nada y agrega un asiento.

## Editar archivo

| Caso | Claude Code | Codex CLI | OpenCode v1 | OpenCode v2 | Antigravity |
|---|---|---|---|---|---|
| Crear o sobrescribir | `Write` | `apply_patch` | `write` (o `apply_patch` cuando el modelo lo expone) | `write` (o `patch`) | `write_to_file` |
| Edicion puntual | `Edit` | `apply_patch` | `edit` | `edit` (o `patch` con `patchText`) | `replace_file_content` / `multi_replace_file_content` |
| Borrar archivo | via `Bash` | no disponible | via `bash` | via `shell` | no disponible |

En OpenCode v2, `patch` es la via preferida cuando existe; `write` crea o
sobrescribe y `edit` hace cambios dirigidos como respaldo.

## Buscar en el repo

| Caso | Claude Code | Codex CLI | OpenCode v1 | OpenCode v2 | Antigravity |
|---|---|---|---|---|---|
| Buscar contenido de archivos | `Grep` | no disponible | `grep` | `grep` | no disponible |
| Buscar archivos por nombre | `Glob` | no disponible | `glob` | `glob` | no disponible |
| Leer un archivo | `Read` | no disponible | `read` | `read` | no disponible |

## Ejecutar comando

| Caso | Claude Code | Codex CLI | OpenCode v1 | OpenCode v2 | Antigravity |
|---|---|---|---|---|---|
| Comando de shell | `Bash` | no disponible | `bash` | `shell` (acepta `command`, `workdir`, `timeout`, `background`) | no disponible |

La deteccion de entorno (ver abajo) es git, no una herramienta del harness: los
mismos comandos valen en los cuatro CLI.

## Mantener la lista de tareas

| Caso | Claude Code | Codex CLI | OpenCode v1 | OpenCode v2 | Antigravity |
|---|---|---|---|---|---|
| Crear, marcar y actualizar tareas | la lista de tareas nativa (`todos`, vocabulario del harness de referencia) | no disponible | `todowrite` | `todowrite` solo si `experimental.todo` esta activo; si no, mantenga la lista en un archivo markdown | artefacto de tarea: `write_to_file` con `IsArtifact: true` y `ArtifactMetadata.ArtifactType: "task"`, editado con `replace_file_content` / `multi_replace_file_content` |

En Antigravity hay **una trampa documentada**: `manage_task` NO es la lista de
tareas — gestiona procesos de fondo (`list`/`kill`/`status`/`send_input`). Cuando
una skill pida "crear un todo", mantenga el artefacto de tarea, no `manage_task`.
Cree el artefacto al inicio de cualquier tarea multi-paso, marquelo cada paso
(`- [x]`) al completarlo y re-lealo antes de cada paso cuando la conversacion se
alarga.

## Producir artefacto

| Caso | Claude Code | Codex CLI | OpenCode v1 | OpenCode v2 | Antigravity |
|---|---|---|---|---|---|
| Reporte o diff a archivo | `Write` (o redireccion dentro de `Bash`) | `apply_patch`; en plugins con MCP de artefactos, la herramienta del plugin (ejemplo: `save_codex_security_artifact` / `read_codex_security_artifact` en codex-security) | `write` | `write` (o `patch`) | `write_to_file` con `IsArtifact: true` |

## Detectar si estoy en un worktree o en el checkout principal

Con comandos de git de solo lectura, antes de crear worktrees o cerrar ramas:

```bash
GIT_DIR=$(cd "$(git rev-parse --git-dir)" 2>/dev/null && pwd -P)
GIT_COMMON=$(cd "$(git rev-parse --git-common-dir)" 2>/dev/null && pwd -P)
BRANCH=$(git branch --show-current)
```

- `GIT_DIR != GIT_COMMON` → ya esta en un worktree enlazado (no cree otro).
- `BRANCH` vacio → HEAD desacoplado: no se puede ramificar/pushear/abrir PR
  desde el sandbox.

Notas de Codex: en Codex App, un `git worktree add` manual deja la tarea del App
atada al checkout padre (su vista de diff, rama y controles de PR siguen
mostrando el padre mientras sus comandos escriben en otro lado); busque en su
catalogo de herramientas nativas de worktree antes de decidir que no aplican, y
si igual recurre a `git worktree add`, aviselo al humano antes del primer
escritura. En Codex CLI, `create_worktree` tampoco mueve la tarea: corra todo
dentro del `workspaceRoot` que devuelve y pase `ref` cuando necesite una base
distinta a la rama default del remoto.

## Que instala PerfeckCode en cada CLI

El mismo contenido semantico (skills, agentes, reglas) aterriza en directorios
distintos por CLI, segun `internal/catalog/catalog.go`:

- **Claude Code** (`~/.claude`): `agents/`, `commands/`, `hooks/`,
  `output-styles/`, `rules/`, `templates/`, `scripts/`, `skills/` (base y
  `contrib`), `skill-registry.md` y `settings.json` (solo se crea si no existe).
- **Codex** (`~/.codex` o `CODEX_HOME`): `AGENTS.md`, `agents/` (agentes TOML),
  `skills/` (mismo arbol `SKILL.md`) y `config.toml` (solo se crea si no existe,
  para no pisar la configuracion MCP del usuario).
- **OpenCode** (directorio de configuracion; mismo destino en v1 y v2):
  `agents/`, `commands/`, `AGENTS.md` y `opencode.jsonc`; v2 ademas instala
  `cli.json`, `package.json`, `themes/` y `plugins/`.
- **Antigravity** (`--antigravity-dir`, `$ANTIGRAVITY_CONFIG_DIR`, el directorio
  legado `~/.gemini/antigravity-cli` si ya existe, o `~/.gemini/config`):
  `rules/` (always-on), `agents/` (MD), `skills/` y `mcp_config.json` (solo se
  crea si no existe).

## Fuente

Las tablas de mapeo accion-herramienta de este documento derivan de
[obra/superpowers](https://github.com/obra/superpowers) (MIT), archivos
`skills/using-superpowers/references/codex-tools.md`,
`skills/using-superpowers/references/antigravity-tools.md`,
`skills/using-superpowers/references/claude-code-tools.md` y
`.opencode/INSTALL.md`, adaptados al espanol y contrastados con el catalogo de
instalacion de este repositorio.
