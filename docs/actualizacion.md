# Actualización de perfeckcode

El binario `perfeckcode` se actualiza a sí mismo con el comando `upgrade`,
en Windows, Linux y macOS. Es la ruta "de un clic": no hace falta volver a
clonar el repositorio ni recompilar.

> **Estado del release (honesto):** hay releases publicados en GitHub (el
> primero fue `v0.1.0`), así que la ruta de un clic está disponible; compilar
> e instalar desde el repositorio con los scripts `install.sh` / `install.ps1`
> sigue siendo una alternativa.

## Cómo funciona

```bash
perfeckcode upgrade
```

1. Consulta la última release publicada en GitHub
   (`https://api.github.com/repos/tontojil/PerfeckCode/releases/latest`)
   con la API de releases.
2. Selecciona el artefacto para tu plataforma según el naming que fija
   `.goreleaser.yaml`: `perfeckcode_<os>_<arch>.tar.gz`, o
   `perfeckcode_<os>_<arch>.zip` en Windows.
3. Descarga el artefacto **y también `checksums.txt`** y verifica el
   sha256 del artefacto **antes de extraer nada**. Si la suma no
   coincide, aborta sin escribir el binario y nombra **ambas sumas** (la
   descargada y la esperada).
4. Extrae **únicamente el binario** (`perfeckcode`, o `perfeckcode.exe`
   en Windows) del artefacto. Se rechazan miembros con rutas absolutas,
   con `..` (traversal) o cualquier miembro ajeno al binario. Los únicos
   extras tolerados — y sin extraer — son `README.md` y `LICENSE`, que
   GoReleaser embebe en cada artefacto.
5. Reemplaza el ejecutable en ejecución de forma atómica: escribe el
   binario nuevo en un temporal junto al destino, lo sincroniza a disco
   (`fsync`) y lo mueve con `rename`.

### Flags

| Flag | Efecto |
|---|---|
| `--check` | Informa la versión actual y la última publicada y no escribe nada. |
| `--version vX.Y.Z` | Fija la versión destino (p. ej. para volver a una anterior). |
| `--force` | Permite reinstalar la misma versión o degradar a una anterior. |

- Si la versión instalada ya es la más reciente, el comando lo informa y
  termina sin cambios (exit 0).
- Si la versión actual es `dev` (binario compilado del código fuente sin
  `-ldflags`), no hay versión comparable: el comando lo informa y exige
  `--force` para reemplazar el binario de todas formas.

## Qué verifica — y qué no

Los artefactos se verifican por **suma de comprobación sha256** contra el
`checksums.txt` que publica GoReleaser con cada release. Además, cada artefacto
del release (archives, `checksums.txt` y los binarios por plataforma) lleva una
**attestation de build provenance** (estándar SLSA, firmada por GitHub vía OIDC
desde el propio workflow `release.yml`; sin clave privada ni secreto que rotar).
Se verifica con:

```bash
gh attestation verify <archivo> --repo tontojil/PerfeckCode
```

Checksum y attestation no responden la misma pregunta: el **checksum** detecta
descargas corruptas o truncadas; la **attestation** prueba **procedencia** — qué
workflow, commit y repositorio produjeron el archivo — incluida la del propio
`checksums.txt`. Si el paso de attestation falla, los artefactos del release se
publican igual, pero el job del workflow **falla en rojo** y la provenance
ausente queda visible. Un `gh attestation verify` que falla puede significar
que la attestation no se produjo o que el archivo no salió de este repositorio:
la diferencia se ve comprobando si la corrida del workflow de release estuvo
verde. 

## La copia previa: `<exe>.previous-<versión>`

Antes de reemplazar el binario, el comando guarda una copia del binario
anterior junto al ejecutable, con el nombre
`<exe>.previous-<versión>` (p. ej. `perfeckcode.previous-v1.2.3`). La
retención es la misma idea del instalador: se conservan **5 copias** y se
eliminan siempre las más viejas; la poda se informa en la salida.

### Nota para Windows

Windows no permite sobrescribir el archivo de un ejecutable en
ejecución. El reemplazo mueve el binario actual a `<exe>.old`, entra el
nuevo en su lugar, e intenta borrar el `.old` inmediatamente y en la
siguiente ejecución de `upgrade` (mientras el proceso anterior vive, el
archivo no se puede eliminar). Si queda un `<exe>.old`, se limpia en la
próxima actualización.

## Limitación: instalado por un gestor de paquetes

Si el ejecutable no es modificable — típico cuando lo instaló un gestor
de paquetes o Homebrew — el comando **no intenta ningún workaround** y
**no imprime un falso éxito**: informa la causa, indica que no se escribió
nada, y muestra el comando exacto a usar en su lugar:

- **Homebrew**: `brew upgrade perfeckcode`
- **Script del repositorio**: ejecutar de nuevo `./install.sh`
  (macOS/Linux) o `install.ps1` (Windows) desde una copia actualizada del
  repositorio.

### Vía Homebrew

Si instaló con el tap `tontojil/homebrew-perfeckcode`, la actualización es
`brew upgrade perfeckcode`. Tenga en cuenta una propiedad real de los taps:
Homebrew solo ve una versión nueva cuando la fórmula del tap cambia su campo
`version` — publicar el release en GitHub no basta. Hay que rellenar
`packaging/homebrew/perfeckcode.rb` con la versión y los digests nuevos y
copiarla a `Formula/perfeckcode.rb` del tap (procedimiento en
`packaging/homebrew/README.md`); hasta entonces, `brew upgrade` repite la
versión que ya tiene.

## Copia de seguridad y reversión

La reversión manual es simple: renombrar la copia
`<exe>.previous-<versión>` sobre el ejecutable actual.
`perfeckcode version` confirma siempre qué binario quedó en marcha.

## Sin conexión

`upgrade` necesita acceso a `api.github.com`. Sin red, el comando aborta
con el error de la consulta; no hay modo offline: la alternativa es
compilar e instalar desde el repositorio con los scripts `install.sh` /
`install.ps1`.
