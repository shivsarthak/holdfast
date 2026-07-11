#!/bin/sh
set -e

# Bind mounts keep the host directory's existing ownership, which is usually
# not UID/GID 10001. Named volumes already come pre-owned by holdfast because
# the image's VOLUME layer sets that at build time. Fix ownership once, as
# root, then drop to the unprivileged holdfast user for the real process.
if [ "$(id -u)" = "0" ]; then
    if [ "$(stat -c '%u:%g' "$HOLDFAST_DATA_DIR")" != "10001:10001" ]; then
        chown -R holdfast:holdfast "$HOLDFAST_DATA_DIR"
    fi
    exec gosu holdfast "$@"
fi

exec "$@"
