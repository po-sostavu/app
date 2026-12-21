#!/usr/bin/env bash
# Run from apps/api. Use the already built images and unique resources per run.
set -euo pipefail

project="posostavu-integration-$(openssl rand -hex 10)"
export COMPOSE_DISABLE_ENV_FILE=1
POSTGRES_PASSWORD="$(openssl rand -hex 32)"
APP_DB_PASSWORD="$(openssl rand -hex 32)"
MIGRATOR_DB_PASSWORD="$(openssl rand -hex 32)"
export POSTGRES_PASSWORD APP_DB_PASSWORD MIGRATOR_DB_PASSWORD

compose=(docker compose -p "$project" -f ../../infra/compose.integration.yaml)
cleanup() {
  "${compose[@]}" --profile tools down --volumes
}
trap cleanup EXIT

"${compose[@]}" up --wait --wait-timeout 90 --no-build -d postgres
"${compose[@]}" run --rm --no-deps -T migrate up
address=$("${compose[@]}" port postgres 5432)
if [[ ! $address =~ ^127\.0\.0\.1:[0-9]+$ ]]; then
  echo 'Missing loopback port for the integration database' >&2
  exit 1
fi

# Packages share the test quota. Contention within each test is deliberate.
export DB_HOST=127.0.0.1 DB_PORT="${address##*:}" DB_NAME=posostavu DB_SSLMODE=disable
export DB_USER=posostavu_app DB_PASSWORD="$APP_DB_PASSWORD" POSOSTAVU_TEST_DB=1
go test -p 1 -race -count=1 -tags=integration ./...
