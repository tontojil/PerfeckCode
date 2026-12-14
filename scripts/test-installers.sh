#!/usr/bin/env bash
# Pruebas de install.sh (resolucion de plataforma, asset y destino, y la
# ruta real de descarga + verificacion del checksum).
#
# Las secciones 1-5 corren con --dry-run y --version fija: NUNCA descargan
# ni instalan nada. La seccion 6 ejercita la ruta real (descarga ->
# verify_checksum -> extraccion -> instalacion) contra un release falso
# local via PERFECKCODE_DOWNLOAD_BASE + URLs file://, SIN red: nunca toca
# github.com. Solo el bloque opcional de red final resuelve el ultimo
# release publicado (una peticion HTTP); si no hay red, se avisa y se
# ejercita solo la logica de resolucion.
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

# --- 6. Ruta real de descarga + verificacion del checksum (sin red) -------
# PERFECKCODE_DOWNLOAD_BASE (hook de prueba de install.sh) apunta la
# descarga a un release falso local via file://: ejercita la ruta real
# (descarga -> verify_checksum -> extraccion -> instalacion) sin red. Cada
# caso aserta el codigo de salida, el mensaje exacto y que el binario (no)
# quedo instalado.
if ! command -v curl >/dev/null 2>&1 && ! command -v wget >/dev/null 2>&1; then
  echo "aviso: sin curl ni wget: se omite la seccion de verificacion de checksum."
else
  FIX="$TMPROOT/release-fixture"
  mkdir -p "$FIX"
  case "$(uname -s)" in
    *CYGWIN*|*MSYS*|*MINGW*) FIX_URLBASE="file://$(cygpath -m "$FIX")" ;;
    *) FIX_URLBASE="file://$FIX" ;;
  esac
  # sha256_file <archivo>: mismo fallback que install.sh (sha256sum/shasum/openssl).
  sha256_file() {
    if command -v sha256sum >/dev/null 2>&1; then
      sha256sum "$1" | awk '{print $1}'
    elif command -v shasum >/dev/null 2>&1; then
      shasum -a 256 "$1" | awk '{print $1}'
    else
      openssl dgst -sha256 -r "$1" | awk '{print $1}'
    fi
  }
  # Binario falso: registra sus argumentos en $PERFECKCODE_TEST_CALL_LOG y
  # sale 0 (simula la delegacion en `perfeckcode install`).
  CALL_LOG="$TMPROOT/llamadas-fixture.log"
  : > "$CALL_LOG"
  printf '#!/bin/sh\nprintf "%%s\\n" "$*" >> "$PERFECKCODE_TEST_CALL_LOG"\n' > "$FIX/perfeckcode"
  chmod +x "$FIX/perfeckcode"
  ASSET="perfeckcode_linux_amd64.tar.gz"
  tar -czf "$FIX/asset.tgz" -C "$FIX" perfeckcode
  REAL_HASH="$(sha256_file "$FIX/asset.tgz")"
  mk_release() { # mk_release <version> <linea-unica-de-checksums.txt>
    # Layout del release: <base>/download/<version>/<asset|checksums.txt>.
    mkdir -p "$FIX/download/$1"
    cp "$FIX/asset.tgz" "$FIX/download/$1/$ASSET"
    printf '%s\n' "$2" > "$FIX/download/$1/checksums.txt"
  }
  run_release() { # run_release <bindir> <version> -> salida; rc en $?
    PERFECKCODE_TEST_CALL_LOG="$CALL_LOG" PERFECKCODE_OS=linux PERFECKCODE_ARCH=amd64 \
      PERFECKCODE_BIN_DIR="$1" PERFECKCODE_DOWNLOAD_BASE="$FIX_URLBASE" \
      bash "$DIR/install.sh" --version "$2" 2>&1
  }

  # (a) checksum correcto: instala y delega en `perfeckcode install`.
  mk_release v0.0.0-ok "$REAL_HASH  $ASSET"
  : > "$CALL_LOG"
  out="$(run_release "$FIX/bin-ok" v0.0.0-ok)"
  rc=$?
  if [ "$rc" -eq 0 ]; then
    ok "checksum ok: instala con exito"
  else
    no "checksum ok: fallo (rc=$rc): $out"
  fi
  check_has_fixed "checksum ok: apunta la descarga a la base local" "$FIX_URLBASE" "$out"
  check_has_fixed "checksum ok: anuncia verificacion exitosa" \
    "Checksum SHA-256 verificado contra checksums.txt." "$out"
  check_has_fixed "checksum ok: instala el binario en el bin dir" \
    "Instalado: $FIX/bin-ok/perfeckcode" "$out"
  if [ -x "$FIX/bin-ok/perfeckcode" ]; then
    ok "checksum ok: el binario quedo ejecutable"
  else
    no "checksum ok: el binario no quedo ejecutable en $FIX/bin-ok"
  fi
  check_has_fixed "checksum ok: delego en perfeckcode install --version v1" \
    "install --version v1" "$(cat "$CALL_LOG")"

  # (b) asset corrupto contra checksums.txt honesto: aborta nombrando el
  # checksum y el asset, y no instala ni delega.
  mk_release v0.0.0-bad "$REAL_HASH  $ASSET"
  printf 'x' >> "$FIX/download/v0.0.0-bad/$ASSET"
  : > "$CALL_LOG"
  out="$(run_release "$FIX/bin-bad" v0.0.0-bad)"
  rc=$?
  check_exit_nonzero "checksum corrupto aborta" "$rc" "$out"
  check_has_re "checksum corrupto: nombra el checksum y el asset" \
    'checksum SHA-256 no coincide para perfeckcode_linux_amd64\.tar\.gz' "$out"
  check_has_re "checksum corrupto: muestra esperado y obtenido" \
    'esperado: [0-9a-f]{64}' "$out"
  if [ ! -e "$FIX/bin-bad/perfeckcode" ]; then
    ok "checksum corrupto: no instala el binario"
  else
    no "checksum corrupto: instalo el binario pese al fallo"
  fi
  if [ -s "$CALL_LOG" ]; then
    no "checksum corrupto: no debe delegar en perfeckcode install"
  else
    ok "checksum corrupto: no delega en perfeckcode install"
  fi

  # (c) entrada ausente para el asset pedido: aborta.
  mk_release v0.0.0-missing "$REAL_HASH  perfeckcode_otro_amd64.tar.gz"
  out="$(run_release "$FIX/bin-missing" v0.0.0-missing)"
  rc=$?
  check_exit_nonzero "checksum ausente aborta" "$rc" "$out"
  check_has_re "checksum ausente: mensaje exacto con el asset" \
    'no contiene exactamente una entrada para perfeckcode_linux_amd64\.tar\.gz' "$out"

  # (d) entrada duplicada: aborta (el conteo debe ser exactamente 1).
  mk_release v0.0.0-dup "$REAL_HASH  $ASSET"
  printf '%s\n' "$REAL_HASH  $ASSET" >> "$FIX/download/v0.0.0-dup/checksums.txt"
  out="$(run_release "$FIX/bin-dup" v0.0.0-dup)"
  rc=$?
  check_exit_nonzero "checksum duplicado aborta" "$rc" "$out"
  check_has_re "checksum duplicado: reporta 2 entradas" \
    'no contiene exactamente una entrada para perfeckcode_linux_amd64\.tar\.gz \(encontradas: 2\)' "$out"
fi

# --- 7. Red (opcional): resolucion del ultimo release ---------------------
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
