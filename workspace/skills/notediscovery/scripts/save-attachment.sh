#!/bin/sh
# save-attachment.sh — copia um PDF/imagem do chat para o Inbox do NoteDiscovery.
#
# Uso: sh save-attachment.sh <arquivo-origem> [slug]
# Saída: caminho relativo ao workspace, ex.:
#   cloud-inbox/_attachments/2026-12-13-143000-foto.jpg
#
# O destino pode ser sobrescrito com NOTEDISCOVERY_INBOX (usado em testes).

set -eu

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
    echo "uso: $0 <arquivo-origem> [slug]" >&2
    exit 2
fi

src=$1
slug=${2:-}

if [ ! -f "$src" ]; then
    echo "erro: arquivo nao encontrado: $src" >&2
    exit 1
fi

base=$(basename "$src")
ext=$(printf '%s' "${base##*.}" | tr '[:upper:]' '[:lower:]')
case "$ext" in
    jpg|jpeg|png|gif|webp|pdf) ;;
    *)
        echo "erro: extensao nao suportada: .$ext (use jpg, jpeg, png, gif, webp ou pdf)" >&2
        exit 1
        ;;
esac

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
workspace=$(CDPATH= cd -- "$script_dir/../../.." && pwd)
inbox=${NOTEDISCOVERY_INBOX:-"$workspace/cloud-inbox"}
destdir="$inbox/_attachments"
mkdir -p "$destdir"

if [ -z "$slug" ]; then
    slug=${base%.*}
fi
slug=$(printf '%s' "$slug" |
    tr '[:upper:]' '[:lower:]' |
    sed 's/[^a-z0-9]\+/-/g; s/^-//; s/-$//')
[ -n "$slug" ] || slug=anexo
slug=$(printf '%s' "$slug" | cut -c1-80)

stamp=$(date +%Y-%m-%d-%H%M%S)
name="$stamp-$slug.$ext"
dest="$destdir/$name"
n=2
while [ -e "$dest" ]; do
    name="$stamp-$slug-$n.$ext"
    dest="$destdir/$name"
    n=$((n + 1))
done

cp "$src" "$dest"

case "$dest" in
    "$workspace"/*) printf '%s\n' "${dest#"$workspace"/}" ;;
    *) printf '%s\n' "$dest" ;;
esac
