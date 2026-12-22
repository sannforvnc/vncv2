#!/usr/bin/env bash
set -Eeuo pipefail
cd "$(dirname "$0")"
[[ -L /opt/zetacloud/current ]]
for sql in /opt/zetacloud/current/migrations/*.sql; do cmp "$sql" "migrations/${sql##*/}"; done
exec ./install.sh --update
