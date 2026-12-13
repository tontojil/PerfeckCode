#!/usr/bin/env bash
# Pruebas de install.sh (resolucion de plataforma, asset y destino).
#
# Todo corre con --dry-run y --version fija: NUNCA se descarga ni se instala
# nada. Solo el bloque opcional de red resuelve el ultimo release publicado
# (una peticion HTTP); si no hay red, se avisa y se ejercita solo la logica
# de resolucion. Nunca se simula una descarga.
#
# Uso: bash scripts/test-installers.sh
set -uo pipefail
DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PASS=0
FAIL=0
TMPROOT="$(mktemp -d "${TMPDIR:-/tmp}/perfeckcode-test.XXXXXX")"
trap 'rm -rf "$TMPROOT"' EXIT

ok() { PASS=$((PASS + 1)); printf 'ok   %s\n' "$1"; }
no() { FAIL=$((FAIL + 1)); printf 'FALLO %s\n' "$1" >&2; }

check_has_re() { # check_has_re <desc> <regex> <salida>
  if printf '%s\n' "$3" | grep -Eq -- "$2"; then ok "$1"; else no "$1 (no aparecio la regexp: $2)"; fi
}
check_has_fixed() { # check_has_fixed <desc> <texto-literal> <salida>
  if printf '%s\n' "$3" | grep -Fq -- "$2"; then ok "$1"; else no "$1 (no aparecio: $2)"; fi
}
check_exit_nonzero() { # check_exit_nonzero <desc> <rc> <salida>
  if [ "$2" -ne 0 ]; then
    ok "$1"
  else
    no "$1 (codigo de salida 0; salida: $3)"
  fi
}

run_dry() { # run_dry <os> <arch> [args extra] -> salida; rc en $?
  local os="$1" arch="$2"
  shift 2
  local bin="$TMPROOT/bin-$os-$arch"
  PERFECKCODE_OS="$os" PERFECKCODE_ARCH="$arch" PERFECKCODE_BIN_DIR="$bin" \
    bash "$DIR/install.sh" --dry-run --version v0.0.0-test "$@"
}

# --- 1. Resolucion de asset y destino por combinacion soportada -----------
for combo in "linux amd64 perfeckcode_linux_amd64.tar.gz" \
             "linux arm64 perfeckcode_linux_arm64.tar.gz" \
             "darwin amd64 perfeckcode_darwin_amd64.tar.gz" \
             "darwin arm64 perfeckcode_darwin_arm64.tar.gz"; do
  # shellcheck disable=SC2086
  set -- $combo
  os="$1" arch="$2" asset="$3"
  out="$(run_dry "$os" "$arch")"
  rc=$?
  if [ "$rc" -eq 0 ]; then
    ok "$os/$arch: dry-run exitoso"
  else
    no "$os/$arch: dry-run fallo (rc=$rc): $out"
    continue
  fi
  check_has_fixed "$os/$arch: resuelve el asset correcto" "$asset" "$out"
  check_has_fixed "$os/$arch: URL del asset correcta" \
    "releases/download/v0.0.0-test/$asset" "$out"
  check_has_fixed "$os/$arch: URL de checksums.txt" \
    "releases/download/v0.0.0-test/checksums.txt" "$out"
  check_has_fixed "$os/$arch: destino es el bin dir indicado" \
    "destino=$TMPROOT/bin-$os-$arch" "$out"
  check_has_re "$os/$arch: anuncia verificacion SHA-256" 'SHA-256' "$out"
  check_has_fixed "$os/$arch: ejecutaria perfeckcode install --version v1" \
    "perfeckcode install --version v1" "$out"
done

# --- 2. Alias de deteccion (valores estilo uname) -------------------------
out="$(run_dry Linux x86_64)"
check_has_fixed "Linux/x86_64 normaliza a linux/amd64" 'perfeckcode_linux_amd64.tar.gz' "$out"
out="$(run_dry Darwin aarch64)"
check_has_fixed "Darwin/aarch64 normaliza a darwin/arm64" 'perfeckcode_darwin_arm64.tar.gz' "$out"

# --- 3. Plataformas no soportadas abortan con mensaje claro ---------------
out="$(run_dry freebsd amd64 2>&1)"
rc=$?
check_exit_nonzero "SO no soportado (freebsd) aborta" "$rc" "$out"
check_has_re "mensaje de SO no soportado" 'no soportado' "$out"
out="$(run_dry linux s390x 2>&1)"
rc=$?
check_exit_nonzero "arquitectura no soportada (s390x) aborta" "$rc" "$out"
check_has_re "mensaje de arquitectura no soportada" 'no soportada' "$out"

# --- 4. Validacion de --version ------------------------------------------
out="$(PERFECKCODE_OS=linux PERFECKCODE_ARCH=amd64 bash "$DIR/install.sh" --dry-run --version 1.2 2>&1)"
rc=$?
check_exit_nonzero "--version sin formato vX.Y.Z aborta" "$rc" "$out"
check_has_re "mensaje de --version invalido" 'vX\.Y\.Z' "$out"

# --- 5. Estructura: pipe-safe y sin comandos prohibidos -------------------
if bash -n "$DIR/install.sh" 2>&1; then
  ok "install.sh: sintaxis bash -n valida"
else
  no "install.sh: bash -n reporto errores"
fi
if grep -Fq 'set -euo pipefail' "$DIR/install.sh"; then
  ok "install.sh: usa set -euo pipefail"
else
  no "install.sh: falta set -euo pipefail"
fi
if grep -En '(^|[^[:alnum:]_-])(sudo|eval)([^[:alnum:]_-]|$)' "$DIR/install.sh" >/dev/null 2>&1; then
  no "install.sh: contiene sudo o eval"
else
  ok "install.sh: no usa sudo ni eval"
fi
if grep -Eq '\$\{?BASH_SOURCE\{?\[0\]\}?\$?' "$DIR/install.sh" \
  && ! grep -q 'from_source_flow' "$DIR/install.sh"; then
  no "install.sh: usa BASH_SOURCE fuera de --from-source"
else
  ok "install.sh: BASH_SOURCE solo alcanza a --from-source"
fi

# --- 6. Red (opcional): resolucion del ultimo release ---------------------
# Nunca descarga el asset en las pruebas: con releases publicados, el
# dry-run resuelve el tag del ultimo release con una peticion HTTP.
HTTP_RESULT=""
if command -v curl >/dev/null 2>&1; then
  HTTP_RESULT="$(curl -sSL -o /dev/null -w '%{http_code} %{url_effective}' --max-time 10 "https://github.com/tontojil/PerfeckCode/releases/latest" 2>/dev/null)"
fi
HTTP_CODE="${HTTP_RESULT%% *}"
HTTP_URL="${HTTP_RESULT#* }"
case "${HTTP_CODE:-0}" in
  200)
    case "${HTTP_URL:-}" in
      */releases/tag/*)
        out="$(PERFECKCODE_OS=linux PERFECKCODE_ARCH=amd64 bash "$DIR/install.sh" --dry-run 2>&1)"
        rc=$?
        if [ "$rc" -eq 0 ]; then
          ok "con red: dry-run resuelve el ultimo release"
          check_has_re "con red: el tag tiene formato vX.Y.Z" 'v[0-9]+\.[0-9]+\.[0-9]+' "$out"
        else
          no "con red: dry-run fallo (rc=$rc): $out"
        fi
        ;;
      *)
        echo "aviso: no hay releases publicados todavia (releases/latest redirige a $HTTP_URL): se ejercita solo la logica de resolucion; la resolucion del ultimo release se probara cuando exista el primero."
        ;;
    esac
    ;;
  404)
    echo "aviso: no hay releases publicados todavia (releases/latest responde 404): se ejercita solo la logica de resolucion; la resolucion del ultimo release se probara cuando exista el primero."
    ;;
  *)
    echo "aviso: sin acceso a la red a github.com: se ejercita solo la logica de resolucion (ninguna prueba descarga nada de todos modos)."
    ;;
esac

printf '\nresultado: %d ok, %d fallos\n' "$PASS" "$FAIL"
[ "$FAIL" -eq 0 ] || exit 1
