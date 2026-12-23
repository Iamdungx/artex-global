#!/usr/bin/env bash
set -euo pipefail

# Render assigns PORT itself, so pass it to the app so it listens on that port.
# Keep the default run and the skill/data paths.
: "${PORT:?PORT must be set}"
echo "[*] Starting ARTEX Server on port :$PORT"
exec ./artex -addr ":$PORT"
