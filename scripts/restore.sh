#!/usr/bin/env bash
set -euo pipefail
umask 077
# shellcheck source=scripts/pg-client.sh
source "$(dirname "$0")/pg-client.sh"
select_pg_client
: "${PGDATABASE:?Set an empty target database with auth.users}" "${BACKUP_KEY_FILE:?Provide backup passphrase file}"
[[ $(psql -XAtc "select to_regnamespace('zeta') is null and to_regclass('auth.users') is not null") == t ]] || { echo 'Requires empty zeta namespace and restored auth.users' >&2; exit 1; }
tmp=$(mktemp)
trap 'rm -f "$tmp"' EXIT
gpg --batch --pinentry-mode loopback --passphrase-file "$BACKUP_KEY_FILE" --decrypt -- "${1:?Specify encrypted backup}" >"$tmp"
pg_restore -1 --no-owner --no-acl --exit-on-error -d "$PGDATABASE" "$tmp"
