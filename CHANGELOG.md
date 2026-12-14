# Changelog

Formato simplificado de [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/), con versiones de tipo [SemVer](https://semver.org/lang/es/). Las fechas corresponden a las etiquetas publicadas en este repositorio.

## [Unreleased]

Sección vacía: no hay cambios acumulados sin publicar.

## [0.1.1] - 2026-12-13

Release de gobernanza: todo el trabajo fue en el repositorio, no en el producto instalado. El binario no cambió entre 0.1.0 y 0.1.1: los assets embebidos de `internal/assets/` son idénticos entre ambas etiquetas.

### Agregado

- `SECURITY.md` con la superficie real del proyecto, el canal de reporte (Security Advisories de GitHub, único canal) y el alcance del soporte (solo el último release, sin LTS).
- `internal/catalog/manifests_test.go`: verifica rutas y conteos de los manifiestos de plugin, la sincronía byte a byte de las copias de `.antigravity-plugin/` contra el embed, que ningún conteo en prosa quede sin respaldo en `contracts/manifest.json` y que ninguna versión se redeclare a mano fuera del contrato.
- Documentación del tap Homebrew publicado y del canal de plugins en `docs/instalacion.md`, escrita solo con lo corrido y verificado en esa unidad.

### Cambiado

- `AGENTS.md` de la raíz reescrito como instrucciones para quien trabaja en este repositorio, en lugar de un índice de assets instalables.
- `.antigravity-plugin/` reconstruido como directorio autocontenido, con copias byte a byte de `internal/assets/antigravity/` y versiones alineadas al contrato.
- `.gitattributes` reapuntado a rutas que existen en el embed (las reglas linguist apuntaban a un `skills/` de raíz inexistente).
- Conteos vencidos retirados de la prosa (README, `docs/architecture.md`, `CONTRIBUTING.md`); los que quedan están atados a `contracts/manifest.json`.
- El instalador mide su presupuesto de rendimiento como mejor de N corridas, no sobre una corrida cargada.

### Corregido

- La instalación de `.antigravity-plugin/` fallaba (`agy plugin install` no resolvía la ruta); el plugin ahora instala y valida limpio en su CLI.
- `.codex-plugin/` declaraba un conteo de skills que no coincidía con el embed; fue eliminado porque ningún consumidor real de Codex lee ese manifiesto.

## [0.1.0] - 2026-12-13

Primera versión publicada.

### Agregado

- Binario `perfeckcode` (Go, con `go:embed`) con los comandos `install`, `doctor`/`verify`, `uninstall`, `upgrade` y `backups`.
- Assets embebidos para Claude Code, Codex CLI, OpenCode v1/v2 y Antigravity: 34 agentes por perfil, skills base y contrib, reglas, comandos, hooks, plantillas SDD y settings de ejemplo.
- Instaladores `install.ps1`/`install.sh` que solo compilan y delegan en el binario, con respaldo `.backup-<fecha>` y `settings.json` nunca sobrescrito.
- `perfeckcode upgrade` con descarga, verificación SHA-256 y reemplazo atómico, y `--merge-hooks` para cablear los hooks en un `settings.json` existente.
- Release con `checksums.txt`, attestation de provenance OIDC fail-closed y plantilla de fórmula Homebrew (`packaging/homebrew/`).
- Esquema único de hallazgo con scoring, deduplicación y votación deterministas (`internal/finding`), más reglas con bloque `check` validado en CI.
- Instalador con manifiesto de propiedad (SHA-256), lock, retención de respaldos y reintento ante archivos en uso; `doctor` verifica lo instalado y renderiza rutas absolutas de hooks.
- Evals de enrutamiento de skills y ratchets de calidad en CI (presupuesto de tamaño, shell-lint de hooks, enlaces que apuntan a rutas existentes).

### Cambiado

- Los hooks pasan por un despachador políglota cmd/bash para funcionar en Windows sin Bash en el PATH.
- El texto de los assets se materializa como LF en todas las plataformas, para que el build no dependa del fin de línea del checkout.

### Corregido

- Archivos no propios dentro de un directorio administrado se tratan como datos del usuario, no como parte de la instalación.
- `uninstall` reintenta ante fallas transitorias de archivo en uso y sugiere rutas con las comillas correctas por shell.
