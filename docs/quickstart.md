# Quickstart — PerfeckCode

## Opción A: binario de un release (sin Go)

Descargue `perfeckcode` para su plataforma desde Releases y ejecute:

```bash
perfeckcode install --version v1   # opencode actual (primario tonto-jil)
perfeckcode install --version v2   # OpenCode 2.0 (primario perfeck)
perfeckcode doctor --installed     # debe terminar en verde
```

## Opción B: desde el repo (con Go 1.23+)

```bash
git clone https://github.com/tontojil/PerfeckCode.git
cd PerfeckCode
go build -o perfeckcode ./cmd/perfeckcode
./perfeckcode install --version v1
```

En Windows puede usar el wrapper clásico: `powershell -ExecutionPolicy Bypass -File .\install.ps1` (compila el binario y delega; `-Version V2` para el perfil V2). En macOS/Linux: `bash install.sh [--v2]`.

## Qué instala

- opencode: agentes, comandos, `AGENTS.md` y `opencode.jsonc` en `~/.config/opencode/` (V2 suma `cli.json`, `package.json`, `themes/` y `plugins/`).
- Claude Code: agentes, skills (106 + 24 contrib), comandos, hooks, reglas, plantillas, estilos y scripts en `~/.claude/`.
- Codex: `AGENTS.md` global, 34 agentes TOML, skills y `config.toml` MCP (solo si no existe) en `~/.codex/` (o `$CODEX_HOME`).
- Antigravity: rules always-on, 34 agentes, skills y `mcp_config.json` (solo si no existe) en `~/.gemini/config/`. El destino se resuelve con esta precedencia (de mayor a menor): `--antigravity-dir DIR`; `--home DIR` explícito (que da `<DIR>/.gemini/config`, aislado igual que `CODEX_HOME` con `--home`); `$ANTIGRAVITY_CONFIG_DIR` (solo sin `--home` explícito); el directorio legado `~/.gemini/antigravity-cli` (instalaciones previas a agy 1.4) solo si ya existe y el nuevo no — nunca se crea un segundo árbol desde el legado; `~/.gemini/config`.
- `~/.claude/settings.json` solo se crea desde la plantilla si no existe: **nunca se sobrescribe**. Complete ahí sus claves de proveedor. La plantilla generada ya declara el bloque `hooks`: los 6 hooks de `~/.claude/hooks/` quedan cableados a sus eventos (PreToolUse/Bash, UserPromptSubmit, SessionStart, Stop) y todos los comandos pasan por el despachador políglota `~/.claude/scripts/run-hook.cmd` (T4): el hook va por nombre corto detrás del despachador, que lo resuelve contra `hooks/`. El despachador es cmd/bash a la vez: en Linux/macOS corre como script POSIX y en Windows busca un bash real de Git for Windows (rechazando los shims de WSL y el alias de Python de la Store); si no hay shell o intérprete, avisa en stderr y falla en vez de fingir que el hook pasó. El hook Python (`handoff-session-start.py`) necesita un intérprete: el instalador usa `python3`, `python` o `py -3` (el primero que encuentre en PATH) y lo pone detrás del despachador (`run-hook.cmd <intérprete> handoff-session-start.py`). **Sin ninguno, el install no aborta**: omite con un aviso solo los hooks que necesitan Python (exit 0) y deja cableados los hooks de shell. Para habilitarlos después: instale Python, borre `~/.claude/settings.json` y vuelva a ejecutar `perfeckcode install` (es create-only y nunca se sobrescribe). `doctor --installed` valida el wiring: fallo si un hook resuelto por el despachador no existe; aviso (no fallo) si el settings no declara hooks, si un hook se omitió por falta de Python, o si hay Python disponible y el settings instalado no tiene ese hook (misma remediación: borrar `settings.json` y reinstalar).

Toda instalación previa se respalda como `<ruta>.backup-<fecha>` antes de copiar, con retención automática: cada destino conserva como máximo **5** respaldos por familia — `install` poda los `.backup-*` y `uninstall` poda los `.uninstall-*` — eliminando siempre los más viejos y jamás una ruta que no tenga la forma exacta `<dest>.backup-<fecha>` o `<dest>.uninstall-<fecha>`. Si el contenido a respaldar es idéntico al del respaldo más reciente, no se crea otro árbol (dedup). Para conservar un respaldo indefinidamente, ponga `"pinned": true` en su `manifest.json` (dentro del árbol respaldado, o en el sidecar `<respaldo>.manifest.json` si el respaldo es un archivo): los fijados no cuentan para la retención y jamás se eliminan.

Si un editor, un antivirus o el shell sostiene un archivo justo cuando el install lo reemplaza (típico en Windows), las operaciones que fallan por `ERROR_SHARING_VIOLATION`, `ERROR_LOCK_VIOLATION` o `ERROR_ACCESS_DENIED` (y sus equivalentes POSIX: `EACCES`, `EBUSY`, `EAGAIN`) se **reintentan** hasta **5** veces con espera creciente de 100/250/500/750/1000 ms (~2.6 s en total, constante `RetryDelays` del instalador) antes de fallar. Un fallo permanente (por ejemplo, un permiso que persiste) no se reintenta más allá de ese tope: sale con el mismo mensaje de siempre. Las rutas que el binario sugiere resolver a mano (el lock a borrar, un destino simbólico) van entre comillas, listas para pegar en su shell tal cual.

## Estado, lock y reanudación

Cada install escribe un **estado** versionado en `<home>/.perfeckcode/state.json` (dentro del home destino: es la raíz común a todas las rutas, un dir `.perfeckcode` propio no lo reclama otra herramienta y aísla el estado con `--home` igual que los destinos). El estado registra los destinos resueltos usados (`home`, `opencode`, `codex`, `antigravity`), la versión de la herramienta, el perfil (`v1`/`v2`), las marcas de tiempo y, por cada ruta escrita, su tipo y la huella **sha256** del contenido grabado. La escritura es atómica (temporal + rename) y corre tras cada componente: si el install se interrumpe, volver a ejecutarlo **reanuda** en vez de empezar de cero; jamás queda un estado a medio escribir.

Un **lock** `<home>/.perfeckcode/install.lock` rechaza un segundo `install` o `uninstall` simultáneo sobre los mismos destinos resueltos con un mensaje claro (la operación viva refresca el latido tras cada componente, así que un lock sin latido reciente — o cuyo pid ya no existe, como tras un kill o un corte de luz — se recupera solo; si prefiere forzarlo a mano, borre el archivo del lock). Un destino que **ya es un enlace simbólico** (no solo un padre simbólico) se rechaza con error: jamás se escribe a través de un enlace. Y si `~/.codex/config.toml` ya existe y define `mcp_servers` en forma inline (`mcp_servers = {…}`) o punteada (`mcp_servers.x = …`), se rechaza la fusión con un aviso que nombra la tabla: el archivo queda intacto (create-only) y la fusión exige encabezados `[mcp_servers.<nombre>]`.

`doctor --installed` usa ese mismo estado para delimitar qué verifica: con él comprueba solo el perfil y los destinos que `install` registró (verde tras un install de un solo perfil, sin exigir los componentes del otro); sin estado legible verifica el catálogo completo del perfil con un aviso que nombra la causa (estado ausente o ilegible), y `--version v1|v2` pinnear a mano el perfil esperado por encima del estado o del defecto.

## Respaldos: listar y podar

```bash
perfeckcode backups                # lista .backup-* y .uninstall-* de los destinos resueltos
perfeckcode backups --prune        # poda con la retención por defecto (5 por destino y familia)
perfeckcode backups --prune=2      # deja 2 por destino y familia
perfeckcode backups --prune=0      # elimina todos los respaldos no fijados
```

`backups` acepta los mismos flags de resolución que `install` (`--home`, `--opencode-dir`, `--codex-dir`, `--antigravity-dir`) y lista exactamente las rutas que la poda considera. La poda corre además sola tras cada `install` y `uninstall` exitosos; un fallo de poda es un aviso y jamás invalida la operación que exitó.

## Desinstalar / volver atrás

```bash
perfeckcode uninstall            # mueve lo instalado a .uninstall-<fecha> (reversible)
perfeckcode uninstall --delete   # borra directamente
```

`uninstall` resuelve Antigravity con la misma precedencia que `install` (incluidos `--antigravity-dir` y `$ANTIGRAVITY_CONFIG_DIR`): con los mismos flags y entorno retira exactamente los destinos que instaló.

Con un estado válido, `uninstall` aplica la **propiedad por huella**: retira SOLO las rutas registradas en `<home>/.perfeckcode/state.json` cuyo contenido todavía coincide con la huella grabada en el install (movidas a la reversible `<dest>.uninstall-<fecha>`, o borradas con `--delete`). Una ruta registrada que cambió desde el install (editada por usted o por otra herramienta) se **informa y se deja en su lugar**, y un archivo extranjero jamás se toca. Sin estado válido (instalación previa al registro, estado borrado o corrupto) `uninstall` degrada al comportamiento de catálogo — retira los destinos que el catálogo nombra hoy — con un aviso en voz alta, porque esos destinos pueden incluir archivos creados o modificados por el usuario; nada se adivina.

`settings.json` y los respaldos `.backup-*` quedan intactos en ambos casos; los árboles `.uninstall-*` se podan solos (5 por destino, como arriba).

## Verificación rápida

```bash
perfeckcode verify               # conteos del contenido embebido
go test ./...                    # catálogo, instalador y contrato de conteos
bun test internal/assets/opencode/v2/tests  # perfil V2 (en Linux/WSL para asserts POSIX)
```

Reinicie opencode o Claude Code y pruebe `@depurador hola`.
