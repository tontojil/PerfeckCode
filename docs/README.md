# Índice de documentación

PerfeckCode mantiene aquí sus documentos de trabajo: uno por tema, sin duplicar conteos ni detalles que vivan mejor en su fuente. Este índice dice qué documento manda para cada pregunta. El árbol de tareas del repositorio vive en `odd/` y la arquitectura general se describe en `architecture.md`.

## Usuario

- [instalacion.md](instalacion.md): instalar el binario `perfeckcode` desde los releases, con verificación SHA-256, attestation y los canales de plugin y Homebrew.
- [actualizacion.md](actualizacion.md): actualizar un binario ya instalado con `perfeckcode upgrade` (descarga, SHA-256 y reemplazo atómico) y cómo revertir.
- [quickstart.md](quickstart.md): primer arranque, con el binario de un release o compilado desde fuente.
- [intended-usage.md](intended-usage.md): uso previsto de PerfeckCode: qué es, para quién y qué no promete.

## Referencia

- [architecture.md](architecture.md): arquitectura del binario Go con assets embebidos, catálogo único y contratos verificados por test.
- [portabilidad-cli.md](portabilidad-cli.md): mapa de acciones portables entre Claude Code, Codex, OpenCode y Antigravity.
- [finding-schema.md](finding-schema.md): contrato único de hallazgo: esquema JSON, scoring, deduplicación y votación deterministas en `internal/finding`.
- [evals.md](evals.md): evals de enrutamiento de skills y cómo los valida CI.
- [security_rules.md](security_rules.md): protocolos de seguridad operativa para agentes y hooks (zonas restringidas, manejo de secretos).
- [opencode-agents.md](opencode-agents.md): catálogo de agentes y contrato de delegación nativa de OpenCode V2.
- [opencode-safety.md](opencode-safety.md): guardia de entrada nativa de OpenCode V2 (`internal/assets/opencode/v2/plugins/guard.js`).
- [opencode-theming.md](opencode-theming.md): contrato de roles semánticos del tema `perfeckcode.json` de OpenCode v2.

## Proceso

- [FLUJO-TRABAJO.md](FLUJO-TRABAJO.md): cómo trabajar en este repositorio: ramas, PR y verificación.
- `odd/` (fuera de `docs/`): tareas ODD del repositorio, con specs y log por unidad de trabajo.
- [decisions/](decisions/): decisiones de arquitectura registradas (ADR). Hoy hay una: el binario Go con assets embebidos ([ADR 0001](decisions/0001-go-binary-embedded-assets.md)).

## Procedencia

- [references.md](references.md): qué se tomó de cada proyecto de referencia, bajo qué licencia y dónde quedó aplicado.
- [comparison-gentle-ai.md](comparison-gentle-ai.md): comparación honesta con gentle-ai, con smoke en vivo.
- [evaluacion-herramientas.md](evaluacion-herramientas.md): evaluación de las herramientas de terceros sugeridas (Ponytail, EGM y Caveman): lo adoptado y lo rechazado.
