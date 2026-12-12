#!/bin/sh
set -eu

usage() {
  echo "usage: nd.sh METHOD PATH [curl args...]" >&2
  echo "example: nd.sh GET '/api/notes?limit=10'" >&2
  exit 1
}

[ "$#" -ge 2 ] || usage
method="$1"
path="$2"
shift 2

base="${NOTEDISCOVERY_URL:-http://host.docker.internal:8000}"
base="${base%/}"
case "$path" in
  /*) ;;
  *) path="/$path" ;;
esac

if [ -n "${NOTEDISCOVERY_API_KEY:-}" ]; then
  exec curl -sS -X "$method" "$base$path" \
    -H "Authorization: Bearer $NOTEDISCOVERY_API_KEY" \
    -H "Content-Type: application/json" \
    "$@"
fi

exec curl -sS -X "$method" "$base$path" \
  -H "Content-Type: application/json" \
  "$@"
