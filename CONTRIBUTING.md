# Contributing to PerfeckCode

PerfeckCode es un binario Go (`perfeckcode`) que instala agentes, skills y reglas para opencode y Claude Code desde assets embebidos (`internal/assets/`), organizado como gentle-ai pero con el contenido propio de PerfeckCode (agentes por perfil, skills base y contrib, perfiles V1/V2, OCR; conteos en `contracts/manifest.json`).

## Ramas: main es producción, develop es desarrollo

- `main`: producción final y punto de restauración. No se trabaja directo ahí.
- `develop`: desarrollo. **Toda PR de feature va a `develop`.**
- Flujo: rama `feature/<nombre>` desde `develop` → PR a `develop` → cuando esté estable, PR `develop` → `main` (release, con tag `v*`) → GoReleaser publica el binario.

## Reglas de PR

1. Una PR = una unidad revisable (si supera ~400 líneas, partir en PRs encadenadas a `develop`).
2. Commits Conventional Commits (`feat(scope):`, `fix(scope):`, `refactor(scope):`), sin huella de IA (`Co-Authored-By` prohibido). Nada de `--no-verify`.
3. Sin secretos: solo `internal/assets/settings.template.json` con valores de ejemplo. El hook `secret-detect` bloquea claves reales.
4. Si agregas agentes, skills, comandos o hooks: actualiza `catalog.Expected` + `contracts/manifest.json` + `internal/assets/skill-registry.md` + conteos del README en la misma PR. `catalog_test.go` verifica que coincidan con el embed.

## Symlinks en Windows

El `CLAUDE.md` de la raíz es un symlink a `AGENTS.md` (git lo registra con modo `120000`). En Windows, el clone necesita soporte de symlinks (Developer Mode activado, o `git config --global core.symlinks true` antes de clonar); si no, git materializa el enlace como un archivo de texto de una línea y el test `TestRootClaudeMdIsSymlinkToAgents` de `internal/catalog` falla con un mensaje que lo indica.

## Verificación (antes de pedir review)

```bash
go vet ./...
go test ./...
go build -o perfeckcode ./cmd/perfeckcode && ./perfeckcode verify
bun test internal/assets/opencode/v2/tests   # en Linux/WSL: los asserts POSIX fallan en NTFS
```

En Windows, los equivalentes sin binario siguen en `internal/assets/claude/scripts/` (`doctor.ps1`, `doctor.sh`, `check-powershell-syntax.ps1`).

## Dónde va cada cosa

| Qué | Dónde |
|---|---|
| Código Go | `cmd/perfeckcode/`, `internal/{app,catalog,installer,doctor,uninstall}/` |
| Contenido instalable | `internal/assets/` (única fuente; nada instalable en la raíz) |
| Contrato de conteos | `contracts/manifest.json` (espeja `catalog.Expected`) |
| Docs | `docs/` (`architecture.md`, `quickstart.md`) |
| Tooling del repo | `scripts/` (corrible por cualquiera, p.ej. `test-installers.sh`); `.github/scripts/` (conectado solo a CI, p.ej. `test-hooks.sh`) |
| CI | `.github/workflows/ci.yml` (Go + bun), `ci-verify.yml` (sintaxis/reglas), `ocr-review.yml`, `release.yml` (tag `v*`) |
| Gobernanza | `.github/ISSUE_TEMPLATE/`, `.github/pull_request_template.md`, `renovate.json`, `AI_POLICY.md`, `docs/decisions/` |

## Instalación para usuarios

```bash
perfeckcode install --version v1   # o v2
perfeckcode doctor --installed
perfeckcode uninstall              # reversible; --delete borra
```

`install.ps1` / `install.sh` son wrappers que compilan el binario con Go y ejecutan `install`; el binario de un release no necesita Go.
