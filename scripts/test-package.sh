#!/usr/bin/env bash
# Local package smoke, isolated socket database and no external integrations.
set -Eeuo pipefail
umask 077
work=$(mktemp -d)
name=zeta_pack_$(openssl rand -hex 6)
user=$(id -un)
sudo -u postgres createdb -O "$user" "$name"
cleanup(){
 if [[ -n ${worker:-} ]] && kill -0 "$worker" 2>/dev/null; then kill "$worker"; wait "$worker"; fi
 sudo -u postgres dropdb "$name"
 sudo -u postgres dropdb --if-exists "${name}_restore"
 rm -rf "$work"
}
trap cleanup EXIT
(cd release && sha256sum -c SHA256SUMS)
tar -C "$work" -xzf release/zetacloud-linux-amd64.tar.gz
cd "$work"
unset DATABASE_URL SUPABASE_URL SUPABASE_PUBLISHABLE_KEY MASTER_KEY_BASE64
export PGHOST=/var/run/postgresql PGDATABASE=$name BACKUP_KEY_FILE="$work/key"
openssl rand -base64 48 > "$BACKUP_KEY_FILE"
psql -X -v ON_ERROR_STOP=1 -c 'create schema auth;create table auth.users(id uuid primary key)'
scripts/migrate.sh
scripts/migrate.sh
if ZETA_REQUIRE_AUTH=1 ./zetacloud >error.log 2>&1; then exit 1; fi
grep -q SUPABASE_URL error.log
ZETA_PROCESS=worker ./zetacloud &
worker=$!
for _ in {1..25}; do
 if [[ $(psql -XAtc 'select count(*) from zeta.worker_health where healthy') == 4 ]]; then break; fi
 sleep 1
done
[[ $(psql -XAtc 'select count(*) from zeta.worker_health where healthy') == 4 ]]
kill -TERM "$worker"
wait "$worker"
unset worker
scripts/backup.sh "$work/db.gpg"
sudo -u postgres createdb -U postgres -O "$user" "${name}_restore"
export PGDATABASE="${name}_restore"
psql -X -v ON_ERROR_STOP=1 -c 'create schema auth;create table auth.users(id uuid primary key)'
scripts/restore.sh "$work/db.gpg"
[[ $(psql -XAtc 'select count(*) from zeta.products') == 29 ]]
if scripts/restore.sh "$work/db.gpg"; then exit 1; fi
