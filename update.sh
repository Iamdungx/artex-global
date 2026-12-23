#!/usr/bin/env bash
# ARTEX update script: 1) Docker update (pull the new image and recreate)  2) local compile update (rebuild the binary)
# Pairs with install.sh: install does the first setup, update upgrades to a new version.
# You do not run DB migrations by hand. artex re-runs schema.sql idempotently on every start
# (including ADD COLUMN / CREATE INDEX IF NOT EXISTS), so "a restart is the migration". Data
# (the pgdata volume, ./data, ./skills) is untouched.
set -euo pipefail
cd "$(cd "$(dirname "$0")" && pwd)"

info(){ printf '\033[36m[*]\033[0m %s\n' "$*"; }
ok(){   printf '\033[32m[+]\033[0m %s\n' "$*"; }
warn(){ printf '\033[33m[!]\033[0m %s\n' "$*"; }
die(){  printf '\033[31m[x]\033[0m %s\n' "$*" >&2; exit 1; }
ask(){  local p="$1" d="${2:-}" a; read -rp "$p${d:+ [$d]}: " a; echo "${a:-$d}"; }

# ── optional: sync the repo to the latest code (compose, scripts and the local build source all follow this) ───────
sync_repo(){
  [ -d .git ] && command -v git >/dev/null 2>&1 || { warn "Not a git checkout, skipping git pull"; return; }
  [ "$(ask 'Fetch the latest code (git pull --ff-only)? (y/n)' y)" = y ] || return
  if ! git pull --ff-only; then
    warn "git pull --ff-only did not apply (local changes or diverged branch). Resolve it and try again. This run uses the current code"
  fi
}

# ── 1) Docker update ───────────────────────────────
update_docker(){
  command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1 \
    || die "docker / docker compose not found. Run ./install.sh first"
  [ -f .env ] || die ".env not found. Complete the first deployment with ./install.sh"

  # optional: upgrade to a specific tag (empty follows ARTEX_TAG in .env, which defaults to latest)
  local tag; tag="$(ask 'Target image tag (press Enter to use .env / latest)' '')"
  if [ -n "$tag" ]; then
    if grep -q '^ARTEX_TAG=' .env; then
      sed -i.bak "s|^ARTEX_TAG=.*|ARTEX_TAG=${tag}|" .env && rm -f .env.bak
    else
      printf '\nARTEX_TAG=%s\n' "$tag" >> .env
    fi
    ok "Set ARTEX_TAG to ${tag}"
  fi

  # Touch only artex. postgres is pinned to 18.6-alpine and does not need to follow (pulling it
  # wastes bandwidth, and a major bump risks compatibility). artex declares depends_on postgres,
  # so `up` with the service name starts pg when it is down and leaves it alone when it is up.
  info "Pulling the new image (artex only)…"
  if ! docker compose pull artex; then
    warn "Could not pull ghcr.io/jiwoochris/artex-global (check that the tag is a published release tag and that the network works)"
    die "Image update failed. You can also update with \"2) local update (recompile with go)\""
  fi
  info "Recreating and starting (artex migrates the schema on restart)…"
  docker compose up -d artex
  ok "Update done → http://localhost:8787"
  info "Follow the logs: docker compose logs -f artex"
  info "Clean up old images (optional): docker image prune -f"
}

# ── 2) local compile update ──────────────────────────────
update_local(){
  command -v go >/dev/null 2>&1 || die "Go not found (>=1.26): https://go.dev/dl/"
  [ -f config.json ] || warn "config.json not found. For a first deployment use ./install.sh"
  ok "Go: $(go version)"

  if command -v npm >/dev/null 2>&1; then
    info "Rebuilding the frontend static export…"
    ( cd web && npm ci && npm run build:static )
    rm -rf server/webui/dist && cp -r web/out server/webui/dist
    info "Recompiling the single binary with the frontend embedded…"
    CGO_ENABLED=0 go build -tags embedui -trimpath -o artex ./cmd/artex
  else
    warn "npm not found. Compiling the backend without an embedded frontend (run the frontend separately with npm run dev)"
    CGO_ENABLED=0 go build -o artex ./cmd/artex
  fi
  ok "Compiled → ./artex"
  warn "Restart the running artex process to apply the change (the schema migrates on restart)"
}

echo "=============================="
echo "  ARTEX update"
echo "  1) Docker update (pull the new image and recreate)"
echo "  2) local update (recompile with go)"
echo "=============================="
case "$(ask 'Choice' 1)" in
  1) sync_repo; update_docker ;;
  2) sync_repo; update_local ;;
  *) die "Invalid choice" ;;
esac
