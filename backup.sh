#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
cd "$(dirname "$0")"
source deploy/env.sh
load_config /etc/zetacloud/runtime.env
source scripts/pg-client.sh
select_pg_client
dir=/var/backups/zetacloud
install -d -m700 "$dir"
exec 8>"$dir/lock"
flock 8
out="$dir/$(date -u +%Y%m%dT%H%M%S)-$$"
scripts/backup.sh "$out.dump.gpg"
decrypt(){ gpg --batch --pinentry-mode loopback --passphrase-file "$BACKUP_KEY_FILE" -d "$1"; }
decrypt "$out.dump.gpg" | pg_restore --file=/dev/null
tar -C /etc/zetacloud -cf - runtime.env | gpg --batch --pinentry-mode loopback --passphrase-file "$BACKUP_KEY_FILE" --symmetric --cipher-algo AES256 >"$out.config.gpg"
decrypt "$out.config.gpg" | tar tf - >/dev/null
find "$dir" -maxdepth 1 -type f -name '????????T??????-*.gpg' -mtime +30 -delete
