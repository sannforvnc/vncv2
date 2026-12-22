#!/usr/bin/env bash
set -Eeuo pipefail
cd "$(dirname "$0")"
[[ -L /opt/zetacloud/current ]] || { echo 'Instalasi sebelumnya tidak ditemukan. Konfigurasi dan data dipertahankan.' >&2; exit 1; }
shopt -s nullglob
previous=(/opt/zetacloud/current/migrations/*.sql)
(( ${#previous[@]} > 0 )) || { echo 'Migrasi instalasi sebelumnya tidak ditemukan. Update dihentikan.' >&2; exit 1; }
for sql in "${previous[@]}"; do
 if ! cmp -s "$sql" "migrations/${sql##*/}"; then
  echo "Migrasi ${sql##*/} berbeda atau tidak dapat dibaca. Update dihentikan; data dipertahankan." >&2
  exit 1
 fi
done
exec ./install.sh --update
