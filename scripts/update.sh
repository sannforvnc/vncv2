#!/usr/bin/env bash
set -euo pipefail
root=${ZETA_ROOT:-"$HOME/.local/share/zetacloud"}
[[ -L "$root/current" ]] || { echo 'No installed release' >&2; exit 1; }
if [[ ${1:-} == --rollback ]]; then
 exec 9>"$root/install.lock"
 flock -n 9
 [[ -x "$root/previous/zetacloud" && -d "$root/previous/dist" ]] || exit 1
 ln -s "$(readlink "$root/previous")" "$root/rollback.$$"
 mv -Tf "$root/rollback.$$" "$root/current"
 echo 'Previous application release selected. Database unchanged. Restart and verify health.'
else
 exec "$(dirname "$0")/install.sh"
fi
