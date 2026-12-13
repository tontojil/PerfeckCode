#!/usr/bin/env bash
# PreToolUse hook — bloquea comandos peligrosos antes de ejecucion.
# Inspirado en ECC AgentShield + patrones elite 2025-2026.
# Arquitectura: binario-especifico + NO_QUOTES para eliminar falsos positivos.
#
# Fail-closed (S10): no depende de ninguna herramienta externa opcional (sin
# jq: el comando se extrae del JSON de stdin con sed y se decodifica con bash).
# Si el stdin esta vacio, es malformado o falta una utilidad requerida, se
# DENIEGA (exit 2) con mensaje en stderr en vez de permitir.
#
# Denegar = exit 2 con mensaje en stderr (patron block-no-verify-hook); en ese
# codigo el host rechaza la llamada a la herramienta.
set -euo pipefail

INPUT=$(cat 2>/dev/null) || {
  echo "validate-safe-ops: no se pudo leer stdin. Denegado por defecto (fail-closed)." >&2
  exit 2
}

# Utilidades requeridas: si falta una, negar (exit 2) en vez de permitir.
for _u in grep sed cat head; do
  if ! command -v "$_u" >/dev/null 2>&1; then
    echo "validate-safe-ops: falta la utilidad requerida '$_u'. Denegado por defecto (fail-closed)." >&2
    exit 2
  fi
done

deny() {
  echo "BLOQUEADO: $1" >&2
  exit 2
}

fail_closed() {
  echo "validate-safe-ops: $1 Denegado por defecto (fail-closed)." >&2
  exit 2
}

# === Bypass de git (patron block-no-verify-hook) =============================
# Cualquier prefijo valido de --no-verify / --no-gpg-sign (git acepta abreviar
# flags: cubre --no-ver, --no-veri, --no-g, --no-gpg, etc.) y el grupo corto de
# opciones con 'n' tras 'commit' (-n, -nm), que es la forma corta de
# --no-verify. Sobre texto sin comillas para no negar mensajes de commit que
# solo mencionan el flag; si el JSON es ilegible, se busca ademas en bruto.
BYPASS_RE='[-]-no-(ver|g)|commit[^;&|]*[[:space:]]-[a-zA-Z]*n'

deny_bypass() {
  deny "bypass de git bloqueado (--no-verify/--no-gpg-sign/commit -n). Ejecuta el commit sin flags que salten hooks ni firma GPG."
}

# === Extraccion del comando sin jq ==========================================
# Valor de "command" en el JSON de stdin, con escapes basicos decodificados.
RAW_CMD=$(printf '%s' "$INPUT" | sed -nE 's/.*"command"[[:space:]]*:[[:space:]]*"(([^"\\]|\\.)*)".*/\1/p' | head -n 1) || RAW_CMD=""

if [ -n "$RAW_CMD" ]; then
  # Decodificar escapes JSON con expansion de bash (sin jq). El orden importa:
  # primero apartar los backslash literales con un marcador improbable.
  COMMAND=${RAW_CMD//\\\\/$'\001'}
  COMMAND=${COMMAND//\\n/$'\n'}
  COMMAND=${COMMAND//\\t/$'\t'}
  COMMAND=${COMMAND//\\r/$'\r'}
  COMMAND=${COMMAND//\\\"/\"}
  COMMAND=${COMMAND//$'\001'/\\}
fi

if [ -z "$RAW_CMD" ] || [ -z "$COMMAND" ]; then
  # Entrada ilegible: evaluar en bruto de forma conservadora (un --no-verify
  # debe denegarse aunque el JSON alrededor este malformado) y, si no aparece,
  # negar igualmente.
  if printf '%s' "$INPUT" | grep -qE "$BYPASS_RE"; then
    deny_bypass
  fi
  fail_closed "no se pudo interpretar el campo 'command' de la entrada del hook (stdin vacio o malformado)."
fi

FIRST_LINE=$(printf '%s' "$COMMAND" | head -n 1)
FIRST_LINE=$(printf '%s' "$FIRST_LINE" | sed -E 's/^[[:space:]]+//')
BINARY=${FIRST_LINE%%[[:space:]]*}
BINARY=${BINARY##*/}
# Comando sin strings quoted — evita falsos positivos en mensajes de commit/heredocs
NO_QUOTES=$(printf '%s' "$FIRST_LINE" | sed -E "s/'[^']*'//g; s/\"[^\"]*\"//g")
# Full command sin quotes — para patrones universales multi-linea
NO_QUOTES_FULL=$(printf '%s' "$COMMAND" | sed -E "s/'[^']*'//g; s/\"[^\"]*\"//g")

# Bypass de git sobre el comando real (sin comillas).
if printf '%s' "$NO_QUOTES_FULL" | grep -qE "$BYPASS_RE"; then
  deny_bypass
fi

# === UNIVERSAL — full command (patrones RCE multi-linea) ===

# Pipe a bash (RCE classico — multi-linea, no restringir a primera linea)
if printf '%s' "$NO_QUOTES_FULL" | grep -qE 'curl.*\|.*(bash|sh|zsh)'; then
  deny "curl | bash bloqueado. Descarga el script, revisalo, y ejecutalo por separado."
fi
if printf '%s' "$NO_QUOTES_FULL" | grep -qE 'wget.*-O\s*-\s*.*\|.*(bash|sh|zsh)'; then
  deny "wget | bash bloqueado. Descarga el script, revisalo, y ejecutalo por separado."
fi

# DROP TABLE via echo/printf pipe (patron multi-comando)
if printf '%s' "$NO_QUOTES_FULL" | grep -qiE '(echo|printf|cat).*\bDROP\s+(TABLE|DATABASE|SCHEMA)\b.*\|'; then
  deny "DROP TABLE via pipe bloqueado. Ejecuta manualmente si es intencional."
fi

# === NO_QUOTES — patrones universales sin falsos positivos en strings ===

# Destruccion de filesystem
if printf '%s' "$NO_QUOTES" | grep -qE '\brm\s+-rf\b'; then
  deny "rm -rf bloqueado. Usa mv a trash o git clean en su lugar."
fi

# Permisos inseguros
if printf '%s' "$NO_QUOTES" | grep -qE '\bchmod\s+777\b'; then
  deny "chmod 777 bloqueado. Usa permisos mas restrictivos (644, 755, 700)."
fi

# === BINARY-SPECIFIC — solo cuando el binario coincide ===

case "$BINARY" in
  sudo)
    deny "sudo bloqueado. Ejecuta sin privilegios elevados."
    ;;
  git)
    # --force($|[^-]) = --force al final o seguido de espacio (no --force-with-lease ni --force-without-lease)
    if printf '%s' "$NO_QUOTES" | grep -qE '\bpush\b.*--force($|[^-])'; then
      deny "git push --force bloqueado. Usa --force-with-lease si es necesario."
    fi
    if printf '%s' "$NO_QUOTES" | grep -qE '\bpush\b.*(\s-f\b|^-f\b)'; then
      deny "git push -f bloqueado. Usa --force-with-lease si es necesario."
    fi
    # reset como subcomando (no branch name: reset--hard-bug)
    if printf '%s' "$NO_QUOTES" | grep -qE '\breset\s+.*--hard(\s|$)'; then
      deny "git reset --hard bloqueado. Usa git stash o git checkout -- <file> para descartes selectivos."
    fi
    # AI footprint en commit messages
    if printf '%s' "$COMMAND" | grep -qiE 'Co-Authored-By:'; then
      deny "git commit con Co-Authored-By bloqueado. Regla CLAUDE.md: No AI footprint."
    fi
    ;;
  npm)
    # -g standalone (whitespace antes y despues, o fin de linea) — evita falsos positivos con paquetes que terminan en -g
    if printf '%s' "$NO_QUOTES" | grep -qE '\b(install|i)\b.*(\s-g(\s|$)|^-g(\s|$))'; then
      deny "npm install -g bloqueado. Usa npx para herramientas one-shot."
    fi
    ;;
  pip | pip3)
    if printf '%s' "$FIRST_LINE" | grep -qE '\binstall\b.*--break-system-packages'; then
      deny "pip install --break-system-packages bloqueado. By-passea la proteccion del venv. Usa un venv o uv."
    fi
    ;;
  kubectl)
    # delete como subcomando (no en flag values: --field-selector=name!=delete-me)
    if printf '%s' "$NO_QUOTES" | grep -qE '^\s*kubectl\s+delete\b'; then
      deny "kubectl delete bloqueado. Operacion destructiva en el cluster."
    fi
    ;;
  helm)
    # uninstall/delete como subcomando (no en flag values)
    if printf '%s' "$NO_QUOTES" | grep -qE '^\s*helm\s+(uninstall|delete)\b'; then
      deny "helm uninstall/delete bloqueado. Operacion destructiva en el cluster."
    fi
    ;;
  terraform)
    # terraform destroy como subcomando (no como parte de nombre de archivo: destroy.tfplan)
    if printf '%s' "$FIRST_LINE" | grep -qE '\bterraform\s+destroy\b|\bterraform\s+apply\b.*-auto-approve'; then
      deny "terraform destroy/apply -auto-approve bloqueado. Infraestructura como codigo requiere revision manual."
    fi
    ;;
  mysql | psql | sqlite3 | mongo | mongosh | redis-cli | mariadb | cockroach | sqlplus | duckdb | clickhouse-client | bq | snowsql | mysqlsh)
    # FIRST_LINE (con quotes) porque DROP TABLE suele ir dentro de -e "..." o -c "..."
    if printf '%s' "$FIRST_LINE" | grep -qiE '\bDROP\s+(TABLE|DATABASE|SCHEMA)\b'; then
      deny "DROP TABLE/DATABASE bloqueado. Ejecuta manualmente si es intencional."
    fi
    ;;
  dd)
    if printf '%s' "$NO_QUOTES" | grep -qE '\bif='; then
      deny "dd bloqueado. Operacion de bajo nivel peligrosa."
    fi
    ;;
  mkfs | mkfs.* | newfs | newfs_msdos)
    deny "mkfs/newfs bloqueado. Formateo de filesystem es irreversible sin backup."
    ;;
esac

# Default: permitir
echo '{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"allow"}}'
exit 0
