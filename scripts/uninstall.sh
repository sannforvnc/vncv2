#!/usr/bin/env bash
set -euo pipefail
root=${ZETA_ROOT:-"$HOME/.local/share/zetacloud"}
[[ -L "$root/current" ]] || exit 0
exec 9>"$root/install.lock"
flock -n 9
read -r -p 'Stop the service first. Type DETACH to remove only the active application link: ' answer
[[ $answer == DETACH ]] || exit 1
unlink "$root/current"
echo 'Release detached. Database, releases, secrets and backups retained.'
