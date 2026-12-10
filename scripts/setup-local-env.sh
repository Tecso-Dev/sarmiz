#!/usr/bin/env bash
set -euo pipefail

if [[ -e .env ]]; then
  echo ".env already exists; refusing to overwrite local credentials."
  exit 1
fi

cp .env.example .env
set_value() {
  local key="$1" value="$2"
  sed -i "s|^${key}=.*|${key}=${value}|" .env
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

chmod 600 .env
echo "Created .env with generated local credentials."
