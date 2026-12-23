#!/usr/bin/env bash
# ARTEX install script: 1) all-in-Docker  2) local compile and run
set -euo pipefail
cd "$(cd "$(dirname "$0")" && pwd)"

info(){ printf '\033[36m[*]\033[0m %s\n' "$*"; }
ok(){   printf '\033[32m[+]\033[0m %s\n' "$*"; }
warn(){ printf '\033[33m[!]\033[0m %s\n' "$*"; }
die(){  printf '\033[31m[x]\033[0m %s\n' "$*" >&2; exit 1; }
ask(){  local p="$1" d="${2:-}" a; read -rp "$p${d:+ [$d]}: " a; echo "${a:-$d}"; }
rand(){ head -c 18 /dev/urandom | base64 | tr -dc 'A-Za-z0-9' | head -c 24; }

# ── detect Docker / install it ──────────────────
ensure_docker(){
  if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
    ok "docker and docker compose are available"; return
  fi
  warn "docker / docker compose not found"
  case "$(uname -s)" in
    Linux)
      if [ "$(ask 'Install Docker automatically? (y/n)' y)" = y ]; then
        curl -fsSL https://get.docker.com | sh
        sudo usermod -aG docker "$USER" || true
        ok "Docker installed (log out and back in before using it without sudo)"
      else
        die "Install docker yourself, then run this script again"
      fi ;;
    Darwin) die "On macOS install Docker Desktop first: https://www.docker.com/products/docker-desktop/" ;;
    *)      die "Install docker yourself, then run this script again" ;;
  esac
}

# ── 1) all-in-Docker ──────────────────────────────
install_docker(){
  ensure_docker
  if [ ! -f .env ]; then
    cp .env.example .env 2>/dev/null || true
    local pw key
    pw="$(ask 'Postgres password (press Enter to generate one)' "$(rand)")"
    key="$(ask 'ANTHROPIC_API_KEY (optional, can be set later in the UI)' '')"
    sed -i.bak "s|^POSTGRES_PASSWORD=.*|POSTGRES_PASSWORD=${pw}|" .env
    sed -i.bak "s|^ANTHROPIC_API_KEY=.*|ANTHROPIC_API_KEY=${key}|" .env
    rm -f .env.bak
    ok "Wrote .env (POSTGRES_PASSWORD set)"
  else
    info "Using the existing .env as is"
  fi
  info "Pulling the image and starting…"
  docker compose pull || true
  if ! docker compose up -d; then
    warn "Could not pull or start ghcr.io/jiwoochris/artex-global (check that ARTEX_TAG in .env is a published tag and that the network works)"
    warn "You can rerun this script and pick \"2) local run (go compile)\", or build with the \"single binary from source\" path in the README"
    die "Docker Compose (all-in-Docker) startup failed"
  fi
  ok "Started → http://localhost:8787"
  info "On first visit, /setup asks for the setup token before you can create the admin password"
  info "Find the setup token: docker compose logs artex | grep -F '[auth]'   (the default bind address is 127.0.0.1; change it with ARTEX_BIND in .env)"
  info "Follow the logs: docker compose logs -f artex"
}

# ── 2) local compile and run ────────────────────────
install_local(){
  echo "How should the database be provided?"
  echo "  1) Connect to an existing PostgreSQL"
  echo "  2) Start a PostgreSQL in Docker (requires docker)"
  case "$(ask 'Choice' 1)" in
    2)
      ensure_docker
      local pw; pw="$(ask 'Postgres password (press Enter for a random one)' "$(rand)")"
      docker run -d --name artex-pg -p 5432:5432 \
        -e POSTGRES_USER=artex -e POSTGRES_PASSWORD="$pw" -e POSTGRES_DB=artex \
        -v artex-pg:/var/lib/postgresql/data postgres:16-alpine
      DB_HOST=127.0.0.1 DB_PORT=5432 DB_USER=artex DB_PASS="$pw" DB_NAME=artex DB_SSL=disable ;;
    *)
      DB_HOST="$(ask 'Database host' 127.0.0.1)"
      DB_PORT="$(ask 'Port' 5432)"
      DB_USER="$(ask 'User' artex)"
      DB_PASS="$(ask 'Password' '')"
      DB_NAME="$(ask 'Database name' artex)"
      DB_SSL="$(ask 'sslmode (disable/require)' disable)" ;;
  esac

  # write config.json
  cat > config.json <<JSON
{
  "database": {
    "host": "${DB_HOST}",
    "port": ${DB_PORT},
    "user": "${DB_USER}",
    "password": "${DB_PASS}",
    "dbname": "${DB_NAME}",
    "sslmode": "${DB_SSL}"
  }
}
JSON
  ok "Wrote config.json"

  # check the Go toolchain
  command -v go >/dev/null 2>&1 || die "Go not found. Install Go (>=1.26) first: https://go.dev/dl/"
  ok "Go: $(go version)"

  # embedding the frontend needs a static build from node
  if command -v npm >/dev/null 2>&1; then
    info "Building the frontend static export…"
    ( cd web && npm ci && npm run build:static )
    rm -rf server/webui/dist && mkdir -p server/webui && cp -r web/out server/webui/dist
    info "Compiling the single binary with the frontend embedded…"
    CGO_ENABLED=0 go build -tags embedui -trimpath -o artex ./cmd/artex
  else
    warn "npm not found: compiling the backend without an embedded frontend (run the frontend separately with npm run dev)"
    CGO_ENABLED=0 go build -o artex ./cmd/artex
  fi
  ok "Compiled → ./artex"

  info "Starting… (Ctrl-C to stop). It binds 127.0.0.1:8787 by default; on first visit enter the [auth] setup token from the log below at /setup"
  ./artex
}

echo "=============================="
echo "  ARTEX install"
echo "  1) all-in-Docker"
echo "  2) local run (go compile)"
echo "=============================="
case "$(ask 'Choice' 1)" in
  1) install_docker ;;
  2) install_local ;;
  *) die "Invalid choice" ;;
esac
