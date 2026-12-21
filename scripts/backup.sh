#!/usr/bin/env bash
set -euo pipefail
umask 077
# shellcheck source=scripts/pg-client.sh
source "$(dirname "$0")/pg-client.sh"
select_pg_client
: "${PGDATABASE:?Set PostgreSQL connection through PG variables}" "${BACKUP_KEY_FILE:?Provide a protected backup passphrase file}"
out=${1:?Specify a new backup path}
tmp=$(mktemp "${out}.XXXXXX")
trap 'rm -f "$tmp"' EXIT
pg_dump -Fc -n zeta --no-owner --no-acl | gpg --batch --pinentry-mode loopback --passphrase-file "$BACKUP_KEY_FILE" --symmetric --cipher-algo AES256 >"$tmp"
ln -T "$tmp" "$out"
