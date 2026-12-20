#!/usr/bin/env bash
set -euo pipefail

psql \
  --username "$POSTGRES_USER" \
  --dbname postgres \
  --set ON_ERROR_STOP=1 \
  --set identity_password="$IDENTITY_DB_PASSWORD" \
  --set catalog_password="$CATALOG_DB_PASSWORD" \
  --set orders_password="$ORDERS_DB_PASSWORD" <<'SQL'
CREATE ROLE identity_app LOGIN PASSWORD :'identity_password';
CREATE ROLE catalog_app LOGIN PASSWORD :'catalog_password';
CREATE ROLE orders_app LOGIN PASSWORD :'orders_password';

CREATE DATABASE identity OWNER identity_app;
CREATE DATABASE catalog OWNER catalog_app;
CREATE DATABASE orders OWNER orders_app;

REVOKE CONNECT ON DATABASE identity FROM PUBLIC;
REVOKE CONNECT ON DATABASE catalog FROM PUBLIC;
REVOKE CONNECT ON DATABASE orders FROM PUBLIC;

GRANT CONNECT ON DATABASE identity TO identity_app;
GRANT CONNECT ON DATABASE catalog TO catalog_app;
GRANT CONNECT ON DATABASE orders TO orders_app;
SQL
