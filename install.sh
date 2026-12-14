#!/usr/bin/env bash
# Instalador PerfeckCode (macOS/Linux).
#
# Modo por defecto (no requiere Go): descarga el binario de un release
# publicado, verifica su SHA-256 contra checksums.txt del release y lo
# instala en $HOME/.local/bin (o $PERFECKCODE_BIN_DIR). Un checksum que no
# coincida aborta mostrando el hash esperado y el obtenido. Es seguro por
# pipe:
#
#   curl -fsSL https://raw.githubusercontent.com/tontojil/PerfeckCode/main/install.sh | bash
#
# El modo por pipe no lee stdin, no depende de $0 ni de BASH_SOURCE (salvo
# --from-source, que exige un checkout), nunca eleva privilegios ni ejecuta
# texto descargado, y todo lo descargado va a un directorio temporal
# (mktemp -d) que se borra al salir (trap EXIT).
#
# Modo --from-source: compila el binario con Go desde el checkout que
# contiene este script y delega en `perfeckcode install`. Requiere Go en
# PATH y conserva --v2 y --home. El binario respalda cada destino como
# .backup-<fecha> antes de copiar y nunca pisa settings.json (contrato del
# instalador Go).
#
# Uso:
#   install.sh [--version vX.Y.Z] [--bin-dir DIR] [--v2] [--home DIR]
#              [--from-source] [--dry-run] [--allow-root]
#
# Hooks de prueba (scripts/test-installers.sh): PERFECKCODE_OS y
# PERFECKCODE_ARCH sobrescriben la deteccion de plataforma, y
# PERFECKCODE_DOWNLOAD_BASE apunta la descarga a una base de URLs distinta
# (un fixture local, sin red). Existe solo para pruebas: sin la variable el
# comportamiento es identico, y NUNCA omite verify_checksum (el asset baja
# de la misma base y se verifica contra su checksums.txt).

set -euo pipefail

REPO_SLUG="tontojil/PerfeckCode"
BINARY="perfeckcode"
# Base de URLs del release. PERFECKCODE_DOWNLOAD_BASE es un hook de prueba
# (scripts/test-installers.sh): redirige las descargas a un fixture local
# sin desactivar la verificacion (verify_checksum sigue corriendo contra el
# checksums.txt de esa misma base). Sin la variable, el valor es el de
# siempre.
RELEASE_BASE="${PERFECKCODE_DOWNLOAD_BASE:-https://github.com/${REPO_SLUG}/releases}"

PROFILE="v1"
HOME_ARG=""
BIN_DIR=""
REQ_VERSION=""
FROM_SOURCE=0
DRY_RUN=0
ALLOW_ROOT=0
OS=""
ARCH=""
TMPROOT=""
SRC_BIN_DIR=""

die() { printf 'ERROR: %s\n' "$*" >&2; exit 1; }

usage() {
  cat <<'EOF'
Instalador PerfeckCode (macOS/Linux)

Uso: install.sh [opciones]

  --version vX.Y.Z  Instala ese release concreto (por defecto: el ultimo publicado)
  --bin-dir DIR     Directorio de instalacion del binario
                    (por defecto: $PERFECKCODE_BIN_DIR o $HOME/.local/bin)
  --v2              Perfil OpenCode 2.0 (por defecto: v1) para `perfeckcode install`
  --home DIR        Directorio base para `perfeckcode install` (reenviado)
  --from-source     Compila el binario con Go desde este checkout (requiere Go)
  --dry-run         Muestra que descargaria y donde instalaria, sin hacer nada
  --allow-root      Permite la instalacion cuando se ejecuta como root
  -h, --help        Muestra esta ayuda

Ejemplos:
  curl -fsSL https://raw.githubusercontent.com/tontojil/PerfeckCode/main/install.sh | bash
  bash install.sh --version v1.2.3
  bash install.sh --from-source --v2 --home /tmp/perfeck-test
EOF
}

fetch() { # fetch URL DESTINO   (DESTINO '-' = stdout)
  local url="$1" dest="$2"
  if command -v curl >/dev/null 2>&1; then
    if [ "$dest" = "-" ]; then
      curl -fsSL "$url"
    else
      curl -fsSL -o "$dest" "$url"
    fi
  elif command -v wget >/dev/null 2>&1; then
    if [ "$dest" = "-" ]; then
      wget -qO- "$url"
    else
      wget -qO "$dest" "$url"
    fi
  else
    die "se necesita curl o wget para descargar el release."
  fi
}

resolve_latest() { # imprime el tag del ultimo release publicado
  if command -v curl >/dev/null 2>&1; then
    local final tag
    # La redireccion de /releases/latest termina en .../tag/vX.Y.Z
    if final="$(curl -fsSIL -o /dev/null -w '%{url_effective}' "${RELEASE_BASE}/latest")"; then
      tag="${final##*/tag/}"
      if [ -n "$tag" ] && [ "$tag" != "$final" ]; then
        printf '%s' "$tag"
        return 0
      fi
    fi
  fi
  # Fallback: API de GitHub, sin depender de jq.
  local body tag
  if ! body="$(fetch "${GITHUB_API:-https://api.github.com}/repos/${REPO_SLUG}/releases/latest" -)"; then
    die "no se pudo resolver el ultimo release publicado. Pase --version vX.Y.Z o revise la conexion."
  fi
  tag="$(printf '%s' "$body" | sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)"
  [ -n "$tag" ] || die "no se pudo resolver el ultimo release publicado. Pase --version vX.Y.Z."
  printf '%s' "$tag"
}

detect_platform() {
  local raw_os raw_arch
  raw_os="${PERFECKCODE_OS:-$(uname -s)}"
  raw_arch="${PERFECKCODE_ARCH:-$(uname -m)}"
  case "$raw_os" in
    Linux|linux) OS="linux" ;;
    Darwin|darwin) OS="darwin" ;;
    *) die "SO no soportado: '$raw_os'. Este instalador cubre linux y darwin; en Windows use install.ps1." ;;
  esac
  case "$raw_arch" in
    x86_64|amd64|AMD64) ARCH="amd64" ;;
    aarch64|arm64|ARM64) ARCH="arm64" ;;
    *) die "arquitectura no soportada: '$raw_arch'. Soportadas: x86_64/amd64 y aarch64/arm64." ;;
  esac
}

sha256_of() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | awk '{print $1}'
  elif command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | awk '{print $1}'
  elif command -v openssl >/dev/null 2>&1; then
    openssl dgst -sha256 -r "$1" | awk '{print $1}'
  else
    die "no hay sha256sum, shasum ni openssl para verificar el checksum del release."
  fi
}

verify_checksum() { # verify_checksum <archivo> <asset> <checksums.txt>
  local file="$1" asset="$2" sums="$3" expected actual count
  count="$(awk -v f="$asset" '$2 == f {n++} END {print n+0}' "$sums")"
  [ "$count" = "1" ] || die "checksums.txt no contiene exactamente una entrada para $asset (encontradas: $count)."
  expected="$(awk -v f="$asset" '$2 == f {print $1}' "$sums")"
  actual="$(sha256_of "$file")"
  if [ "$(printf '%s' "$expected" | tr '[:upper:]' '[:lower:]')" != "$(printf '%s' "$actual" | tr '[:upper:]' '[:lower:]')" ]; then
    echo "ERROR: el checksum SHA-256 no coincide para $asset." >&2
    echo "  esperado: $expected" >&2
    echo "  obtenido: $actual" >&2
    echo "Abortando: el archivo descargado no es el publicado en el release." >&2
    exit 1
  fi
}

path_hint() {
  case ":$PATH:" in
    *":$BIN_DIR:"*) return 0 ;;
  esac
  echo "AVISO: $BIN_DIR no esta en su PATH. Agregue esta linea a su ~/.bashrc o ~/.zshrc:"
  echo "  export PATH=\"$BIN_DIR:\$PATH\""
}

run_installer() { # run_installer <ruta-del-binario>
  local bin_path="$1" rc=0
  local args=(install --version "$PROFILE")
  if [ -n "$HOME_ARG" ]; then
    args+=(--home "$HOME_ARG")
  fi
  if "$bin_path" "${args[@]}"; then
    :
  else
    rc=$?
    echo "ERROR: '${BINARY} install' fallo (codigo $rc)." >&2
    exit "$rc"
  fi
}

from_source_flow() {
  # Requiere un checkout: por pipe no hay script en disco, asi que solo se
  # usa BASH_SOURCE cuando apunta a un archivo real con go.mod al lado.
  local src="${BASH_SOURCE[0]:-$0}" repo="" dir="" bin=""
  if [ -f "$src" ]; then
    if dir="$(cd "$(dirname "$src")" && pwd)" && [ -f "$dir/go.mod" ]; then
      repo="$dir"
    fi
  fi
  if [ -z "$repo" ]; then
    die "--from-source requiere un checkout del repositorio: clone el repo y ejecute 'bash install.sh --from-source' desde su raiz (no funciona por pipe)."
  fi
  if ! command -v go >/dev/null 2>&1; then
    echo "ERROR: Go no esta en PATH. Instalelo (https://go.dev/dl) o use el instalador de release (comportamiento por defecto de este script)." >&2
    exit 1
  fi
  # El binario temporal va bajo el repo, no en $TMPDIR: /tmp suele montarse
  # con noexec y la ejecucion posterior fallaria sin mensaje claro.
  SRC_BIN_DIR="$(mktemp -d "$repo/.perfeckcode-bin.XXXXXX" 2>/dev/null || mktemp -d "${TMPDIR:-/tmp}/perfeckcode-bin.XXXXXX")"
  bin="$SRC_BIN_DIR/$BINARY"
  # El dir elegido debe ser ejecutable (un /tmp con noexec daria Permission
  # denied al correr el binario): se prueba con un script trivial.
  printf '#!/bin/sh\nexit 0\n' > "$SRC_BIN_DIR/.exec-test"
  chmod +x "$SRC_BIN_DIR/.exec-test"
  if ! "$SRC_BIN_DIR/.exec-test" 2>/dev/null; then
    echo "ERROR: el directorio temporal $SRC_BIN_DIR no permite ejecutar binarios (¿montado con noexec?). Instale en un directorio ejecutable." >&2
    exit 1
  fi
  rm -f "$SRC_BIN_DIR/.exec-test"
  if [ "$DRY_RUN" -eq 1 ]; then
    echo "dry-run: modo --from-source"
    echo "dry-run: repo=$repo"
    echo "dry-run: compilaria con: go build -o $bin ./cmd/perfeckcode"
    echo "dry-run: temporal=$SRC_BIN_DIR (se borra al salir)"
    echo "dry-run: despues de compilar se ejecutaria: ${BINARY} install --version ${PROFILE}${HOME_ARG:+ --home $HOME_ARG}"
    exit 0
  fi
  echo "Compilando con Go desde $repo ..."
  if ! (cd "$repo" && go build -o "$bin" ./cmd/perfeckcode); then
    echo "ERROR: 'go build' fallo; revise la salida anterior." >&2
    exit 1
  fi
  run_installer "$bin"
}

release_flow() { # release_flow <version>
  local version="$1" asset asset_url sums_url run_cmd
  asset="${BINARY}_${OS}_${ARCH}.tar.gz"
  asset_url="${RELEASE_BASE}/download/${version}/${asset}"
  sums_url="${RELEASE_BASE}/download/${version}/checksums.txt"
  run_cmd="${BINARY} install --version ${PROFILE}"
  if [ -n "$HOME_ARG" ]; then
    run_cmd="$run_cmd --home $HOME_ARG"
  fi

  if [ "$DRY_RUN" -eq 1 ]; then
    echo "dry-run: SO=$OS ARCH=$ARCH"
    echo "dry-run: release=$version"
    echo "dry-run: asset=$asset"
    echo "dry-run: url=$asset_url"
    echo "dry-run: checksums=$sums_url (se verifica el SHA-256 del asset antes de extraer)"
    echo "dry-run: destino=$BIN_DIR"
    echo "dry-run: despues de copiar (chmod 0755) se ejecutaria: $run_cmd"
    exit 0
  fi

  TMPROOT="$(mktemp -d "${TMPDIR:-/tmp}/perfeckcode-install.XXXXXX")"
  echo "Descargando checksums: $sums_url"
  fetch "$sums_url" "$TMPROOT/checksums.txt" || die "no se pudo descargar checksums.txt del release $version."
  echo "Descargando asset: $asset_url"
  fetch "$asset_url" "$TMPROOT/$asset" || die "no se pudo descargar $asset del release $version."
  verify_checksum "$TMPROOT/$asset" "$asset" "$TMPROOT/checksums.txt"
  echo "Checksum SHA-256 verificado contra checksums.txt."
  # Extrae solo el binario: el archive tambien trae README.md y LICENSE.
  tar -xzf "$TMPROOT/$asset" -C "$TMPROOT" "$BINARY" || die "no se pudo extraer $BINARY desde $asset."
  [ -f "$TMPROOT/$BINARY" ] || die "$asset no contiene $BINARY."
  mkdir -p "$BIN_DIR" || die "no se pudo crear $BIN_DIR."
  cp "$TMPROOT/$BINARY" "$BIN_DIR/$BINARY"
  chmod 0755 "$BIN_DIR/$BINARY"
  echo "Instalado: $BIN_DIR/$BINARY"
  path_hint
  run_installer "$BIN_DIR/$BINARY"
}

cleanup() {
  if [ -n "$TMPROOT" ] && [ -d "$TMPROOT" ]; then rm -rf "$TMPROOT"; fi
  if [ -n "$SRC_BIN_DIR" ] && [ -d "$SRC_BIN_DIR" ]; then rm -rf "$SRC_BIN_DIR"; fi
}
trap cleanup EXIT

while [ $# -gt 0 ]; do
  case "$1" in
    --version)
      [ $# -ge 2 ] || die "--version requiere un valor (vX.Y.Z)"
      REQ_VERSION="$2"
      shift
      ;;
    --bin-dir)
      [ $# -ge 2 ] || die "--bin-dir requiere un directorio"
      BIN_DIR="$2"
      shift
      ;;
    --home)
      [ $# -ge 2 ] || die "--home requiere un directorio"
      HOME_ARG="$2"
      case "$HOME_ARG" in -*) die "--home requiere una ruta, no '$HOME_ARG'" ;; esac
      shift
      ;;
    --v2) PROFILE="v2" ;;
    --v1) PROFILE="v1" ;;
    --from-source) FROM_SOURCE=1 ;;
    --dry-run) DRY_RUN=1 ;;
    --allow-root) ALLOW_ROOT=1 ;;
    -h|--help) usage; exit 0 ;;
    *) die "argumento no reconocido: $1 (vea --help)" ;;
  esac
  shift
done

if [ -n "$REQ_VERSION" ]; then
  printf '%s' "$REQ_VERSION" | grep -Eq '^v[0-9]+(\.[0-9]+){1,3}([-+][0-9A-Za-z.-]+)?$' \
    || die "--version espera vX.Y.Z (ej. v1.2.3), recibido: '$REQ_VERSION'"
fi

: "${HOME:?}"
if [ -z "$BIN_DIR" ]; then
  BIN_DIR="${PERFECKCODE_BIN_DIR:-$HOME/.local/bin}"
fi

# La instalacion real no corre como root sin permiso explicito (nunca
# eleva: solo se negativa a seguir). El dry-run no requiere permisos.
if [ "$DRY_RUN" -eq 0 ] && [ "$(id -u)" -eq 0 ] && [ "$ALLOW_ROOT" -eq 0 ]; then
  die "no se permite instalar como root por seguridad. Pase --allow-root para forzarlo."
fi

detect_platform

if [ "$FROM_SOURCE" -eq 1 ]; then
  from_source_flow
else
  VERSION="$REQ_VERSION"
  if [ -z "$VERSION" ]; then
    VERSION="$(resolve_latest)"
  fi
  release_flow "$VERSION"
fi
