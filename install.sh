#!/usr/bin/env bash
# Instalador PerfeckCode (macOS/Linux). Compila el binario Go y delega en el.
# Uso V1 = opencode actual: bash install.sh
# Uso V2 (OpenCode 2.0):    bash install.sh --v2
# Requiere Go en PATH, o use el binario de un release: perfeckcode install --version v1|v2
set -euo pipefail
SRC="${BASH_SOURCE[0]:-$0}"
REPO="$(cd "$(dirname "$SRC")" && pwd)"
VERSION="v1"
HOME_ARG=""
while [ $# -gt 0 ]; do
  case "$1" in
    --v2) VERSION="v2" ;;
    --home)
      HOME_ARG="${2:?--home requiere un directorio}"
      case "$HOME_ARG" in -*) echo "ERROR: --home requiere una ruta, no '$HOME_ARG'" >&2; exit 1 ;; esac
      shift ;;
    *) echo "ERROR: argumento no reconocido: $1 (use --v2 o --home DIR)" >&2; exit 1 ;;
  esac
  shift
done

if ! command -v go >/dev/null 2>&1; then
  echo "ERROR: Go no esta en PATH. Instálelo (https://go.dev/dl) o descargue el binario desde Releases y ejecute: perfeckcode install" >&2
  exit 1
fi

# El binario temporal va bajo el repo, no en $TMPDIR: /tmp suele montarse
# con noexec y la ejecución posterior fallaría sin mensaje claro.
BIN_DIR="$(mktemp -d "$REPO/.perfeckcode-bin.XXXXXX" 2>/dev/null || mktemp -d "${TMPDIR:-/tmp}/perfeckcode-bin.XXXXXX")"
BIN="$BIN_DIR/perfeckcode"
trap 'rm -rf "$BIN_DIR"' EXIT
(cd "$REPO" && go build -o "$BIN" ./cmd/perfeckcode)
if [ -n "$HOME_ARG" ]; then
  "$BIN" install --version "$VERSION" --home "$HOME_ARG"
else
  "$BIN" install --version "$VERSION"
fi
