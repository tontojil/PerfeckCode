# Arquitectura de PerfeckCode

PerfeckCode adopta la organización de gentle-ai (binario Go, assets embebidos, catálogo único, doctor/verify, contratos) conservando su contenido propio: dos perfiles de opencode (V1/V2), agentes y skills especializadas, OCR como primera pasada de revisión y reglas en español neutro.

## Mapa de componentes

```text
cmd/perfeckcode/main.go       Punto de entrada mínimo; fija Version (ldflags) y llama app.Run
internal/app                  Despacho: install | doctor | verify | uninstall | version
internal/assets               Única fuente instalable (go:embed)
  claude/                     agentes, comandos, hooks, rules, templates, output-styles, scripts
  opencode/v1/                perfil opencode actual (primario tonto-jil)
  opencode/v2/                perfil OpenCode 2.0 (primario perfeck) + tests bun no embebidos
  skills/                     base + contrib (contrato: contracts/manifest.json)
internal/catalog              Componentes (fuente embed → destino home) y ExpectedCounts
internal/installer            Copia con respaldo .backup-<fecha>; settings.json inmutable
internal/doctor               VerifyEmbed (conteos/archivos clave) y VerifyInstalled
internal/uninstall            Retiro reversible .uninstall-<fecha> o --delete; nunca settings.json
contracts/manifest.json       Contrato de conteos espejo de catalog.Expected (test en Go)
.goreleaser.yaml              Releases multiplataforma del binario
```

## Flujo de instalación

1. `perfeckcode install --version v1|v2` resuelve el plan desde `catalog.Plan`.
2. Cada destino existente se mueve primero a `<destino>.backup-<marca>` (nombre único si colisiona).
3. Se copia desde el embed; `.sh`/`.py`/`.cmd` quedan ejecutables.
4. `settings.json` solo se crea desde la plantilla si no existe (paridad con `install.ps1` original).
5. Destinos con padre simbólico se rechazan (misma protección que el migrador V2 en JS).

## Ciclo de vida de los hooks (Claude Code)

Los 6 hooks de `claude/hooks/` se instalan en `~/.claude/hooks/` y quedan ejecutables, pero solo corren si `settings.json` los declara: es la plantilla (`settings.template.json`) la que los cablea a sus eventos, y el instalador la renderiza al crear el settings (nunca lo sobrescribe si ya existe). Todos los comandos van por el despachador políglota `~/.claude/scripts/run-hook.cmd` (patrón MIT de obra/superpowers, T4): el hook se declara por nombre corto detrás de `run-hook.cmd` y el despachador lo resuelve contra el dir `hooks/` hermano del suyo. El archivo es un políglota cmd/bash: en Linux y macOS la línea de comandos del harness lo interpreta como script POSIX (proólogo `:;`) y ejecuta el hook con el mismo stdin/stdout/stderr y código de salida; en Windows corre la rama `cmd.exe`, que busca un bash real de Git for Windows (system-wide, per-user en `%LOCALAPPDATA%`, o en PATH vía `where.exe` excluyendo los shims de WSL de System32/Sysnative/WindowsApps) y ejecuta el hook con él. S10: si no hay shell o intérprete, el despachador avisa en stderr y sale con error (nunca exit 0 en silencio) — un guardia PreToolUse que no corre no es un guardia que pasa; un script inexistente falla alto con exit 127. Cada script declara su evento en su encabezado: `validate-safe-ops.sh` es PreToolUse con matcher `Bash` (bloquea comandos peligrosos antes de ejecutarlos, fail-closed), `secret-detect.sh` es UserPromptSubmit (detecta secrets en el prompt antes de enviarlo al modelo), `check-auto-save-stash.sh` y `handoff-session-start.py` son SessionStart (avisos de stashes e inyección de HANDOFF.md), y `handoff-stop.sh` y `stop-check-pending.sh` son Stop (recordatorio de handoff y cambios sin commitear). El hook Python lleva el intérprete DETRÁS del despachador (`run-hook.cmd {{PERFECKCODE_PYTHON}} handoff-session-start.py`): el despachador re-resuelve un `python3`/`python` suelto con el descubrimiento filtrado para no caer en el alias de Microsoft Store de Windows. El render sustituye `{{PERFECKCODE_CLAUDE_HOME}}` por el claude home real con barras forward (bash en Windows las acepta) y `{{PERFECKCODE_PYTHON}}` por el intérprete Python que resuelve el probe inyectable (`python3`, `python` o `py -3`); un placeholder sin resolver aborta el componente con error en vez de escribir un comando roto. `doctor --installed` cierra el ciclo: valida que el settings instalado sea JSON, que cada comando del despachador declare un script y que el hook resuelto exista (fallo con la ruta exacta) y que el wiring coincida con la plantilla renderizada; un settings sin hooks es aviso, no fallo, porque el archivo es del usuario.

## Lo que NO migra a Go (a propósito)

- `internal/assets/claude/scripts/install-opencode.mjs`: el migrador nativo V2 (traduce `opencode.jsonc` V1→V2, migra el primario `tonto-jil`→`perfeck`, rechaza symlinks y OpenCode V1) sigue en JS/bun porque reusa el contrato exacto ya testeado por `internal/assets/opencode/v2/tests/` (9 suites bun). `perfeckcode install --version v2` hace la copia cruda equivalente a `install.sh --v2`; para migración con traducción, el README del perfil V2 documenta el comando bun.
- `doctor.ps1`/`doctor.sh`: equivalentes sin binario de `perfeckcode doctor`, para quien no tiene Go ni el binario.

## Proveedores más allá de opencode/Claude: Codex y Antigravity

Mismas rutas reales que codifica gentle-ai en sus adapters, con capas propias de PerfeckCode encima:

- **Codex** (`~/.codex`, o `$CODEX_HOME`): `AGENTS.md` global (mayúsculas, lo exige el CLI), 34 agentes custom **TOML** generados desde los agentes fuente (`codex/tools/gen-agents.mjs`; `doctor` valida estructura y CI parsea), skills en `~/.codex/skills/` (mismo árbol `SKILL.md`) y `config.toml` con MCP context7 creado **solo si no existe** (KindSettings: jamás pisa tu config).
- **Antigravity/agy** (root compartido `~/.gemini/config` de CLI 1.4+ y desktop): 2 rules always-on partidas por tamaño (`perfeckcode-core` + `perfeckcode-delegacion`, adaptadas desde el `AGENTS.md` V2 con rutas/destinatario de este cliente), 34 agentes MD generados, skills y `mcp_config.json` (context7) solo si no existe.

Más allá de gentle-ai: un solo `perfeckcode install` deja los cuatro clientes (opencode V1/V2, Claude, Codex, Antigravity) con los mismos agentes y skills definidos en `contracts/manifest.json`, y `doctor --installed` verifica por hash los cuatro destinos, no solo conteos.

## Gobernanza y optimizaciones (de gentle-ai)

- Skills: `doctor` valida cada `SKILL.md` (frontmatter con `name` == carpeta —soporta block scalars YAML— y `description` no trivial) y que `skill-registry.md` liste todas las skills del embed. Es el equivalente al skillregistry de gentle-ai, sin tocar el contenido de las skills.
- Instalador: escritura atómica (temporal + rename, nunca destino truncado) y salto de componentes idénticos por hash sha256 (reinstalar sin cambios no crea respaldos).
- Contratos: `contracts/manifest.schema.json` fija las claves del manifiesto; un test de Go valida manifiesto contra schema, catálogo y embed.
- Repo: templates de issue/PR, `renovate.json`, workflow de release por tag `v*` (GoReleaser), `AI_POLICY.md` y ADRs en `docs/decisions/`. Actions fijadas a SHA completo con comentario de versión.

## Capas del repositorio (sin mezcla en la raíz)

Como gentle-ai, la raíz no contiene lógica de producto: solo entrada y meta. Las capas son:

| Capa | Dónde | Contenido |
|---|---|---|
| Producto instalable | `cmd/`, `internal/` (assets embebidos) | El binario `perfeckcode` y todo lo que instala |
| Agentes del repo | `AGENTS.md`, `CLAUDE.md` (raíz, descubribles por convención de las herramientas) | Índice de skills para trabajar en este repo e instrucciones globales del autor. No se instalan: no son producto |
| Gobernanza | `CONTRIBUTING.md`, `AI_POLICY.md`, `.github/`, `renovate.json`, `.goreleaser.yaml` | Cómo se propone, revisa y publica |
| Documentación | `docs/` | `FLUJO-TRABAJO.md`, `security_rules.md`, arquitectura, quickstart, uso previsto, `decisions/` (ADRs) |

Regla práctica: si un archivo describe cómo se trabaja *en* el repo, va a `docs/` o a gobernanza; si es lo que el binario *instala*, va a `internal/assets/`; si lo descubre la herramienta de agentes, queda en la raíz y se documenta aquí.

## Ramas

`main` = producción final (punto de restauración). `develop` = desarrollo; toda PR de feature va a `develop` y `main` solo recibe merges de release. Ver `docs/FLUJO-TRABAJO.md`.
