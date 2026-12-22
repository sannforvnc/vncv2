#!/usr/bin/env bash
set -Eeuo pipefail
cd "$(dirname "$0")"
[[ -L /opt/zetacloud/current ]]
if cmp -s REVISION /opt/zetacloud/current/REVISION && [[ -f /etc/zetacloud/runtime.env ]]; then exec ./health-check.sh; fi
for sql in /opt/zetacloud/current/migrations/*.sql; do cmp "$sql" "migrations/${sql##*/}"; done
exec ./install.sh --update
