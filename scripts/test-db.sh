#!/usr/bin/env bash
# Local Ubuntu development only. Each run owns a new database on the local socket.
set -euo pipefail
db="zeta_test_$(openssl rand -hex 8)"
socket=/var/run/postgresql
sudo -u postgres createdb -h "$socket" -O "$(id -un)" "$db"
trap 'sudo -u postgres dropdb -h "$socket" "$db"' EXIT
psql -X -h "$socket" -d "$db" -v ON_ERROR_STOP=1 -q -c 'create schema auth;create table auth.users(id uuid primary key, role text, email text, email_confirmed_at timestamptz)'
for migration in migrations/*.sql; do
  psql -X -h "$socket" -d "$db" -v ON_ERROR_STOP=1 -q -f "$migration"
done
ZETA_TEST=1 ZETA_TEST_DB="$db" go test -count=1 -v ./...
