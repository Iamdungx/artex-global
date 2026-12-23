#!/usr/bin/env bash
# Dev mode: backend (127.0.0.1:8787) + traffic proxy (:8788) alongside the frontend next dev (:5173).
# The frontend proxies /api to the backend. Ctrl-C stops everything.
#
# For the single-binary (frontend embedded) flow see the "single binary" section of the README;
# this script is not used there.
set -euo pipefail
cd "$(dirname "$0")"

# On exit, stop every child in this process group (backend + frontend).
cleanup() { kill 0 2>/dev/null || true; }
trap cleanup EXIT INT TERM

# Backend (plain go run, frontend not embedded). Concurrent work agents are set in System Settings.
go run ./cmd/artex -addr 127.0.0.1:8787 -proxy 127.0.0.1:8788 &

# Frontend with hot reload (Vite/Next dev server; /api is reverse-proxied to :8787).
( cd web && npm run dev ) &

echo "[dev] backend :8787 / proxy :8788 / frontend http://localhost:5173  (Ctrl-C to stop)"
wait
