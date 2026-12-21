#!/usr/bin/env bash
set -euo pipefail
umask 077
export PGDATABASE PGHOST PGUSER ZETA_ROOT
PGDATABASE="zeta_install_$(openssl rand -hex 8)" PGHOST=/var/run/postgresql PGUSER="$(id -un)"
ZETA_ROOT="$(mktemp -d)"
export BACKUP_KEY_FILE="$ZETA_ROOT/key"
openssl rand -base64 32 > "$BACKUP_KEY_FILE"
sudo -u postgres createdb -U postgres -h "$PGHOST" -O "$PGUSER" "$PGDATABASE"
trap 'sudo -u postgres dropdb -U postgres -h "$PGHOST" "$PGDATABASE"; rm -rf "$ZETA_ROOT"' EXIT
psql -X -v ON_ERROR_STOP=1 -c 'create schema auth; create table auth.users(id uuid primary key)'
scripts/install.sh
first=$(readlink "$ZETA_ROOT/current")
psql -X -v ON_ERROR_STOP=1 -c "update zeta.products set title='Keep me' where id=1"
scripts/update.sh
[[ $(psql -XAtc "select count(*)=29 and bool_or(title='Keep me') from zeta.products") == t ]]
[[ $(readlink "$ZETA_ROOT/current") != "$first" ]]
test -s "$ZETA_ROOT/backups/$(basename "$(readlink "$ZETA_ROOT/current")").gpg"
scripts/update.sh --rollback
[[ $(readlink "$ZETA_ROOT/current") == "$first" ]]
scripts/uninstall.sh <<<DETACH
[[ ! -L "$ZETA_ROOT/current" && -x "$first/zetacloud" ]]
