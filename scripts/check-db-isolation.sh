#!/usr/bin/env bash
set -euo pipefail

if [[ ! -f .env ]]; then
  echo "ERROR: .env not found. Run make setup first."
  exit 1
fi

set -a
source .env
set +a

compose=(docker compose --env-file .env -f deploy/compose/compose.yaml)

check_allowed() {
  local role="$1" password="$2" db="$3"
  local output

  if ! output=$("${compose[@]}" exec -T \
    -e PGPASSWORD="$password" postgres \
    psql -X -w -h 127.0.0.1 -U "${role}_app" \
    -d "$db" -v ON_ERROR_STOP=1 -Atqc 'SELECT 1' 2>&1); then
    echo "FAIL: ${role}_app cannot access its own database: $db"
    echo "$output"
    exit 1
  fi

  if [[ "$output" != "1" ]]; then
    echo "FAIL: unexpected result for ${role}_app on $db: $output"
    exit 1
  fi

  echo "PASS: ${role}_app can access $db"
}

check_denied() {
  local role="$1" password="$2" db="$3"
  local output

  if output=$("${compose[@]}" exec -T \
    -e PGPASSWORD="$password" postgres \
    psql -X -w -h 127.0.0.1 -U "${role}_app" \
    -d "$db" -v ON_ERROR_STOP=1 -Atqc 'SELECT 1' 2>&1); then
    echo "FAIL: ${role}_app unexpectedly accessed $db"
    exit 1
  fi

  if ! grep -Fq "permission denied for database" <<< "$output"; then
    echo "FAIL: unexpected connection error for ${role}_app on $db"
    echo "$output"
    exit 1
  fi

  echo "PASS: ${role}_app is denied access to $db"
}

check_allowed identity "$IDENTITY_DB_PASSWORD" identity
check_allowed catalog "$CATALOG_DB_PASSWORD" catalog
check_allowed orders "$ORDERS_DB_PASSWORD" orders

check_denied identity "$IDENTITY_DB_PASSWORD" catalog
check_denied identity "$IDENTITY_DB_PASSWORD" orders
check_denied catalog "$CATALOG_DB_PASSWORD" identity
check_denied catalog "$CATALOG_DB_PASSWORD" orders
check_denied orders "$ORDERS_DB_PASSWORD" identity
check_denied orders "$ORDERS_DB_PASSWORD" catalog

echo "All database isolation checks passed."
