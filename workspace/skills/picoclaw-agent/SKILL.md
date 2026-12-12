---
name: picoclaw-agent
description: Configure, debug, or extend Picoclaw itself (CLI, config.json, skills, cron, slash commands, or repository internals).
---

# Picoclaw Admin

Use when modifying Picoclaw configuration, skills, cron jobs, or codebase. Follow actual source code as truth.

## Paths & Env
- Config: `/root/.picoclaw/config.json` (secrets in `/root/.picoclaw/.security.yml`)
- Workspace (SSD volume): `/root/.picoclaw/workspace` (`skills/`, `sessions/`, `memory/`, `cron/`, `SOUL.md`, `USER.md`)
- Logs: `/root/.picoclaw/logs/gateway.log` (`gateway_panic.log`)
- Env overrides: `PICOCLAW_CONFIG`, `PICOCLAW_HOME`, `PICOCLAW_LOG_LEVEL`

## CLI Surface
- Core: `picoclaw status`, `version`, `gateway [--debug] [--no-truncate]`, `agent [-m MSG] [--debug]`
- Models: `picoclaw model [alias]`, `picoclaw model add -b URL -k KEY -m MODEL -n ALIAS`
- Skills: `picoclaw skills list|show|remove <name>` (priority: `workspace/skills` > `~/.picoclaw/skills` > builtin)
- Cron: `picoclaw cron list|enable|disable|remove <id>`, `picoclaw cron add --name X --message Y (--cron "0 18 * * *" | --every 300 --deliver)`

## Config Rules
- No `config set` CLI; edit `config.json` directly.
- `agents.defaults.model_name` must match a `model_list[].model_name` entry (`provider` + `model` + `api_keys` in `.security.yml`).
- Skills require `<dir>/SKILL.md` with YAML frontmatter (`name` lowercase/hyphens, non-empty `description`).
- Slash commands (`pkg/commands`): `/status`, `/show model|channel`, `/list models|skills`, `/use <skill> [msg]`, `/use clear`, `/btw <q>`.

## Code Map
- `cmd/picoclaw/` (CLI & gateway entrypoints)
- `pkg/agent/` (prompt assembly, sessions, routing, tools)
- `pkg/skills/` (skill loader & registry)
- `pkg/config/` (schema & persistence)
- `pkg/commands/` (slash commands)