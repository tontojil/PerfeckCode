# PerfeckCode - Instrucciones para trabajar en este repositorio

PerfeckCode es un binario Go (`perfeckcode`) que instala agentes, skills, reglas y hooks en Claude Code, Codex CLI, OpenCode v1/v2 y Antigravity desde un payload embebido en el binario. Este archivo gobierna el trabajo EN el repositorio, no el producto instalado.

## Layout que importa

| Qué | Dónde |
|---|---|
| Punto de entrada y despacho | `cmd/perfeckcode/main.go` → `internal/app/` |
| Catálogo de componentes | `internal/catalog/` (fuente embed → destino, y `Expected`) |
| Instalador seguro | `internal/installer/` (respaldo `.backup-*`; `settings.json` nunca se sobrescribe) |
| Doctor, uninstall, upgrade, finding | `internal/doctor/`, `internal/uninstall/`, `internal/upgrade/`, `internal/finding/` |
| Payload embebido | `internal/assets/` (`go:embed`: única fuente de todo lo instalable) |
| Contrato de conteos | `contracts/manifest.json` + `contracts/manifest.schema.json` |
| Evals de enrutamiento | `evals/` + `docs/evals.md` |
| Trabajo por unidades | `odd/` (tasks con Specs y Log) |

## Contrato de conteos (tres vías)

`contracts/manifest.json` == `catalog.Expected` == conteo real del embed. `internal/catalog/catalog_test.go` verifica las tres fuentes con test. Si agregas una skill, agente, comando, regla o hook: actualiza `internal/catalog/catalog.go`, `contracts/manifest.json` e `internal/assets/skill-registry.md` en la misma PR; el test falla si falta cualquiera.

## Verificación

```bash
gofmt -l cmd internal
go vet ./...
go test ./... -count=1
bash .github/scripts/test-hooks.sh
bash scripts/test-installers.sh
cd internal/assets/opencode/v2 && bun test
```

## Ramas y scripts

`main` = producción final (punto de restauración, sin trabajo directo); `develop` = desarrollo, toda PR de feature va a `develop`. Detalle en `docs/FLUJO-TRABAJO.md` y `CONTRIBUTING.md`.

`scripts/` es tooling del repo, corrible por cualquiera; `.github/scripts/` solo está cableado a CI.

La arquitectura completa está en `docs/architecture.md`.

Índice de skills instalables: `internal/assets/skill-registry.md`.

## Herramientas CLI (innegociable)

Use herramientas CLI modernas; nunca retroceda a los defaults de Unix. En Windows se instalan con `scoop install <tool>` o `winget install <tool>`; los binarios en `~/bin/` van al PATH via `.bashrc`.

- Navegación y búsqueda: `zoxide` (`z <dir>`) en vez de `cd`; `fd` en vez de `find` (gitignore-aware); `fzf` para búsqueda difusa (Ctrl+R historial, Alt+C dirs); `bat` en vez de `cat`; `rg` en vez de `grep` (gitignore-aware, `rg -l`, `rg --json`); `sd` en vez de `sed`; `jq` para JSON.
- Git y GitHub: `gh` para PRs, issues y API; `delta` como pager de diffs; `lazygit` para staging y rebase interactivos.
- Entornos: `uv` en vez de `pip`; `bun` en vez de `node`/`npm` (los tests del perfil V2 corren con bun); `scoop` como gestor de paquetes en Windows.
- CI: `actionlint` para validar los workflows de GitHub Actions.
- `ffmpeg`, `imagemagick` y `helm` no forman parte del flujo de este repositorio: solo si la tarea los pide.

## Disciplina de arranque

1. Si `HANDOFF.md` existe, el hook `SessionStart` lo inyecta y lo archiva como `HANDOFF.md.archived`; si el hook no corrió, léalo a mano.
2. Antes de codificar, revisa `internal/assets/claude/rules/common/*.md` y `internal/assets/claude/rules/npm-security.md`: son la fuente de las reglas que se instalan en `~/.claude/rules/`.
3. El `CLAUDE.md` de la raíz es un symlink a este archivo: no hay capa de proyecto aparte que mantener.
4. Consulta `internal/assets/skill-registry.md` antes de agregar o tocar skills.

## Orquestación de agentes

Los agentes se auto-documentan en `internal/assets/claude/agents/<name>.md` (instalados en `~/.claude/agents/`). Triggers de ingeniería útiles trabajando en este repositorio: bugs y tests fallando → `depurador`; revisión de PR y calidad de código → `revisor-codigo` (con `auditor-seguridad` en paralelo); secretos, permisos y superficie de ataque → `auditor-seguridad` / `cazador-vulnerabilidades`; feature o cambio de arquitectura → `arquitecto-backend`; tests E2E, TDD y regresiones → `ingeniero-calidad-qa`; docs, README y ADR → `redactor-tecnico`; CI/CD y GitHub Actions → `ingeniero-despliegue`.

Los triggers de negocio (CEO, CFO, marketing, ventas, RRHH) y el flujo SDD describen el comportamiento del producto instalado, no el trabajo en este repositorio: no se duplican aquí. Tareas triviales van inline. Máximo 4 agentes en paralelo para no editar los mismos archivos; si un fix falla 2 veces, pare y pida reset.
