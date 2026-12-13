---
# Estandarización de PerfeckCode a partir de 16 repos de referencia

Traer a PerfeckCode lo que valga la pena de 16 proyectos de referencia y dejar skills, configuraciones, estilos de UI y contratos estandarizados y verificados para los 4 CLI soportados (Claude Code, Codex CLI, OpenCode v1/v2, Antigravity).

## Specs

S1. El usuario pide, textual: "quiero que PerfeckCode quede funcionando mejor que todos estos proyectos de ejesmplo y tambien que quede mejor optimizado y configurado".

S2. El usuario pide, textual: "revices todos estos proyectos con cuidado y que trtaigas todos los cambios yu cosas que valgan la pena y que quede bien estandarizado perfectcode quieuro que traigas skills, configuraciones, estilos de ui, etc".

S3. El usuario pide, textual: "revisa todo de los repos clonalos realiza una 100 pasadas y dejame perfeckcode perfecto y bien optimizadao para todos los cli de ia que tengo y todas las cosas". Los repos exactos están en L1.

S4. Solo se integra lo que tenga beneficio verificable para PerfeckCode (skill, agente, comando, regla, hook, tema, contrato o lógica de instalador). Lo descartado se registra en el Log con su razón; no se integra código de aplicación que necesite servicios, daemons o builds ajenos a Go.

S5. Todo contenido de terceros conserva atribución y licencia. MIT y Apache-2.0 permiten copiar o adaptar citando origen y licencia en el propio asset. Repos sin LICENSE (Agent-Field/pr-af) solo admiten inspiración de diseño, nunca copia literal de texto.

S6. Ningún asset instalado puede referenciar archivos que no se envían: todo enlace a `references/...` o `scripts/...` dentro de un SKILL.md, agente, comando o regla debe existir en el árbol embebido, o el enlace se elimina.

S7. Toda unidad deja el contrato de conteos coherente: `contracts/manifest.json` == `catalog.Expected` == conteos reales del embed, y `go test ./...` en verde.

S8. "100 pasadas" se interpreta como rondas sucesivas de revisión hasta que dos rondas consecutivas no encuentren defectos nuevos; no se declara un número literal de pasadas.

S9. Los 4 CLI deben recibir el mismo contenido semántico: un agente o skill nuevo existe para Claude, Codex, OpenCode v1, OpenCode v2 y Antigravity, o se documenta por qué no aplica a alguno.

S10. Un hook o script instalado no puede fallar abierto (fail-open) ni depender de una herramienta externa opcional para su verificación de seguridad; si falta la herramienta, debe negar o avisar explícitamente.

## Tasks

T1 — S1,S4 — Documento ODD y `.refs/` fuera del control de versiones. (esta unidad)
T2 — S6 — Restaurar `internal/assets/skills/compliance-cl/references/build/` (4 recetas que los SKILL.md citan y hoy no existen); origen MIT `Lelemon-studio/compliance-cl`.
T3 — S10 — Hook `validate-safe-ops.sh`: dejar de depender de `jq` para fallar cerrado y bloquear `--no-verify`, `--no-gpg-sign` y `commit -n`; probar los tres casos.
T4 — S10 — Hooks multiplataforma: despachador políglota cmd/bash para que los hooks funcionen en Windows sin Bash en PATH (patrón `obra/superpowers`).
T5 — S9 — Puerta de drift de agentes: comparar cuerpos de `antigravity/agents`, `opencode/v1|v2/agents` y `codex/agents` contra `claude/agents` en `doctor` y en CI, para que `gen-agents.mjs` no diverga en silencio.
T6 — S9 — Límites por harness: tabla de topes reales (cuerpo de skill 8 KiB y `AGENTS.md` 32 KiB en Codex) aplicada como test de CI, para no truncar en silencio.
T7 — S9 — Antigravity: respetar `ANTIGRAVITY_CONFIG_DIR`, migrar el directorio legado y rechazar sobrescribir entradas no propias.
T8 — S1 — Endurecer instalador: rechazo de symlink en el destino, rechazo de merge sobre TOML inline/dotted en `codex/config.toml`, y manifiesto de propiedad (SHA-256) para desinstalar solo lo que se escribió.
T9 — S1 — Retención de respaldos: `.backup-*` y `.uninstall-*` con límite, rotación y comando de poda; hoy se acumulan sin fin.
T10 — S1 — Estado de instalación: registrar qué se instaló, con qué flags y cómo revertir, para reanudar una instalación interrumpida y para que `uninstall` no dependa de repetir los mismos flags.
T11 — S1 — MCP en configuración existente: fusionar servidores MCP en `~/.claude.json`, `.mcp.json` y `config.toml` en vez de crear solo si no existe; requiere dependencias TOML/YAML declaradas en `go.mod`.
T12 — S1 — Windows: reintento ante `ERROR_SHARING_VIOLATION`/`ERROR_LOCK_VIOLATION`/`ERROR_ACCESS_DENIED` y comillas de shell correctas en los comandos que el binario sugiere.
T13 — S1 — Manifiestos de plugin de la raíz (`.claude-plugin/`, `.codex-plugin/`, `.antigravity-plugin/`) embebidos e instalables; hoy existen pero ninguna unidad del catálogo los envía.
T14 — S2 — Reglas con mitad ejecutable: bloque `check` (tipo `lint` con regex y `scope`, o tipo `model` con criterios y ejemplos) en `claude/rules/`, validado en CI; formato de `coldteadotai/pr-lens`.
T15 — S2 — Esquema JSON único de hallazgo (`codeEvidence[].role`, `rootCause.evidenceRefs`, `severity`, `remediationTests`) y rúbrica de severidad por conjunción Acceso+Impacto+Evidencia; origen `openai/codex-security`.
T16 — S2 — Merge-gate y scoring determinista: pesos, multiplicadores, umbrales por severidad, normalización de alias y deduplicación, como skill y helper Go; origen `Agent-Field/pr-af` (solo inspiración, sin LICENSE).
T17 — S2 — Evals de enrutamiento de skills: formato `{id, prompt, expected_skill, should_trigger}` aplicado a las 127 skills; formato de `AgriciDaniel/claude-ads` `evals/`.
T18 — S2 — Catálogo de tokens semánticos de `iOfficeAI/AionUi` aplicado a `opencode/v2/themes/perfeckcode.json` y documentado como contrato de tema.
T19 — S2 — `diagram-design`: presets de paleta con contraste WCAG y patrones semánticos de comportamiento; origen `cathrynlavery/diagram-design`.
T20 — S2 — Plantillas de `open-gsd/gsd-core`: informe de ambigüedad con umbral, `STATE.md`, `continue-here.md`, mapa de verificación por tarea y `must_haves` (goal-backward).
T21 — S2 — Skills nuevas `test-value` y `simplify-codebase` desde `tt-a1i/archify` `.agents/skills/` (MIT), adaptadas al español y al registro.
T22 — S2 — `anuncios-pagos`: referencias por plataforma y regla de frescura de fuentes ("sin fuente no hay afirmación"); origen `AgriciDaniel/claude-ads`.
T23 — S9 — Capa de portabilidad: documento de mapeo acción→herramienta por CLI (`obra/superpowers` references) y skill de ejecución con subagentes (implementador + revisor por tarea).
T24 — S1 — Ratchets de calidad en CI: presupuesto de tamaño y layout de skills, shell-lint de hooks y verificación de que ningún asset cita rutas inexistentes (S6 automatizado).
T25 — S1 — Documentación: actualizar `README.md`, `docs/architecture.md`, `docs/comparison-gentle-ai.md` y `docs/references.md` con todo lo integrado y su procedencia.
T26 — S1 — Wiring de hooks: settings.template.json declara los 6 hooks con la ruta real resuelta por el instalador, doctor verifica que cada comando apunte a un archivo existente y avisa si el settings instalado no tiene hooks.
T27 — S9 — doctor comparte la resolución de Antigravity con install/uninstall (--antigravity-dir), cerrando la limitación conocida de T7.

## Log

L1. Pedido del usuario, textual: ya mira quiero que PerfeckCode quede funcionando mejor que todos estos proyectos de ejesmplo y tambien que quede mejor optimizado y configurado entonces la idea es que revices todos estos proyectos con cuidado y que trtaigas todos los cambios yu cosas que valgan la pena y que quede bien estandarizado perfectcode quieuro que traigas skills, configuraciones, estilos de ui, etc revisa todo de los repos clonalos realiza una 100 pasadas y dejame perfeckcode perfecto y bien optimizadao para todos los cli de ia que tengo y todas las cosas. "https://github.com/moorcheh-ai/memanto", "https://github.com/Agent-Field/pr-af", "https://github.com/openai/codex-security", "https://github.com/microsoft/tgrep", "https://github.com/cathrynlavery/diagram-design", "https://github.com/coldteadotai/pr-lens", "https://github.com/tt-a1i/archify", "https://github.com/AgriciDaniel/claude-ads", "https://github.com/ForeactLabs/OpenExecutive", "https://github.com/Lelemon-studio/compliance-cl", "https://github.com/moorcheh-ai/memanto", "https://github.com/coldteadotai/pr-lens", "https://github.com/open-gsd/gsd-core", "https://github.com/Agent-Field/pr-af", "https://github.com/iOfficeAI/AionUi", "https://github.com/obra/superpowers", "https://github.com/wshobson/agents", "https://github.com/SuperClaude-Org/SuperClaude_Framework", "https://github.com/Gentleman-Programming/gentle-ai"

L2. Decisión: los 16 repos (19 URLs, 3 repetidas) se clonan en `.refs/` como material de auditoría local, fuera del control de versiones, y se borran al cerrar la feature.

L3. Licencias auditadas: MIT (claude-ads, compliance-cl, SuperClaude_Framework, diagram-design, pr-lens, tgrep, superpowers, gsd-core, wshobson/agents, gentle-ai), Apache-2.0 (AionUi, memanto, codex-security, archify, OpenExecutive), sin LICENSE (pr-af, solo inspiración).

L4. Evidencia: `internal/assets/skills/compliance-cl/SKILL.md:90,92,118,120` y `README.md:48` citan `references/build/`, y ese directorio no existe en el árbol embebido (T2).

L5. Evidencia: los cuerpos de agente se duplican en 5 árboles (`claude/agents`, `opencode/v1/agents`, `opencode/v2/agents`, `antigravity/agents`, `codex/agents`) y ni `doctor` ni `.github/workflows/ci.yml` comparan contenido entre ellos, solo claves y conteos (T5).

L6. Evidencia: `installer.go` no tiene lock ni registro de estado, `KindSettings` nunca se fusiona, `UninstallPlan` deja `.backup-*`/`.uninstall-*` sin poda, y `TestManifestSchema` no ejecuta el JSON Schema real (T8, T9, T10, T11).

L7. Evidencia: los manifiestos de plugin de la raíz (`.claude-plugin/`, `.codex-plugin/`, `.antigravity-plugin/`) no los embebe ni los instala ningún `catalog.Component` (T13).

L8. Evidencia: `claude/hooks/validate-safe-ops.sh` falla abierto cuando falta `jq` y no cubre `--no-verify`; los hooks son `.sh`/`.py` sin despacho para Windows (T3, T4).

L9. Evidencia: `catalog.go` codifica el destino de Antigravity como ruta fija `.gemini/config` sin `ANTIGRAVITY_CONFIG_DIR` ni migración del directorio legado (T7).

L10. Descartado por no ser transferible: servicios y daemons (`tt-a1i/archify` renderer, `microsoft/tgrep` daemon Rust, `iOfficeAI/AionUi` app de escritorio, `moorcheh-ai/memanto` API hospedada, `wshobson/agents` runners Python, `SuperClaude` CLI PyPI, `superpowers` index.js). De estos se toma solo texto, formato o algoritmo.
L11. Corte de slice: la entrega de esta feature va en slices revisables contra `develop` (PR a `develop`, no a `main`); la medición contra `origin/main` incluye el trabajo ya mergeado de PR #8 y no cuenta como slice de esta feature.
L12. Evidencia: .gitignore tenía build/ sin anclar (línea 28), por eso el directorio references/build/ de compliance-cl nunca se versionó; se resolvió con una negación puntual y la verificación de rutas citadas queda automatizada en T24.
L13. Evidencia: los 6 hooks de claude/hooks/ se instalan pero settings.template.json no declaraba bloque hooks, así que nunca se ejecutaban; el wiring y la sustitución de rutas se resuelven en T26.
L14. Corte de slice: la medición del orquestador contra origin/main incluye el trabajo ya mergeado de PR #8; el corte real de esta feature es contra origin/develop y cada unidad entra como commit propio revisable.
T28 — S1 — Si falta el intérprete de Python, el install degrada solo los hooks que lo necesitan con aviso y exit 0, en vez de abortar; doctor avisa en lugar de fallar y explica la remediación (settings.json es create-only).
T29 — S1,S7 — Matriz de CI en los tres SO que el instalador soporta (ubuntu-latest, windows-latest, macos-latest): el binario compila, pasa tests, ejecuta los hooks y aprueba doctor en cada uno.
T30 — S1 — Instaladores de release `install.sh`/`install.ps1`: descarga del asset del release, verificación SHA-256 contra `checksums.txt` antes de extraer, destinos por defecto `~/.local/bin` / `%LOCALAPPDATA%\PerfeckCode\bin`, `--from-source`, `--dry-run` y pruebas de resolución de plataforma en `scripts/test-installers.sh`.
T31 — S1 — Plantilla de fórmula Homebrew (`packaging/homebrew/perfeckcode.rb`, con procedimiento de relleno y de tap en su README) y puerta de release en `release.yml`: el tag debe estar contenido en `main` y `goreleaser check` debe pasar antes de publicar.
T32 — S1 — `perfeckcode upgrade`: actualización del binario en marcha; SHA-256 antes de extraer nada, reemplazo atómico, copia previa `<exe>.previous-<versión>` con retención de 5, y degradación honesta (sin falso éxito) cuando el ejecutable pertenece a un gestor de paquetes.
T33 — S2,S4,S5 — Evaluación honesta de herramientas de terceros en `docs/evaluacion-herramientas.md` (Ponytail, Elephant-Goldfish Model, Caveman): qué se integró, qué se rechazó y por qué; las cifras publicadas por terceros quedan marcadas "no verificado en este repositorio".
T34 — S2,S4 — Integración del minimalismo: la escalera de Ponytail como contenido propio (`internal/assets/skills/minimalismo/`, `internal/assets/claude/rules/common/minimalismo.md` y secciones de escalera en los 4 AGENTS/regla core), con `NOTICE.md` de origen.
T35 — S2,S4 — Revisión a ojos frescos (método EGM) en `internal/assets/skills/desarrollo-con-subagentes/`: el revisor ve solo lo escrito, nunca la conversación que produjo el plan, con el límite declarado de que una revisión es retroalimentación, no prueba.
T36 — S1 — doctor con alcance por estado: `doctor --installed` verifica solo el perfil y los destinos que `install` registró en `<home>/.perfeckcode/state.json`; sin estado legible, verifica el catálogo completo del perfil con un aviso que nombra la causa.
T37 — S10 — Rutas absolutas de hooks: el settings generado renderiza cada comando con la ruta real resuelta por el instalador y doctor verifica que cada hook resuelto apunte a un archivo existente.
T38 — S1 — `install --merge-hooks`: fusión opt-in de los 6 hooks en un `settings.json` existente (respaldo previo, solo añade lo que falta, idempotente, aborta sin cambiar nada si el JSON no parsea).
T39 — S1 — Aviso de archivos no propios: antes de reemplazar un directorio administrado, install nombra los archivos extra que PerfeckCode no escribió y el respaldo que los preserva (DirDiff: faltantes, cambiados y extra sin dueño).
T40 — S1 — Defecto de la corrida en máquina real: install reemplazó `~/.claude/hooks` y dejó caer nueve scripts del usuario que settings.json seguía referenciando; se reparó desde el respaldo `.backup-*` y la prevención quedó en T39.
T41 — S10 — Defectos del smoke test en la misma máquina real: doctor exigía componentes fuera del alcance instalado (T36) y las rutas de hooks quedaban relativas en el settings (T37); corregidos juntos.

L15. Evidencia de la instalación en máquina real: 11 respaldos creados, 107 skills base + 24 contrib = 131 en total (108 directorios bajo `skills/`, con contrib incluida como contenedor), perfil v2 y 19 rutas registradas en `<home>/.perfeckcode/state.json`.
L16. Regresión encontrada al instalar en máquina real: install reemplazó `~/.claude/hooks` y dejó caer nueve scripts del usuario que settings.json seguía referenciando; doctor llegó a llamar "corrupción" a esos archivos restaurados. Se reparó desde el respaldo `.backup-*` y la prevención quedó en T39.
L17. Defectos que encontró el smoke test en la misma máquina: doctor verificaba más de lo que el install había registrado (T36) y las rutas de hooks quedaban relativas en el settings (T37); ambos se corrigieron en la misma unidad.
L18. Decisión: se integran Ponytail y EGM como assets estáticos con `NOTICE.md` y origen declarado; Caveman se documenta sin instalarlo; nunca se habilita por defecto un proxy de tráfico ni telemetría (ver `docs/evaluacion-herramientas.md`).
