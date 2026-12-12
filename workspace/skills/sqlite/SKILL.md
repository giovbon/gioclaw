---
name: sqlite
description: "Create, query, and manage SQLite (.db) databases. Use the native `sqlite` tool or the `sqlite3` CLI via `exec`."
metadata: {"nanobot":{"emoji":"🗄️","requires":{"bins":["sqlite3"]}}}
---

# SQLite Skill

You have two ways to interact with SQLite databases:
1. **The native `sqlite` tool** (best for direct function calls with structured JSON output and safe escaping).
2. **The `sqlite3` CLI in bash** (best for shell pipelines with `curl`, `jq`, `.dump`, `.import`, and migrations).

Both create `.db` files automatically if they do not exist.

---

## 1. Using the native `sqlite` tool

### Create tables and insert data (`action: "execute"`)
```json
{
  "action": "execute",
  "path": "app.db",
  "query": "CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, email TEXT UNIQUE, created_at DATETIME DEFAULT CURRENT_TIMESTAMP); INSERT INTO users (name, email) VALUES ('Alice', 'alice@example.com');"
}
```

### Query data (`action: "query"`)
Always returns a JSON array:
```json
{
  "action": "query",
  "path": "app.db",
  "query": "SELECT * FROM users ORDER BY id DESC LIMIT 10;"
}
```

### Inspect tables and schema
```json
{
  "action": "tables",
  "path": "app.db"
}
```
```json
{
  "action": "schema",
  "path": "app.db",
  "table": "users"
}
```

---

## 2. Using `sqlite3` via terminal (`exec` tool)

The container has `sqlite3`, `bash`, and `jq` installed.

### Best Practice: Enable WAL mode for high performance
When creating a new database that will be used frequently, enable Write-Ahead Logging:
```bash
sqlite3 mydb.db "PRAGMA journal_mode=WAL; PRAGMA foreign_keys=ON;"
```

### Pipeline with curl + jq + sqlite3
Download an API response, extract fields with `jq`, and insert directly:
```bash
curl -s "https://api.example.com/items" | \
  jq -r '.items[] | [.id, .title, .price] | @csv' | \
  sqlite3 -csv mydb.db ".import /dev/stdin items"
```

### Formatted query output
```bash
# Pretty table
sqlite3 -header -column mydb.db "SELECT * FROM users;"

# JSON format
sqlite3 -json mydb.db "SELECT * FROM users;"
```

### Database backup and dump
```bash
# Online safe backup
sqlite3 mydb.db ".backup mydb_backup.db"

# Export SQL dump
sqlite3 mydb.db ".dump" > dump.sql
```
