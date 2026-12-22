#!/usr/bin/env bash
# Only on a fresh, disposable CI runner.
set -Eeuo pipefail
[[ ${GITHUB_ACTIONS:-} == true && ! -e /etc/zetacloud && ! -e /opt/zetacloud ]]
umask 077
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
tar xzf release/zetacloud-linux-amd64.tar.gz -C "$tmp"
cd "$tmp"
password=$(openssl rand -hex 24)
sudo -u postgres psql -X -v ON_ERROR_STOP=1 <<SQL
create role zeta_stage login password '$password';
create database zeta_stage owner zeta_stage;
create database zeta_restore owner zeta_stage;
SQL
export PGHOST=127.0.0.1 PGUSER=zeta_stage PGPASSWORD=$password
for target in zeta_stage zeta_restore; do
 psql -X -v ON_ERROR_STOP=1 -d "$target" -c 'create schema auth; create table auth.users(id uuid primary key)'
done
cat > runtime.env <<CFG
PGHOST=127.0.0.1
PGUSER=zeta_stage
PGPASSWORD=$password
PGDATABASE=zeta_stage
MASTER_KEY_BASE64=$(openssl rand -base64 32)
CFG
sed 's/PGDATABASE=zeta_stage/PGDATABASE=zeta_restore/' runtime.env > restore.env
sudo chown root:root runtime.env restore.env
if [[ ${GITHUB_EVENT_NAME:-} == push && $GITHUB_REPOSITORY == sannforvnc/vncv2 ]]; then
 mkdir download
 curl -fsSL --retry 3 "https://raw.githubusercontent.com/sannforvnc/vncv2/$GITHUB_SHA/install.sh" -o download/install.sh
 cmp install.sh download/install.sh
 sudo ZETA_REVISION="$GITHUB_SHA" ZETA_CONFIG="$tmp/runtime.env" bash download/install.sh
else
 sudo bash install.sh
fi
sudo bash install.sh
sudo systemctl restart zetacloud-api zetacloud-worker
sudo bash health-check.sh
sudo bash backup.sh
dump=$(sudo find /var/backups/zetacloud -name '*.dump.gpg' | sort | tail -1)
sudo RESTORE_CONFIG="$tmp/restore.env" bash restore.sh "$dump" <<<RESTORE
[[ $(psql -XAt -d zeta_restore -c 'select count(*) from zeta.products') == 29 ]]
sudo bash uninstall.sh <<<DETACH
