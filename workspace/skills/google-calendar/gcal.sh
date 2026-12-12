#!/bin/sh
set -eu

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
. "$SCRIPT_DIR/config.env"

json_escape() {
  printf '%s' "$1" | awk '
    BEGIN { ORS = "" }
    {
      gsub(/\\/, "\\\\")
      gsub(/"/, "\\\"")
      gsub(/\t/, "\\t")
      gsub(/\r/, "\\r")
      if (NR > 1) printf "\\n"
      printf "%s", $0
    }'
}

post_json() {
  PAYLOAD="$1"
  if command -v curl >/dev/null 2>&1; then
    curl -sL -H "Content-Type: application/json" -d "$PAYLOAD" "$GCAL_URL"
  else
    HEADERS=$(wget -S -qO /dev/null --header="Content-Type: application/json" --post-data="$PAYLOAD" "$GCAL_URL" 2>&1 || true)
    REDIRECT_URL=$(printf '%s\n' "$HEADERS" | awk '/^[[:space:]]*[Ll]ocation:/ {print $2}' | tr -d '\r' | head -n 1)
    if [ -n "$REDIRECT_URL" ]; then
      wget -qO- "$REDIRECT_URL"
    else
      printf '{"ok":false,"error":"Falha ao obter redirect do Google","details":"%s"}\n' "$(json_escape "$HEADERS")"
    fi
  fi
}

usage() {
  cat >&2 <<'EOF'
Uso:
  gcal.sh create "TITULO" "INICIO_ISO" ["FIM_ISO"] ["DESC"] [MINUTOS_ALERTA]
  gcal.sh list ["INICIO_ISO"] ["FIM_ISO"]
  gcal.sh delete "EVENT_ID"
  gcal.sh delete-title "TITULO" "INICIO_ISO"
  gcal.sh move "EVENT_ID" "NOVO_INICIO_ISO" ["NOVO_FIM_ISO"]
  gcal.sh move-title "TITULO" "INICIO_ATUAL_ISO" "NOVO_INICIO_ISO" ["NOVO_FIM_ISO"]

O EVENT_ID e obtido com: gcal.sh list "INICIO_ISO" "FIM_ISO"
Exemplo de move: gcal.sh move "abc123@google.com" "2026-12-20T15:00:00-03:00"
Se NOVO_FIM_ISO for omitido, a duracao atual do evento e mantida.
EOF
  exit 1
}

ACTION="${1:-}"

case "$ACTION" in
  create)
    TITLE="${2:-}"
    START="${3:-}"
    END="${4:-}"
    DESC="${5:-}"
    REMINDER="${6:-15}"

    if [ -z "$TITLE" ] || [ -z "$START" ]; then
      usage
    fi

    PAYLOAD=$(printf '{"token":"%s","action":"create","title":"%s","start":"%s","end":"%s","description":"%s","reminder_minutes":%s}' \
      "$(json_escape "$GCAL_TOKEN")" \
      "$(json_escape "$TITLE")" \
      "$(json_escape "$START")" \
      "$(json_escape "$END")" \
      "$(json_escape "$DESC")" \
      "$REMINDER")
    ;;

  list)
    START="${2:-}"
    END="${3:-}"

    PAYLOAD=$(printf '{"token":"%s","action":"list","start":"%s","end":"%s"}' \
      "$(json_escape "$GCAL_TOKEN")" \
      "$(json_escape "$START")" \
      "$(json_escape "$END")")
    ;;

  delete)
    ID="${2:-}"
    [ -n "$ID" ] || usage

    PAYLOAD=$(printf '{"token":"%s","action":"delete","id":"%s"}' \
      "$(json_escape "$GCAL_TOKEN")" \
      "$(json_escape "$ID")")
    ;;

  delete-title)
    TITLE="${2:-}"
    START="${3:-}"
    [ -n "$TITLE" ] && [ -n "$START" ] || usage

    PAYLOAD=$(printf '{"token":"%s","action":"delete","title":"%s","start":"%s"}' \
      "$(json_escape "$GCAL_TOKEN")" \
      "$(json_escape "$TITLE")" \
      "$(json_escape "$START")")
    ;;

  move|reschedule)
    ID="${2:-}"
    NEW_START="${3:-}"
    NEW_END="${4:-}"
    [ -n "$ID" ] && [ -n "$NEW_START" ] || usage

    PAYLOAD=$(printf '{"token":"%s","action":"move","id":"%s","new_start":"%s","new_end":"%s"}' \
      "$(json_escape "$GCAL_TOKEN")" \
      "$(json_escape "$ID")" \
      "$(json_escape "$NEW_START")" \
      "$(json_escape "$NEW_END")")
    ;;

  move-title|reschedule-title)
    TITLE="${2:-}"
    OLD_START="${3:-}"
    NEW_START="${4:-}"
    NEW_END="${5:-}"
    [ -n "$TITLE" ] && [ -n "$OLD_START" ] && [ -n "$NEW_START" ] || usage

    PAYLOAD=$(printf '{"token":"%s","action":"move","title":"%s","start":"%s","new_start":"%s","new_end":"%s"}' \
      "$(json_escape "$GCAL_TOKEN")" \
      "$(json_escape "$TITLE")" \
      "$(json_escape "$OLD_START")" \
      "$(json_escape "$NEW_START")" \
      "$(json_escape "$NEW_END")")
    ;;

  *)
    usage
    ;;
esac

post_json "$PAYLOAD"
echo ""
