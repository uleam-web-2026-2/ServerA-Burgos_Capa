#!/bin/sh
set -eu

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<'SQL'
CREATE ROLE gymcoach_api;
CREATE ROLE gymcoach_pagos_api;
CREATE DATABASE gymcoach_pagos;
SQL

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" \
    -v api_db_password="$API_DB_PASSWORD" \
    -v pagos_db_password="$PAGOS_DB_PASSWORD" <<'SQL'
ALTER ROLE gymcoach_api LOGIN PASSWORD :'api_db_password';
ALTER ROLE gymcoach_pagos_api LOGIN PASSWORD :'pagos_db_password';
SQL
