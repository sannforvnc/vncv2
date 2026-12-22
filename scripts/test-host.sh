#!/usr/bin/env bash
# Only on a fresh, disposable CI runner.
set -Eeuo pipefail
[[ ${GITHUB_ACTIONS:-} == true && ! -e /etc/zetacloud && ! -e /opt/zetacloud ]]
umask 077
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
tar xzf release/zetacloud-linux-amd64.tar.gz -C "$tmp"
cd "$tmp"
password=$(openssl rand -hex 24)' !#$%&*()[]{};:?,+@"'
sudo -u postgres psql -X -v ON_ERROR_STOP=1 <<SQL
create role zeta_stage login password '$password';
create database zeta_stage owner zeta_stage;
create database zeta_restore owner zeta_stage;
SQL
export PGHOST=127.0.0.1 PGUSER=zeta_stage PGPASSWORD=$password
for target in zeta_stage zeta_restore; do
 psql -X -v ON_ERROR_STOP=1 -d "$target" -c 'create schema auth; create table auth.users(id uuid primary key,email_confirmed_at timestamptz)'
done
uid=$(psql -XAt -d zeta_stage -c 'insert into auth.users values(gen_random_uuid(),now()) returning id' -q)
psql -X -v ON_ERROR_STOP=1 -d zeta_restore -c "insert into auth.users values('$uid',now())"
cat > runtime.env <<CFG
PGHOST=127.0.0.1
PGUSER=zeta_stage
PGPASSWORD_BASE64=$(printf '%s' "$password" | base64 -w0)
PGDATABASE=zeta_stage
ZETA_FIRST_OWNER=$uid
ZETA_FIRST_MODE=staging
MASTER_KEY_BASE64=$(openssl rand -base64 32)
CFG
sed 's/PGDATABASE=zeta_stage/PGDATABASE=zeta_restore/' runtime.env > restore.env
sudo chown root:root runtime.env restore.env
# Interactive terminal input must never echo secret fields, even on failure.
sudo python3 - <<'PYTEST'
import os, pty, secrets, select, termios, time
pid, fd = pty.fork()
if not pid:
    os.execl("./zetacloud", "./zetacloud", "init-terminal")
secret = secrets.token_hex(18).encode()
transcript = b""
for label in (b"Publishable", b"Secret Key", b"Database Password", b"User UID"):
    while label not in transcript:
        assert select.select([fd], [], [], 5)[0]
        transcript += os.read(fd, 4096)
    for _ in range(100):
        if not termios.tcgetattr(fd)[3] & termios.ECHO:
            break
        time.sleep(.01)
    assert not termios.tcgetattr(fd)[3] & termios.ECHO
    os.write(fd, secret + b"\n")
while select.select([fd], [], [], 5)[0]:
    try:
        block = os.read(fd, 4096)
    except OSError:
        break
    if not block:
        break
    transcript += block
assert os.waitpid(pid, 0)[1] != 0 and secret not in transcript
assert not os.path.exists("/opt/zetacloud/.env")
PYTEST
if [[ ${GITHUB_EVENT_NAME:-} == push && $GITHUB_REPOSITORY == sannforvnc/vncv2 ]]; then
 mkdir download
 curl -fsSL --retry 3 "https://raw.githubusercontent.com/sannforvnc/vncv2/$GITHUB_SHA/install.sh" -o download/install.sh
 cmp install.sh download/install.sh
 sudo ZETA_CONFIG="$tmp/runtime.env" ZETA_REVISION="$GITHUB_SHA" bash download/install.sh
else
 sudo bash install.sh
fi
sudo cmp runtime.env /opt/zetacloud/.env
[[ $(sudo stat -c '%u:%a' /opt/zetacloud/.env) == 0:600 ]]
[[ -z $(ss -Hlt 'sport = :8787') ]]
sudo test -e /etc/zetacloud/configured
if systemctl is-active --quiet zetacloud-setup.service; then exit 1; fi
sudo cmp runtime.env /etc/zetacloud/.env
[[ $(sudo stat -c '%u:%a' /etc/zetacloud/.env) == 0:600 ]]
sudo bash install.sh
sudo cmp runtime.env /etc/zetacloud/runtime.env
[[ $(psql -XAt -d zeta_stage -c "select id from zeta.profiles where role='superadmin'") == "$uid" ]]
[[ $(psql -XAt -d zeta_stage -c "select count(*) from zeta.audit_logs where action='bootstrap'") == 1 ]]
if sudo ./zetacloud setup; then exit 1; fi
sudo systemctl restart zetacloud-api zetacloud-worker
sudo bash health-check.sh
sudo apt-get install -y ufw
sudo ufw --dry-run allow 80/tcp >/dev/null
sudo ufw --dry-run allow 443/tcp >/dev/null

# Exercise a downloaded update against a prior release without customer data.
revision=$(cat REVISION)
previous=0000000000000000000000000000000000000001
[[ $revision != "$previous" ]]
sudo cp -a "/opt/zetacloud/releases/$revision" "/opt/zetacloud/releases/$previous"
printf '%s\n' "$previous" | sudo tee "/opt/zetacloud/releases/$previous/REVISION" >/dev/null
sudo ln -sfn "/opt/zetacloud/releases/$previous" /opt/zetacloud/current
psql -X -v ON_ERROR_STOP=1 -d zeta_stage -c "update zeta.products set title='Preserve during update' where id=1"
# The fixture directory belongs to the unprivileged test runner.
# shellcheck disable=SC2024
if sudo bash install.sh >"$tmp/refused.log" 2>&1; then exit 1; fi
grep -q -- '--update' "$tmp/refused.log"
[[ $(sudo readlink -f /opt/zetacloud/current) == "/opt/zetacloud/releases/$previous" ]]

# Incompatible historical migrations must fail before data or services change.
printf '\n-- incompatible test\n' | sudo tee -a "/opt/zetacloud/releases/$previous/migrations/001.sql" >/dev/null
# shellcheck disable=SC2024
if sudo bash update.sh >"$tmp/incompatible.log" 2>&1; then exit 1; fi
[[ $(sudo readlink -f /opt/zetacloud/current) == "/opt/zetacloud/releases/$previous" ]]
sudo cp migrations/001.sql "/opt/zetacloud/releases/$previous/migrations/001.sql"

if [[ ${GITHUB_EVENT_NAME:-} == push && $GITHUB_REPOSITORY == sannforvnc/vncv2 ]]; then
 sudo ZETA_REVISION="$GITHUB_SHA" bash download/install.sh --update
else
 sudo bash update.sh
fi
[[ $(sudo readlink -f /opt/zetacloud/current) == "/opt/zetacloud/releases/$revision" ]]
sudo cmp runtime.env /etc/zetacloud/runtime.env
[[ $(psql -XAt -d zeta_stage -c "select title from zeta.products where id=1") == 'Preserve during update' ]]
[[ $(sudo find /var/backups/zetacloud -name '*.config.gpg' | wc -l) -ge 1 ]]
sudo bash health-check.sh
sudo bash backup.sh
dump=$(sudo find /var/backups/zetacloud -name '*.dump.gpg' | sort | tail -1)
sudo RESTORE_CONFIG="$tmp/restore.env" bash restore.sh "$dump" <<<RESTORE
[[ $(psql -XAt -d zeta_restore -c 'select count(*) from zeta.products') == 29 ]]
sudo bash uninstall.sh <<<DETACH
