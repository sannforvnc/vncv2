#!/usr/bin/env bash
set -Eeuo pipefail
cd "$(dirname "$0")"
source deploy/env.sh
load_config "${RESTORE_CONFIG:?Provide separate empty target config}"
read -r -p "Type RESTORE for empty target: " answer
[[ $answer == RESTORE ]]
exec scripts/restore.sh "${1:?encrypted dump}"
