# Referencias externas: qué se tomó de cada proyecto

PerfeckCode se inspira en varios proyectos públicos. Esta tabla registra qué se extrajo de cada uno y dónde quedó aplicado, para que la influencia sea auditable y no copia suelta. Nada de este registro transfiere código: son patrones propios reescritos en el harness.

| Proyecto | Patrón extraído | Aplicado en PerfeckCode |
|---|---|---|
| Gentleman-Programming/gentle-ai | Binario Go, assets embebidos (`go:embed`), catálogo, doctor/verify, contratos, gobernanza de repo | Núcleo completo (`cmd/`, `internal/`, `contracts/`), ver `architecture.md` y ADR 0001 |
| obra/superpowers | Manifiestos plugin por cliente (`.claude-plugin`, `.codex-plugin`, `.antigravity-plugin`), disciplina de recibir revisión, metodología por skills | Manifiestos en raíz; skill `recibir-revision` |
| wshobson/agents | Frontmatter de agente normalizado (name/description/modelo) y evaluación con scorecards | Frontmatter Claude real verificado contra el CLI; validación en `doctor` |
| coldteadotai/pr-lens + Agent-Field/pr-af | Revisión centrada en el delta: blast radius, cobertura del diff, resumen de riesgo | Sección «Lente de PR» en la skill `revision-codigo` |
| openai/codex-security | Flujo de investigación de vulnerabilidades con evidencia y fix verificado | Sección de seguridad de `revision-codigo`/`revision-seguridad` (ya existentes, reforzadas por la lente de PR) |
| microsoft/tgrep | Búsqueda indexada por trigramas en repos grandes | Sección «Searching large codebases» en `rules/common/patterns.md` (rg primero, tgrep en monorepos) |
| cathrynlavery/diagram-design + tt-a1i/archify | Diagramas editoriales autocontenidos | Ya existía la skill `diagram-design` en el catálogo; sin cambios |
| AgriciDaniel/claude-ads | Agentes de dominio vertical (ads pagados) con evals | Ya existía el agente `auditor-anuncios` + skill de anuncios; sin cambios |
| ForeactLabs/OpenExecutive | `CLAUDE.md` de proyecto + evals de agentes | `AGENTS.md` raíz + smoke en vivo reproducible (`docs/comparison-gentle-ai.md`) |
| Lelemon-studio/compliance-cl | Packs por ley chilena (21.719 / 21.595) con plantillas | Ya existía la skill `compliance-cl` con packs equivalentes; estructura alineada |
| open-gsd/gsd-core | Desarrollo spec-driven con estado por fases | Ya existían las plantillas SDD (`internal/assets/claude/templates/`); sin cambios |
| iOfficeAI/AionUi | Cowork UI multi-agente sobre CLIs reales | Fuera de alcance (PerfeckCode es instalador/config, no GUI); patrón de descubrimiento `agents list` adoptado en el smoke |
| moorcheh-ai/memanto | Capa de memoria entre sesiones (integraciones MCP) | Parcial: convención HANDOFF + hooks existentes; un backend de memoria queda fuera (runtime, no config) |
| SuperClaude-Org/SuperClaude_Framework | Framework de comandos/personas sobre Claude Code | Comandos propios ya existían (`/equipo-*`, `/verify`, `/ralph`); plantilla de PR con checklist adoptada |
