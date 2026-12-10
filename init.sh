#!/usr/bin/env bash
# Start the local Velo stack (db + api) and follow the API logs.
# Usage: ./init.sh
set -euo pipefail

if ! command -v docker >/dev/null 2>&1; then
  echo "error: docker is not installed or not on PATH" >&2
  exit 1
fi

COMPOSE="docker compose"
if ! $COMPOSE version >/dev/null 2>&1; then
  if command -v docker-compose >/dev/null 2>&1; then
    COMPOSE="docker-compose"
  else
    echo "error: neither 'docker compose' nor 'docker-compose' is available" >&2
    exit 1
  fi
fi

$COMPOSE up --build -d db api
echo "Waiting for the database to become healthy..."
for i in $(seq 1 30); do
  status=$(docker inspect --format='{{.State.Health.Status}}' velo_db 2>/dev/null || echo "unknown")
  if [ "$status" = "healthy" ]; then
    break
  fi
  sleep 1
done

echo "Streaming API logs (Ctrl+C to stop following; services stay up)..."
$COMPOSE logs -f api
