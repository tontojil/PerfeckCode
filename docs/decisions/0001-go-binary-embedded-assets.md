# ADR 0001: binario Go con assets embebidos (patrón gentle-ai)

- Estado: aceptado
- Fecha: 2026-12-13

## Contexto

PerfeckCode nació como scripts (`install.ps1`/`install.sh`) que copiaban carpetas Markdown. El problema verificable: tres copias espejo del mismo contenido (`opencode/`, `opencode-v1/`, `opencode-v2/` + `claude-agents/`) que podían divergir en silencio, más lógica de instalación duplicada en PowerShell y bash.

## Decisión

Adoptar la organización de gentle-ai conservando el contenido propio de PerfeckCode:

- Un binario Go (`cmd/perfeckcode` → `internal/app`) con subcomandos `install`, `doctor`/`verify`, `uninstall`.
- Única fuente instalable en `internal/assets/`, embebida con `go:embed` (single source of truth, sin espejos).
- Catálogo declarativo fuente→destino (`internal/catalog`) compartido por install/doctor/uninstall, y contrato de conteos (`contracts/manifest.json` + schema) verificado por tests contra el embed.
- `install.ps1`/`install.sh` quedan como wrappers que compilan el binario y delegan: los comandos clásicos no cambian.
- El migrador nativo V2 se queda en JS/bun: su contrato ya estaba cubierto por 9 suites de tests y reescribirlo en Go sin parser YAML/JSONC en stdlib agregaba riesgo sin valor.

## Consecuencias

- Instalar desde un release ya no requiere Go ni PowerShell/bash específicos.
- Agregar un agente/skill exige tocar manifiesto + registro + conteos en el mismo cambio (lo vigila `catalog_test.go` y `doctor` valida frontmatter y registro en CI).
- El binario crece con los assets embebidos (~664 archivos de skills), aceptable para un instalador.
- Modelo de ramas: `main` producción/punto de restauración, `develop` desarrollo; toda PR de feature va a `develop`.
