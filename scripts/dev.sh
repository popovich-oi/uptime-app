#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BACKEND_PID=""
FRONTEND_PID=""

port_in_use() {
  if command -v lsof >/dev/null 2>&1; then
    lsof -nP -iTCP:"$1" -sTCP:LISTEN -t >/dev/null 2>&1
  elif command -v nc >/dev/null 2>&1; then
    nc -z 127.0.0.1 "$1" >/dev/null 2>&1
  else
    return 1
  fi
}

backend_addr="${HTTP_ADDR:-:8080}"
backend_port="${backend_addr##*:}"
frontend_port="${PORT:-3000}"
for port in "$backend_port" "$frontend_port"; do
  if [[ "$port" =~ ^[0-9]+$ ]] && port_in_use "$port"; then
    echo "Port $port is already in use. Stop the existing application or configure another port before starting." >&2
    exit 1
  fi
done

# Keep local sessions valid across restarts without using a shared default key.
if [[ -z "${JWT_SECRET:-}" && -f "$ROOT_DIR/.env" ]]; then
  while IFS= read -r line || [[ -n "$line" ]]; do
    if [[ "$line" == JWT_SECRET=* ]]; then
      JWT_SECRET="${line#JWT_SECRET=}"
      if [[ "$JWT_SECRET" == \"*\" || "$JWT_SECRET" == \'*\' ]]; then
        JWT_SECRET="${JWT_SECRET:1:${#JWT_SECRET}-2}"
      fi
      break
    fi
  done < "$ROOT_DIR/.env"
fi
if [[ -z "${JWT_SECRET:-}" ]]; then
  secret_file="$ROOT_DIR/.env.dev-secret"
  if [[ ! -f "$secret_file" ]]; then
    if ! command -v openssl >/dev/null 2>&1; then
      echo "Set JWT_SECRET (at least 32 bytes) or install openssl to generate a local key." >&2
      exit 1
    fi
    (umask 077; set -o noclobber; openssl rand -hex 32 > "$secret_file") || {
      echo "Could not create local JWT secret at $secret_file." >&2
      exit 1
    }
    echo "Created a persistent local JWT secret in .env.dev-secret."
  fi
  IFS= read -r JWT_SECRET < "$secret_file" || true
fi
if (( ${#JWT_SECRET} < 32 )); then
  echo "JWT_SECRET must contain at least 32 characters." >&2
  exit 1
fi
export JWT_SECRET

if ! command -v docker >/dev/null 2>&1; then
  echo "Docker is required to start PostgreSQL. Start PostgreSQL manually before continuing." >&2
else
  cd "$ROOT_DIR"
  if ! docker info >/dev/null 2>&1; then
    if [[ "$(uname -s)" == "Darwin" ]] && command -v open >/dev/null 2>&1; then
      echo "Starting Docker Desktop..."
      open -a Docker >/dev/null 2>&1 || true
    fi
    for _ in {1..60}; do
      docker info >/dev/null 2>&1 && break
      sleep 1
    done
    if ! docker info >/dev/null 2>&1; then
      echo "Docker daemon is not running. Start Docker Desktop and run this script again." >&2
      exit 1
    fi
  fi
  POSTGRES_PORT="${POSTGRES_PORT:-5432}"
  USE_EXISTING_POSTGRES=false
  existing_postgres="$(docker compose ps -q postgres)"
  if [[ -n "$existing_postgres" ]]; then
    postgres_address="$(docker compose port postgres 5432 | head -n 1)"
    POSTGRES_PORT="${postgres_address##*:}"
    if [[ ! "$POSTGRES_PORT" =~ ^[0-9]+$ ]]; then
      echo "Could not determine the running PostgreSQL container's port." >&2
      exit 1
    fi
    USE_EXISTING_POSTGRES=true
    echo "Using project PostgreSQL on localhost:${POSTGRES_PORT}."
  elif command -v pg_isready >/dev/null 2>&1 && pg_isready -h localhost -p "$POSTGRES_PORT" -U "${POSTGRES_USER:-uptime}" >/dev/null 2>&1; then
    USE_EXISTING_POSTGRES=true
    echo "Using PostgreSQL already running on localhost:${POSTGRES_PORT}."
  fi
  if [[ "$USE_EXISTING_POSTGRES" == false ]]; then
    while port_in_use "$POSTGRES_PORT"; do
      POSTGRES_PORT=$((POSTGRES_PORT + 1))
    done
    export POSTGRES_PORT
    echo "Starting PostgreSQL on localhost:${POSTGRES_PORT}..."
    docker compose up -d postgres
  fi
  if [[ -n "${existing_postgres:-}" || "$USE_EXISTING_POSTGRES" == false ]]; then
    ready=false
    for _ in {1..60}; do
      if docker compose exec -T postgres pg_isready -U "${POSTGRES_USER:-uptime}" -d "${POSTGRES_DB:-uptime}" >/dev/null 2>&1; then
        ready=true
        break
      fi
      sleep 1
    done
    if [[ "$ready" == false ]]; then
      echo "PostgreSQL did not become ready within 60 seconds." >&2
      exit 1
    fi
  fi
  if [[ -z "${DATABASE_URL:-}" ]]; then
    export DATABASE_URL="host=localhost user=${POSTGRES_USER:-uptime} password=${POSTGRES_PASSWORD:-uptime} dbname=${POSTGRES_DB:-uptime} port=${POSTGRES_PORT} sslmode=disable"
  fi
fi

cleanup() {
  trap - INT TERM EXIT
  [[ -z "$BACKEND_PID" ]] || kill "$BACKEND_PID" 2>/dev/null || true
  [[ -z "$FRONTEND_PID" ]] || kill "$FRONTEND_PID" 2>/dev/null || true
  [[ -z "$BACKEND_PID" ]] || wait "$BACKEND_PID" 2>/dev/null || true
  [[ -z "$FRONTEND_PID" ]] || wait "$FRONTEND_PID" 2>/dev/null || true
}

trap cleanup INT TERM EXIT

(
  cd "$ROOT_DIR/backend"
  exec go run ./cmd/server
) &
BACKEND_PID=$!

(
  cd "$ROOT_DIR/frontend"
  exec npm run dev
) &
FRONTEND_PID=$!

while kill -0 "$BACKEND_PID" 2>/dev/null && kill -0 "$FRONTEND_PID" 2>/dev/null; do
  sleep 1
done

exit 1
