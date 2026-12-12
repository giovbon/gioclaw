---
name: notediscovery
description: "Read, search, create, append and organize notes in a self-hosted NoteDiscovery vault through its REST API (no MCP required)."
metadata: {"nanobot":{"emoji":"🗃️","requires":{"bins":["curl","jq"]}}}
---

# NoteDiscovery

Use NoteDiscovery's **REST API** to access the user's PKM vault. This works with
NoteDiscovery builds where MCP was removed; no MCP server or Python is needed.

## Configuration

Set these environment variables for the container (or edit the defaults below):

| Variable | Default | Meaning |
|---|---|---|
| `NOTEDISCOVERY_URL` | `http://host.docker.internal:8000` | Base URL of NoteDiscovery |
| `NOTEDISCOVERY_API_KEY` | empty | API key when authentication is enabled |

If NoteDiscovery runs in the same Docker network, use its service name
(e.g. `http://notediscovery:8000`). If it runs on the host, keep
`host.docker.internal`.

Authentication header (only when the key is set):

```text
Authorization: Bearer $NOTEDISCOVERY_API_KEY
```

## Helper script

Use `scripts/nd.sh` to avoid repeating URL/auth/headers:

```bash
# GET
sh skills/notediscovery/scripts/nd.sh GET "/api/stats"

# GET with query (URL-encode with jq)
q=$(printf '%s' "docker compose" | jq -sRr @uri)
sh skills/notediscovery/scripts/nd.sh GET "/api/search?q=$q&limit=10"

# POST JSON from stdin
printf '%s' "# Hello" | jq -Rs '{content:.}' | \
  sh skills/notediscovery/scripts/nd.sh POST "/api/notes/Inbox/hello.md" --data-binary @-

# PATCH append
jq -n --arg c "Nova ideia" '{content:$c,add_timestamp:true}' | \
  sh skills/notediscovery/scripts/nd.sh PATCH "/api/notes/Journal.md" --data-binary @-
```

## Common operations

### Health and stats
```bash
sh skills/notediscovery/scripts/nd.sh GET "/health"
sh skills/notediscovery/scripts/nd.sh GET "/api/stats"
```

### Search notes
```bash
q=$(printf '%s' "kubernetes" | jq -sRr @uri)
sh skills/notediscovery/scripts/nd.sh GET "/api/search?q=$q&limit=10"
```

### List / read notes
```bash
sh skills/notediscovery/scripts/nd.sh GET "/api/notes?limit=50"
sh skills/notediscovery/scripts/nd.sh GET "/api/notes/Projects/alpha.md"
```

`GET /api/notes/{path}` returns `content`, `hash`, `frontmatter`, metadata and
`backlinks`. Keep the `hash` when you plan to update the note.

### Create or update a note
```bash
jq -n --arg c "# Título

Conteúdo" '{content:$c}' | \
  sh skills/notediscovery/scripts/nd.sh POST "/api/notes/Inbox/nova-nota.md" --data-binary @-
```

To update safely, first `GET` the note and send its `hash` as `base_hash`:

```bash
hash=$(sh skills/notediscovery/scripts/nd.sh GET "/api/notes/Inbox/nova-nota.md" | jq -r .hash)
jq -n --arg c "$(cat <<'EOF'
# Título atualizado

Novo conteúdo.
EOF
)" --arg h "$hash" '{content:$c,base_hash:$h}' | \
  sh skills/notediscovery/scripts/nd.sh POST "/api/notes/Inbox/nova-nota.md" --data-binary @-
```

A `409` means the note changed on disk; re-read and merge instead of overwriting.

### Append to a note (journal/log)
```bash
jq -n --arg c "Resumo da reunião: ..." '{content:$c,add_timestamp:true}' | \
  sh skills/notediscovery/scripts/nd.sh PATCH "/api/notes/Journal.md" --data-binary @-
```

### Replace one exact string
```bash
jq -n --arg p "Projects/alpha.md" --arg old "Deadline: março" --arg new "Deadline: abril" \
  '{path:$p,old_str:$old,new_str:$new}' | \
  sh skills/notediscovery/scripts/nd.sh POST "/api/notes/replace" --data-binary @-
```

`old_str` must appear exactly once. Copy it from the note content returned by `GET`.

### Tags and templates
```bash
sh skills/notediscovery/scripts/nd.sh GET "/api/tags"
sh skills/notediscovery/scripts/nd.sh GET "/api/tags/project"
sh skills/notediscovery/scripts/nd.sh GET "/api/templates"
jq -n --arg t "meeting-notes" --arg p "Meetings/2026-12-12-sync.md" \
  '{templateName:$t,notePath:$p}' | \
  sh skills/notediscovery/scripts/nd.sh POST "/api/templates/create-note" --data-binary @-
```

### Graph and backlinks
```bash
sh skills/notediscovery/scripts/nd.sh GET "/api/graph"
sh skills/notediscovery/scripts/nd.sh GET "/api/notes/Projects/alpha.md" | jq '.backlinks'
```

## Conventions for AI-generated notes

- Put generated summaries under `AI/Summaries/YYYY-MM-DD-slug.md`.
- Put quick captures under `Inbox/`.
- Use Markdown headings, bullet lists and `[[wikilinks]]` when referencing other
  notes.
- Include frontmatter when useful:
  ```markdown
  ---
  source: <url>
  type: summary | note | idea
  created: YYYY-MM-DD
  tags: [ai, summary]
  ---
  ```
- After creating/updating, confirm the returned `path` and `success` to the user.

## Error handling

- `401/403`: API key missing or wrong — ask the user to set
  `NOTEDISCOVERY_API_KEY`.
- `404`: note/folder does not exist; list `/api/notes` or create the folder first.
- `409` on save: read the note again and merge with the current `hash`.
- Connection refused: check `NOTEDISCOVERY_URL` and whether the container can reach
  the NoteDiscovery host/port.
