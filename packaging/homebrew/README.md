# Fórmula Homebrew de PerfeckCode

Esta carpeta guarda la fórmula Homebrew del binario `perfeckcode`. `version` y
los cuatro `sha256` se actualizan a mano en cada release, tomando los digests
del `checksums.txt` del release (procedimiento abajo). El tap está publicado:
[`tontojil/homebrew-perfeckcode`](https://github.com/tontojil/homebrew-perfeckcode)
sirve `Formula/perfeckcode.rb` desde su rama `main`, y eso es lo que habilita
`brew install tontojil/perfeckcode/perfeckcode`. La copia fuente en
`packaging/homebrew/perfeckcode.rb` es la que se rellena y luego se publica.

## Contrato de artefactos que la fórmula consume

GoReleaser (`.goreleaser.yaml`) publica, por cada combinación
`darwin`/`linux` × `amd64`/`arm64`, un archivo
`perfeckcode_<os>_<arch>.tar.gz` con el binario `perfeckcode` en la raíz, más
un `checksums.txt` global con el SHA-256 de cada asset. (Windows va en `.zip`
porque lo consumen `install.ps1`; Homebrew no usa esos assets.) Si cambia el
patrón de nombres en `.goreleaser.yaml`, actualizar aquí y en la fórmula en el
mismo cambio.

## Cómo rellenar la fórmula desde un release publicado

1. Fijar la versión del tag (sin la `v` inicial) en `perfeckcode.rb`:

   ```ruby
   version "1.2.3"
   ```

2. Tomar los SHA-256 del asset `checksums.txt` de ese release:

   ```bash
   curl -fsSL https://github.com/tontojil/perfeckcode/releases/download/v1.2.3/checksums.txt
   ```

   Cada línea tiene el formato `<sha256>  <nombre-del-asset>`; copiar el valor
   que corresponde a `perfeckcode_darwin_arm64.tar.gz`,
   `perfeckcode_darwin_amd64.tar.gz`, `perfeckcode_linux_arm64.tar.gz` y
   `perfeckcode_linux_amd64.tar.gz` en los cuatro campos `sha256` del bloque
   `on_macos`/`on_linux`. Verificación independiente posible con
   `shasum -a 256 <archivo>` o `certutil -hashfile <archivo> SHA256`.

## Cómo actualizar el tap

1. El repositorio del tap ya existe: `tontojil/homebrew-perfeckcode`
   (nombre exacto; el prefijo `homebrew-` es obligatorio para Homebrew), con
   la fórmula vigente en `Formula/perfeckcode.rb` de `main`.
2. El procedimiento por release termina copiando la fórmula rellenada en ese
   repo, en `Formula/perfeckcode.rb`, y commiteando.
3. Validar antes de push (si hay Homebrew disponible):

   ```bash
   brew audit --strict Formula/perfeckcode.rb
   brew install --build-from-source ./Formula/perfeckcode.rb && brew test perfeckcode
   ```

Para actualizar a una versión nueva repetir el relleno (sección anterior) y
subir el commit al tap. No es necesario borrar la fórmula anterior: Homebrew
resuelve por `version` del archivo vigente en `main`.

## Comandos para el usuario (vía tap)

```bash
# Instalación
brew install tontojil/perfeckcode/perfeckcode

# Actualización (y en general `brew upgrade` actualiza todo lo instalado)
brew upgrade perfeckcode
# o forzando solo esta fórmula:
brew upgrade tontojil/perfeckcode/perfeckcode
```

## Notas

- La fórmula declara `test do` que ejecuta `perfeckcode version` y comprueba
  que la salida contiene la versión de la fórmula; es la validación que
  Homebrew corre con `brew test`.
- El binario es estático (`CGO_ENABLED=0`), así que la fórmula no declara
  dependencias del sistema.
- Sin firma/notarización: GoReleaser no firma artefactos (no hay claves); la
  integridad va por `checksums.txt`.
- Validación por CI: el job `homebrew` de `.github/workflows/ci.yml`
  ejecuta la fórmula en `macos-latest` (Homebrew preinstalado) en cada
  PR/push a develop/main: crea un tap local dentro del runner con la copia
  de este directorio, corre `brew audit --strict --formula`, verifica los
  cuatro digests contra el `checksums.txt` del release fijado (descarga los
  cuatro assets y los hashea), hace `brew install` + `perfeckcode version`
  y `brew test`. El job falla si la fórmula y el release publicado se
  desalinean (404, digest distinto, versión sin release): ese es su
  objetivo, y no se elimina para ponerlo verde. En el runner (arm64) el
  camino nativo de `brew install` es `darwin_arm64`; los otros tres digests
  se prueban por descarga+hash, no con `brew install`. Este repositorio
  sigue sin poder ejecutar `brew` localmente (Windows).
