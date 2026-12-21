#!/usr/bin/env bash
set -Eeuo pipefail
umask 077
cd "$(dirname "$0")"
[[ $EUID == 0 ]] || { echo 'Use sudo bash install.sh inside a verified release bundle'; exit 1; }
[[ -s REVISION && -x zetacloud && -s dist/index.html ]] || { echo 'Extract the verified linux-amd64 bundle first'; exit 1; }
base=/opt/zetacloud
conf=/etc/zetacloud
stage=preflight
old=
switched=0
exec 9>/run/zetacloud.install.lock
flock -n 9
log=/var/log/zetacloud-install.log
step(){ stage=$1; echo "$(date -u +%FT%TZ) $stage" | tee -a "$log"; }
failure(){
 trap - ERR
 echo "Failed: $stage (line $1). Check configuration and service journal; data retained." | tee -a "$log" >&2
 if [[ $switched == 1 && -n $old ]]; then
  ln -s "$old" "$base/rollback.$$"
  mv -Tf "$base/rollback.$$" "$base/current"
  systemctl restart zetacloud-api zetacloud-worker
  echo 'Previous binary reselected. Check health and schema compatibility.' >&2
 fi
 exit 1
}
trap 'failure "$LINENO"' ERR
step preflight
source /etc/os-release
[[ $ID == ubuntu && ( $VERSION_ID == 22.04 || $VERSION_ID == 24.04 ) && $(uname -m) == x86_64 && -d /run/systemd/system ]]
[[ $(df -Pk /opt | awk 'END{print $4}') -ge 2097152 && $(awk '/MemTotal/{print $2}' /proc/meminfo) -ge 1000000 ]]
rev=$(cat REVISION)
[[ $rev =~ ^[0-9a-f]{40}$ ]]
if [[ -L $base/current ]]; then
 old=$(readlink -f "$base/current")
 [[ $old == "$base/releases/"* ]]
 if [[ $old != "$base/releases/$rev" && ${1:-} != --update ]]; then echo 'Use update.sh'; exit 1; fi
else
 [[ -z $(ss -Hlt 'sport = :8080') ]]
fi
mode=${ZETA_MODE:-staging}
[[ -f $conf/public ]] && mode=public
[[ $mode == staging || $mode == public ]]
step configuration
install -d -m700 "$conf"
source deploy/env.sh
if [[ ! -f $conf/runtime.env ]]; then
 input=${ZETA_CONFIG:-$PWD/runtime.env}
 load_config "$input"
 install -m600 "$input" "$conf/runtime.env"
fi
load_config "$conf/runtime.env"
if [[ ! -e $BACKUP_KEY_FILE ]]; then openssl rand -base64 48 > "$BACKUP_KEY_FILE"; fi
[[ -s $BACKUP_KEY_FILE ]]
step dependencies
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -qy ca-certificates curl gnupg postgresql-client
step database
version=$(psql -XAt -v ON_ERROR_STOP=1 -c 'show server_version_num')
[[ $version -ge 150000 ]]
dump=$(pg_dump --version | awk '{print int($3)}')
if (( dump < version/10000 )); then
 client="postgresql-client-$((version/10000))"
 if ! apt-cache show "$client" >/dev/null 2>&1; then bash scripts/pg-repo.sh; fi
 apt-get install -qy "$client"
 dump=$(pg_dump --version | awk '{print int($3)}')
 (( dump >= version/10000 ))
fi
schema=$(psql -XAt -v ON_ERROR_STOP=1 -c "select to_regnamespace('zeta') is not null")
if [[ $schema == t ]]; then ./backup.sh; fi
scripts/migrate.sh
step services
if ! id zetacloud >/dev/null 2>&1; then useradd --system --user-group --home-dir /nonexistent --shell /usr/sbin/nologin zetacloud; fi
[[ $(id -u zetacloud) != 0 ]]
install -d -m755 "$base" "$base/releases"
dest=$base/releases/$rev
if [[ ! -d $dest ]]; then
 tmp=$(mktemp -d "$base/releases/stage.XXXXXXXX")
 trap 'rm -rf -- "$tmp"' EXIT
 cp -r -- zetacloud REVISION dist scripts deploy migrations ./*.sh Caddyfile "$tmp/"
 chmod -R u=rwX,go=rX "$tmp"
 mv -T "$tmp" "$dest"
fi
for role in api worker; do
 sed "s/%i/$role/g" deploy/zetacloud@.service >"/etc/systemd/system/zetacloud-$role.service"
done
install -m644 deploy/zetacloud-backup.* /etc/systemd/system/
ln -s "$dest" "$base/link.$$"
mv -Tf "$base/link.$$" "$base/current"
switched=1
systemctl daemon-reload
systemctl enable zetacloud-api zetacloud-worker
systemctl enable --now zetacloud-backup.timer
systemctl restart zetacloud-api zetacloud-worker
step health
./health-check.sh
if [[ $mode == public ]]; then
 step public
 [[ ${ZETA_REQUIRE_AUTH:-} == 1 && $PGHOST != /var/run/postgresql && $PGHOST != 127.0.0.1 ]]
 for domain in zetacloud admin login console vnc api-zetav1; do getent ahosts "$domain.zeetasi.cloud" >/dev/null; done
 if [[ ! -e /etc/caddy/Caddyfile ]]; then
  [[ -z $(ss -Hlt '( sport = :80 or sport = :443 )') ]]
  apt-get install -qy caddy ufw
  caddy validate --config Caddyfile --adapter caddyfile
  install -m644 Caddyfile /etc/caddy/Caddyfile
 else
  cmp Caddyfile /etc/caddy/Caddyfile
 fi
 ufw allow 80/tcp
 ufw allow 443/tcp
 systemctl enable --now caddy
 systemctl reload caddy
 touch "$conf/public"
 ./health-check.sh
fi
step "Healthy: $rev ($mode). Securely escrow /etc/zetacloud/backup.key separately."
