---
name: tmux
description: Remote-control tmux sessions for interactive CLIs by sending keystrokes and scraping pane output.
---

# tmux

Use only when an interactive TTY is required; prefer background `exec` for non-interactive tasks.

## Socket & Session Setup
- Socket path: `SOCKET="${GIOCLAW_TMUX_SOCKET_DIR:-/tmp/gioclaw-tmux}/gioclaw.sock"` (`mkdir -p` first). - Create session: `tmux -S "$SOCKET" new -d -s <session> -n shell`
- Target format: `<session>:0.0` (keep names short, no spaces).
- Always print monitor instructions after starting: `tmux -S "$SOCKET" attach -t <session>` and `capture-pane` command.  ## Core Commands - Send literal input: `tmux -S "$SOCKET" send-keys -t <target> -l -- "$cmd"` followed by `Enter` - Control keys: `tmux -S "$SOCKET" send-keys -t <target> C-c`
- Read output: `tmux -S "$SOCKET" capture-pane -p -J -t <target> -S -200` - Inspect: `tmux -S "$SOCKET" list-sessions` / `list-panes -a`
- Cleanup: `tmux -S "$SOCKET" kill-session -t <session>` or `kill-server`  ## Notes & Helpers - For Python REPLs, prefix with `PYTHON_BASIC_REPL=1`. - Scripts (if present in skill dir): - `{baseDir}/scripts/find-sessions.sh -S "$SOCKET"` (or `--all`)
  - `{baseDir}/scripts/wait-for-text.sh -t <target> -p 'pattern' [-F] [-T 20] [-i 0.5] [-l 2000]`