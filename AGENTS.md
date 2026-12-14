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
