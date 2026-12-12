#!/bin/sh
set -e

# Honour PICOCLAW_HOME/PICOCLAW_CONFIG so the data volume can live anywhere.
PICOCLAW_HOME_DIR="${PICOCLAW_HOME:-$HOME/.picoclaw}"
CONFIG_FILE="${PICOCLAW_CONFIG:-$PICOCLAW_HOME_DIR/config.json}"

# First-run: neither config nor workspace exists.
# If config.json is already mounted but workspace is missing we skip onboard to
# avoid the interactive "Overwrite? (y/n)" prompt hanging in a non-TTY container.
if [ ! -d "${PICOCLAW_HOME_DIR}/workspace" ] && [ ! -f "${CONFIG_FILE}" ]; then
    picoclaw onboard
    echo ""
    echo "First-run setup complete."
    echo "Edit ${CONFIG_FILE} (add your API key, etc.) then restart the container."
    exit 0
fi

# Remove stale PID file from a previous container run.
# After docker kill / OOM / crash the PID file may linger on the bind-mounted
# volume and block the next gateway start (the recorded PID could collide with
# an unrelated process inside the new container).
rm -f "${PICOCLAW_HOME_DIR}/.picoclaw.pid"

exec picoclaw gateway "$@"
