#!/usr/bin/env bash
# Build and install private releases from a checked-out source tree.
set -euo pipefail
umask 077
cd "$(dirname "$0")/.."
: "${PGDATABASE:?Set PostgreSQL connection variables}"
root=${ZETA_ROOT:-"$HOME/.local/share/zetacloud"}
[[ "$root" = /* && "$root" != / && $EUID != 0 ]] || { echo 'Use a dedicated non-root account with an absolute installation path.' >&2; exit 1; }
for bin in npm node go pg_dump psql gpg flock; do command -v "$bin" >/dev/null; done
mkdir -p "$root/releases" "$root/backups"
exec 9>"$root/install.lock"
flock -n 9
work=$(mktemp -d "$root/releases/build.XXXXXXXX")
trap 'rm -rf "$work"' EXIT
cp -r -- src *.go setup.html package*.json go.mod go.sum index.html vite.config.js tsconfig.json "$work/"
(
 cd "$work"
 npm ci --ignore-scripts --no-audit --no-fund
 npm run build
 go build -trimpath -o zetacloud .
)
release=$(mktemp -d "$root/releases/release.XXXXXXXX")
mv "$work/dist" "$work/zetacloud" "$release/"
cp Caddyfile "$release/"
if [[ $(psql -XAt -v ON_ERROR_STOP=1 -c "select to_regnamespace('zeta') is not null") == t ]]; then
 scripts/backup.sh "$root/backups/$(basename "$release").gpg"
fi
scripts/migrate.sh
if [[ -L "$root/current" ]]; then
 ln -s "$(readlink "$root/current")" "$work/previous"
 mv -Tf "$work/previous" "$root/previous"
fi
ln -s "$release" "$work/current"
mv -Tf "$work/current" "$root/current"
echo 'Private release staged. Start from current/ with protected runtime variables, then run scripts/health-check.sh.'
