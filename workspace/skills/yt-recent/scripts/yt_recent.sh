#!/bin/sh
set -eu

UA="Mozilla/5.0 (X11; Linux aarch64) AppleWebKit/537.36"
LIMIT="${2:-5}"
MODE="${3:-long}"

[ -z "${1:-}" ] && { echo "Uso: $0 \"<nome, @handle, URL ou ID>\" [quantidade] [long|all]"; exit 1; }

fetch() {
  curl -fsSL -A "$UA" --max-time 15 "$1"
}

url_encode() {
  printf '%s' "$1" | od -An -tx1 | tr ' \n' '%' | sed 's/%$//; s/%%/%/g'
}

resolve_id() {
  target="$1"
  case "$target" in
    UC??????????????????????) printf '%s' "$target"; return 0 ;;
    http*)
      html=$(fetch "$target") || return 1
      ;;
    @*)
      html=$(fetch "https://www.youtube.com/$target") || return 1
      ;;
    *)
      q=$(url_encode "$target")
      html=$(fetch "https://www.youtube.com/results?search_query=${q}&sp=EgIQAg%253D%253D") || return 1
      ;;
  esac

  cid=$(printf '%s' "$html" | grep -oE '"(externalId|channelId)":"UC[A-Za-z0-9_-]{22}"' | head -n1 | cut -d'"' -f4)
  [ -z "$cid" ] && cid=$(printf '%s' "$html" | grep -oE 'channel_id=UC[A-Za-z0-9_-]{22}' | head -n1 | cut -d'=' -f2)
  [ -n "$cid" ] && printf '%s' "$cid"
}

cid=$(resolve_id "$1") || { echo "ERRO: Falha ao buscar canal '$1'."; exit 1; }
[ -z "$cid" ] && { echo "ERRO: Nenhum canal encontrado para '$1'."; exit 1; }

suffix="${cid#UC}"
if [ "$MODE" = "all" ]; then
  feed_url="https://www.youtube.com/feeds/videos.xml?channel_id=$cid"
else
  feed_url="https://www.youtube.com/feeds/videos.xml?playlist_id=UULF${suffix}"
fi

if ! xml=$(fetch "$feed_url" 2>/dev/null); then
  xml=$(fetch "https://www.youtube.com/feeds/videos.xml?channel_id=$cid") || { echo "ERRO: Falha ao ler feed RSS ($cid)."; exit 1; }
fi

printf '%s' "$xml" | tr '\n' ' ' | sed 's/<entry>/\n<entry>/g' | awk -v max="$LIMIT" -v cid="$cid" '
  function decode(s) {
    gsub(/&amp;/, "\\&", s)
    gsub(/&quot;/, "\"", s)
    gsub(/&#39;|&apos;/, "\x27", s)
    gsub(/&lt;/, "<", s)
    gsub(/&gt;/, ">", s)
    return s
  }
  NR == 1 {
    ch = ""
    if (match($0, /<author>[[:space:]]*<name>[^<]+<\/name>/)) {
      seg = substr($0, RSTART, RLENGTH)
      sub(/.*<name>/, "", seg)
      sub(/<\/name>.*/, "", seg)
      ch = decode(seg)
    } else if (match($0, /<title>[^<]+<\/title>/)) {
      ch = decode(substr($0, RSTART+7, RLENGTH-15))
    }
    printf "CANAL: %s (%s)\n", ch, cid
  }
  /^<entry>/ {
    if (count >= max) exit
    vid=""; title=""; pub=""
    if (match($0, /<yt:videoId>[^<]+<\/yt:videoId>/))
      vid = substr($0, RSTART+12, RLENGTH-25)
    if (match($0, /<media:title>[^<]+<\/media:title>/)) {
      title = substr($0, RSTART+13, RLENGTH-27)
    } else if (match($0, /<title>[^<]+<\/title>/)) {
      title = substr($0, RSTART+7, RLENGTH-15)
    }
    if (match($0, /<published>[^<]+<\/published>/))
      pub = substr($0, RSTART+11, 10)
    if (vid != "") {
      count++
      printf "%d. [%s] %s -> https://youtu.be/%s\n", count, pub, decode(title), vid
    }
  }
'