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
  skills/                     102 base + 24 contrib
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
3. Se copia desde el embed; `.sh`/`.py` quedan ejecutables.
4. `settings.json` solo se crea desde la plantilla si no existe (paridad con `install.ps1` original).
5. Destinos con padre simbólico se rechazan (misma protección que el migrador V2 en JS).

## Lo que NO migra a Go (a propósito)

- `internal/assets/claude/scripts/install-opencode.mjs`: el migrador nativo V2 (traduce `opencode.jsonc` V1→V2, migra el primario `tonto-jil`→`perfeck`, rechaza symlinks y OpenCode V1) sigue en JS/bun porque reusa el contrato exacto ya testeado por `internal/assets/opencode/v2/tests/` (9 suites bun). `perfeckcode install --version v2` hace la copia cruda equivalente a `install.sh --v2`; para migración con traducción, el README del perfil V2 documenta el comando bun.
- `doctor.ps1`/`doctor.sh`: equivalentes sin binario de `perfeckcode doctor`, para quien no tiene Go ni el binario.

## Ramas

`main` = producción final (punto de restauración). `develop` = desarrollo; toda PR de feature va a `develop` y `main` solo recibe merges de release. Ver `FLUJO-TRABAJO.md`.
