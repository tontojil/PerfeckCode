# Instalación de PerfeckCode

Instalación de un clic del binario `perfeckcode` desde los releases publicados en
[github.com/tontojil/PerfeckCode/releases](https://github.com/tontojil/PerfeckCode/releases)
(published por `.github/workflows/release.yml` en cada tag `v*`). **No requiere Go**:
el binario ya viene compilado para su sistema operativo y arquitectura.

> **Estado del release (honesto):** el primer release, `v0.1.0`, se publicó
> con los archives de las cuatro plataformas (`darwin`/`linux` ×
> `amd64`/`arm64`) más `checksums.txt`. `install.sh` e `install.ps1` fueron
> ejercitados contra ese release real: descarga, verificación SHA-256 contra
> `checksums.txt` e instalación en `~/.local/bin` y
> `%LOCALAPPDATA%\PerfeckCode\bin`; el binario instalado reportó
> `perfeckcode 0.1.0`. La attestation de provenance de `v0.1.0` fue verificada
> con `gh attestation verify` y liga los artefactos al workflow de release de
> este repositorio en el commit `f965107`. Los artefactos de release se verifican por SHA-256 contra
> `checksums.txt` (detecta descargas corruptas) y llevan además una **attestation
> de build provenance** (estándar SLSA, firmada por GitHub vía OIDC desde el
> propio `release.yml`; sin clave privada ni secreto que rotar) que prueba qué
> workflow, commit y repositorio produjeron el archivo. Se verifica con:
>
> ```bash
> gh attestation verify <archivo> --repo tontojil/PerfeckCode
> ```
>
> Checksum y attestation no responden la misma pregunta: el checksum confirma
> integridad, la attestation confirma procedencia. Si el paso de attestation
> falla, los artefactos del release se publican igual, pero el job del workflow
> **falla en rojo** y la provenance ausente queda visible; un `gh attestation
> verify` que falla puede significar que la attestation no se produjo o que el
> archivo no salió de este repositorio — la diferencia se ve comprobando si la
> corrida del workflow de release estuvo verde.

## Qué verifica y qué instala cada vía

| | macOS / Linux (`install.sh`) | Windows (`install.ps1`) |
|---|---|---|
| Detecta | SO (`linux`, `darwin`) y arquitectura (`x86_64/amd64`, `aarch64/arm64`) | `AMD64`, `ARM64` (incluye PowerShell de 32 bits sobre Windows de 64) |
| Descarga | `perfeckcode_<os>_<arch>.tar.gz` + `checksums.txt` del release | `perfeckcode_windows_<arch>.zip` + `checksums.txt` del release |
| Verifica | SHA-256 del asset contra `checksums.txt`, **antes de extraer**; si no coincide, aborta mostrando el hash esperado y el obtenido | igual |
| Extrae | solo el binario (el archive también trae `README.md` y `LICENSE`) | solo `perfeckcode.exe` |
| Destino | `$PERFECKCODE_BIN_DIR` o `~/.local/bin` (lo crea si no existe, `chmod 0755`) | `%LOCALAPPDATA%\PerfeckCode\bin` o `-BinDir` (directorio del usuario) |
| PATH | solo avisa y muestra la línea exacta si el destino no está en `PATH` | solo avisa; actualiza el PATH de usuario únicamente con `-AddToPath` |
| Después | ejecuta `perfeckcode install --version v1` (o `v2` con `--v2`/`-V2`) | igual |
| Privilegios | rechaza correr como root salvo `--allow-root`; nunca usa `sudo` ni `eval` | nunca pide elevación ni escribe rutas de administrador |

Ambos instaladores son seguros por pipe/descarga: no leen stdin, no ejecutan texto
descargado y todo lo descargado va a un directorio temporal que se borra al salir.

## 1. macOS / Linux — una línea

```bash
curl -fsSL https://raw.githubusercontent.com/tontojil/PerfeckCode/main/install.sh | bash
```

Opciones: `--version vX.Y.Z` (release concreto, por defecto el último publicado),
`--bin-dir DIR`, `--v2`, `--home DIR`, `--dry-run`, `--allow-root`, `--from-source`.
Si el directorio elegido no está en su `PATH`, el instalador imprime la línea exacta:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

## 2. Windows — PowerShell

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/tontojil/PerfeckCode/main/install.ps1))) -AddToPath
```

O descargue `install.ps1` y ejecútelo:

```powershell
powershell -ExecutionPolicy Bypass -File .\install.ps1 [-Version vX.Y.Z] [-BinDir DIR] [-V2] [-HomeDir DIR] [-AddToPath] [-DryRun]
```

Nota: `-Version` ya no elige el perfil de instalación (V1/V2) sino la versión del
release (`vX.Y.Z`); el perfil se elige con `-V2` (los valores viejos `V1`/`V2`
siguen aceptándose con un aviso).

## 3. Homebrew

El tap está publicado: `tontojil/homebrew-perfeckcode` sirve `Formula/perfeckcode.rb`
desde `main` (la versión y los digests de la fórmula siguen al último release
publicado y se verifican contra su `checksums.txt`). La fuente de la fórmula vive en
`packaging/homebrew/perfeckcode.rb`, con el procedimiento de relleno y de
publicación en su `packaging/homebrew/README.md`.

```bash
brew install tontojil/perfeckcode/perfeckcode
# o, en dos pasos:
brew tap tontojil/perfeckcode
brew install perfeckcode
```

Nota honesta: este repositorio no puede ejecutar `brew` (Windows), así que lo
verificado aquí es que los cuatro digests de la fórmula coinciden con el
`checksums.txt` del release correspondiente y que la fórmula está publicada; no se observó un
`brew install` desde este repositorio.

`brew install` deja solo el binario en el `PATH`: después hay que ejecutar
`perfeckcode install --version v1|v2` para copiar los assets a los clientes
(skills, agentes, hooks, configuraciones), igual que con las vías 1 y 2.

## 4. Canal plugin del CLI (verificado)

Los tres CLIs tienen un canal plugin que instala el roster sin pasar por el
binario `perfeckcode`. Los comandos siguientes fueron ejercitados de verdad
contra este repositorio (no es documentación aspiracional):

**Claude Code** — el marketplace vive en `.claude-plugin/marketplace.json` y el
plugin en `.claude-plugin/plugin.json`, que declara rutas del embed
(`internal/assets/skills`, agentes y comandos de `internal/assets/claude/`):

```bash
git clone https://github.com/tontojil/PerfeckCode && cd PerfeckCode
claude plugin marketplace add ./   # con "./", no con "." (ese formato lo rechaza)
claude plugin install perfeckcode@perfeckcode
claude plugin details perfeckcode  # inventario de componentes y costo proyectado
```

**Antigravity (agy)** — el plugin vive en `.antigravity-plugin/` y el loader de
agy descubre los componentes **por convención de directorios**, no por campos
del manifiesto: `agents/*.md`, `rules/*.md` (con frontmatter `trigger:
always_on` en la copia del plugin) y `mcp_config.json`. El manifiesto solo
aporta metadatos:

```bash
git clone https://github.com/tontojil/PerfeckCode && cd PerfeckCode
agy plugin install .antigravity-plugin   # instala agentes, reglas y MCP
```

Dos advertencias medidas: **no** ejecute `agy plugin install .` desde la raíz
del repo (copia el árbol entero, más de 1 GB, sin `plugin.json` en su raíz), y
`agy plugin validate .antigravity-plugin` sobre el directorio fuente (con
nombre punto) cuenta 0 componentes porque el loader lee los dot-dirs como
solo-manifiesto; valide la copia instalada en
`~/.gemini/config/plugins/perfeckcode`, que ahí sí reporta los componentes.

**Codex** — el flujo probado de `codex plugin` consume el mismo
`.claude-plugin/marketplace.json`:

```bash
git clone https://github.com/tontojil/PerfeckCode && cd PerfeckCode
codex plugin marketplace add .
codex plugin add perfeckcode@perfeckcode
codex plugin list
```

**Qué cubre cada canal:** el canal plugin instala skills, agentes, reglas y
servidores MCP del embed; **no** cablea los 6 hooks ni toca `settings.json`.
Esos los instala únicamente `perfeckcode install` (vías 1-3), que además copia
el roster a opencode v1/v2, clientes que no tienen canal plugin.

## Dry-run

`bash install.sh --dry-run` / `install.ps1 -DryRun` muestran qué release resolvería,
qué asset descargaría, de qué URL, dónde lo instalaría y qué comando ejecutaría
después — sin descargar ni escribir nada. Útil para revisar antes de instalar.

## Qué hace `perfeckcode install` después

El binario instalado ejecuta `perfeckcode install --version v1|v2`, que copia
skills/agentes/hooks/configuraciones a los cuatro clientes con respaldo
`.backup-<fecha>` antes de cada reemplazo y **nunca sobrescribe `settings.json`**
(ese archivo solo se crea si no existe). Vea `docs/quickstart.md` para los perfiles.

### Si su `settings.json` ya existe: `--merge-hooks`

`settings.json` es create-only: en una máquina usada, `perfeckcode install` lo
deja intacto con un aviso de una línea. Para añadir los 6 hooks de PerfeckCode sin
tocar nada más, ejecute de nuevo el install con `--merge-hooks`: fusión opt-in,
con respaldo previo del archivo y añadiendo solo las entradas que falten.
Detalle completo en la sección «Cablear los hooks en un settings.json existente»
de `docs/quickstart.md`.

## Desinstalar

1. Retirar la configuración de los clientes (respaldos reversibles en
   `.uninstall-<fecha>`): `perfeckcode uninstall`
2. Borrar el binario:
   - macOS/Linux: `rm "$HOME/.local/bin/perfeckcode"`
   - Windows: `Remove-Item "$env:LOCALAPPDATA\PerfeckCode\bin\perfeckcode.exe"`
     (y, si usó `-AddToPath`, quite esa entrada del PATH de usuario).

## Fallback: `--from-source` / `-FromSource`

`bash install.sh --from-source` / `install.ps1 -FromSource` compilan el binario con
Go desde un checkout del repositorio y delegan en `perfeckcode install`. Diferencias
respecto del modo de release:

- **Requiere Go en PATH** y un checkout del repo (por pipe no funciona: no hay
  script en disco).
- **No hay verificación de checksum**: no se descarga nada; el binario se compila
  localmente. Las garantías de integridad son las del código fuente del checkout.
- Conserva `--v2`/`-V2` y `--home`/`-HomeDir`, y las mismas garantías del
  instalador Go (respaldos `.backup-*`, `settings.json` create-only).

## Hooks de prueba

`scripts/test-installers.sh` ejercita la resolución de plataforma y destino de
`install.sh` con `--dry-run` (no descarga ni instala nada). Las variables
`PERFECKCODE_OS` y `PERFECKCODE_ARCH` sobrescriben la detección de plataforma solo
para las pruebas; el destino de pruebas se fija con `PERFECKCODE_BIN_DIR`.
