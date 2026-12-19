#!/usr/bin/env bash
set -euo pipefail

if [[ -e .env ]]; then
  echo ".env already exists; refusing to overwrite local credentials."
  exit 1
fi

tmp="$(mktemp .env.XXXXXX)"
next="${tmp}.next"
cleanup() {
  rm -f "$tmp" "$next"
}
trap cleanup EXIT

chmod 600 "$tmp"
cp .env.example "$tmp"

set_value() {
  local key="$1" value="$2"

  if ! awk -F= -v key="$key" -v value="$value" '
    $1 == key {
      $0 = key "=" value
      found = 1
    }
    { print }
    END {
      if (!found) exit 1
    }
  ' "$tmp" > "$next"; then
    echo "Missing environment variable: $key" >&2
    return 1
  fi

  chmod 600 "$next"
  mv "$next" "$tmp"
}

set_value POSTGRES_ADMIN_PASSWORD "$(openssl rand -hex 24)"
set_value IDENTITY_DB_PASSWORD "$(openssl rand -hex 24)"
set_value CATALOG_DB_PASSWORD "$(openssl rand -hex 24)"
set_value ORDERS_DB_PASSWORD "$(openssl rand -hex 24)"
set_value POSTGRES_PORT "55432"
set_value REDIS_PORT "6379"
set_value NATS_PORT "4222"
set_value NATS_MONITOR_PORT "8222"
set_value RUSTFS_S3_PORT "9000"
set_value RUSTFS_CONSOLE_PORT "9001"
set_value RUSTFS_ACCESS_KEY "sarmiz$(openssl rand -hex 8)"
set_value RUSTFS_SECRET_KEY "$(openssl rand -hex 32)"

chmod 600 "$tmp"
mv "$tmp" .env
trap - EXIT
rm -f "$next"

echo "Created .env with generated local credentials."
