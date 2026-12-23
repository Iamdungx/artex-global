#!/bin/sh
# ARTEX daemon start script (Linux / macOS / Docker ENTRYPOINT)
#
# Usage:
#   ./start.sh                          run in the foreground (Ctrl-C to stop)
#   nohup ./start.sh >artex.log 2>&1 &  run in the background
#   ./start.sh -addr :9000              extra arguments are passed to artex as is
#
# This script does one thing: run artex, and decide from the exit code whether to start it again.
#
#   0      user stopped it normally  → end the loop
#   75     program asked for a restart → run again immediately (the UI clicked "one-click update" or "rollback")
#   other  abnormal exit            → retry after a backoff (1→2→4… capped at 60s)
#
# Download, SHA256 checksum verification and swapping the binary deliberately live elsewhere. That
# logic would have to be written twice (sh and bat), and it is the last place you want a bug: if an
# unrunnable binary gets swapped in, this script faithfully keeps launching it and the user has to
# log in to the machine and recover by hand. So all verification and swapping lives in Go (the
# selfupdate package), artex does it on startup, and this script stays simple.
set -u

cd "$(dirname "$0")" || exit 1

BIN=./artex
[ -x "$BIN" ] || { echo "[artex] executable not found: $BIN" >&2; exit 1; }

RESTART_CODE=75
MAX_DELAY=60

child=0
stopping=0

# Forward the stop signal to the artex process itself.
#
# This matters under Docker: docker stop sends SIGTERM to PID 1 (this script) only, not to child
# processes. Without forwarding, artex never sees the signal, cannot shut down gracefully, and is
# SIGKILLed 10 seconds later, cutting running work short.
forward() {
	stopping=1
	if [ "$child" -ne 0 ]; then
		kill -TERM "$child" 2>/dev/null || true
	fi
}
trap forward INT TERM

delay=1
while :; do
	"$BIN" "$@" &
	child=$!

	# A signal interrupts wait and makes it return a value above 128. The child is still shutting
	# down gracefully at that point, so wait once more to get the real exit code.
	wait "$child"
	code=$?
	if [ "$code" -gt 128 ]; then
		wait "$child"
		code=$?
	fi
	child=0

	if [ "$stopping" -eq 1 ]; then
		echo "[artex] stopped"
		exit 0
	fi

	case "$code" in
		0)
			echo "[artex] exited normally"
			exit 0
			;;
		"$RESTART_CODE")
			# An update or rollback is staged. Restarting lets artex finish swapping the version on
			# startup (see selfupdate.Bootstrap).
			echo "[artex] restart requested (applying the new version)…"
			delay=1
			;;
		*)
			echo "[artex] abnormal exit (code=$code), restarting in ${delay}s" >&2
			sleep "$delay"
			delay=$((delay * 2))
			[ "$delay" -gt "$MAX_DELAY" ] && delay=$MAX_DELAY
			;;
	esac
done
