#!/usr/bin/env bash
set -Eeuo pipefail
cd "$(dirname "$0")/.."
work=$(mktemp -d)
trap 'rm -rf -- "$work"' EXIT
source deploy/install-lock.sh
# Hold the lock in this process while a separate installer tries to acquire it.
acquire_install_lock "$work/lock" 1
if bash -c 'source deploy/install-lock.sh; acquire_install_lock "$1" 1' _ "$work/lock" 9>&- 2>"$work/error"; then
 echo 'Installer acquired a lock held by another process' >&2
 exit 1
fi
grep -q 'Installer lain masih berjalan' "$work/error"
exec 9>&-
bash -c 'source deploy/install-lock.sh; acquire_install_lock "$1" 1' _ "$work/lock"
