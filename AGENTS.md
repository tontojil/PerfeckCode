# PerfeckCode - Agent Skills Index

Índice de skills del repositorio (patrón gentle-ai). Al trabajar en este repo, cargue la skill (`internal/assets/skills/<nombre>/SKILL.md`) antes de escribir código sobre ese tema. La fuente instalable de cada skill es `internal/assets/skills/`; `internal/assets/skill-registry.md` es el índice completo (106 base + 24 contrib).

## Ramas

`main` = producción final (punto de restauración, sin trabajo directo). `develop` = desarrollo: toda PR de feature va a `develop`. Ver `docs/FLUJO-TRABAJO.md` y `CONTRIBUTING.md`.

## Skills de trabajo en este repo

| Skill | Trigger | Path |
|---|---|---|
| `verificacion-final` | Antes de declarar algo listo: evidencia fresca, comandos recién corridos | [`internal/assets/skills/verificacion-final/SKILL.md`](internal/assets/skills/verificacion-final/SKILL.md) |
| `depuracion-sistematica` | Bug, test fallido, error raro en el binario o en un script | [`internal/assets/skills/depuracion-sistematica/SKILL.md`](internal/assets/skills/depuracion-sistematica/SKILL.md) |
| `test-driven-development` | Todo cambio de código Go o de assets con comportamiento | [`internal/assets/skills/test-driven-development/SKILL.md`](internal/assets/skills/test-driven-development/SKILL.md) |
| `vitest` | Tests JS/TS fuera del perfil V2 | [`internal/assets/skills/vitest/SKILL.md`](internal/assets/skills/vitest/SKILL.md) |
| `revision-seguridad` | Auth, secretos, permisos del instalador, hooks | [`internal/assets/skills/revision-seguridad/SKILL.md`](internal/assets/skills/revision-seguridad/SKILL.md) |
| `acciones-github` | Workflows, CI, releases (GoReleaser) | [`internal/assets/skills/acciones-github/SKILL.md`](internal/assets/skills/acciones-github/SKILL.md) |
| `experto-docker` | Contenedores, imágenes del instalador | [`internal/assets/skills/experto-docker/SKILL.md`](internal/assets/skills/experto-docker/SKILL.md) |
| `chile` / `sii-chile` / `privacidad-datos-chile` | Marco tributario, laboral y datos personales en Chile (Ley 21.719) | [`internal/assets/skills/chile/SKILL.md`](internal/assets/skills/chile/SKILL.md) |
| `inacap` | Informes académicos formato INACAP | [`internal/assets/skills/inacap/SKILL.md`](internal/assets/skills/inacap/SKILL.md) |
| `docx` / `pandoc` | Documentos Word y conversión de formatos | [`internal/assets/skills/docx/SKILL.md`](internal/assets/skills/docx/SKILL.md) |

## Dónde vive cada cosa

| Qué | Dónde |
|---|---|
| Binario | `cmd/perfeckcode/main.go` → `internal/app/` |
| Catálogo fuente→destino | `internal/catalog/catalog.go` |
| Assets instalables | `internal/assets/` (embed `go:embed`; tests V2 no embebidos) |
| Contrato de conteos | `contracts/manifest.json` (verificado por `catalog_test.go`) |
| Instalador seguro | `internal/installer/` (respaldo `.backup-*`; `settings.json` nunca se sobrescribe) |
| Portabilidad de acciones por CLI | `docs/portabilidad-cli.md` (tablas acción→herramienta; origen `obra/superpowers`) |
| Evals de enrutamiento de skills | `docs/evals.md` + `evals/skills-routing.json` (validados por `TestSkillsRouting` en `internal/catalog/`) |
| Contrato de tema OpenCode v2 | `docs/opencode-theming.md` + `internal/assets/opencode/v2/themes/perfeckcode.json` |
