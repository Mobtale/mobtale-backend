#!/usr/bin/env bash
# Runs once when the local Postgres volume is first created.
# A separate database for tests, so `make test` never touches dev data.
set -euo pipefail
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" \
  -v test_db="$MOBTALE_LOCAL_TEST_DB" -v owner="$POSTGRES_USER" <<'SQL'
CREATE DATABASE :"test_db" OWNER :"owner";
SQL
