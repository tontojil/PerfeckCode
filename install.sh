#!/usr/bin/env bash
# Instalador PerfeckCode (macOS/Linux). Compila el binario Go y delega en el:
# el binario respalda cada destino como .backup-<fecha> antes de copiar
# (mismo contrato que el instalador bash original) y nunca pisa settings.json.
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
trap 'case "${BIN_DIR:-}" in "$REPO"/.perfeckcode-bin.*|"${TMPDIR:-/tmp}"/perfeckcode-bin.*) [ -d "$BIN_DIR" ] && rm -rf "$BIN_DIR" ;; esac; true' EXIT
# El dir elegido debe ser ejecutable (un /tmp con noexec daría Permission
# denied al correr el binario): se prueba con un script trivial.
printf '#!/bin/sh\nexit 0\n' > "$BIN_DIR/.exec-test"
chmod +x "$BIN_DIR/.exec-test"
if ! "$BIN_DIR/.exec-test" 2>/dev/null; then
  echo "ERROR: el directorio temporal $BIN_DIR no permite ejecutar binarios (¿montado con noexec?). Instale en un directorio ejecutable o use el binario de Releases." >&2
  exit 1
fi
rm -f "$BIN_DIR/.exec-test"
if ! (cd "$REPO" && go build -o "$BIN" ./cmd/perfeckcode); then
  echo "ERROR: 'go build' fallo; revise la salida anterior." >&2
  exit 1
fi
if [ -n "$HOME_ARG" ]; then
  "$BIN" install --version "$VERSION" --home "$HOME_ARG"
else
  "$BIN" install --version "$VERSION"
fi
