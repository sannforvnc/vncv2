#!/usr/bin/env bash
set +x
set -Eeuo pipefail
export LC_ALL=C
umask 077
cd "$(dirname "$0")"
[[ $EUID == 0 ]] || { echo 'Use sudo bash install.sh'; exit 1; }
[[ $# -eq 0 || ( $# -eq 1 && $1 == --update ) ]] || { echo 'Usage: sudo bash install.sh [--update]' >&2; exit 1; }
# A downloaded script builds from a matching Git revision. Never source
# companion files from the download directory.
if [[ ! -f REVISION || ! -x zetacloud || ! -s dist/index.html ]]; then
 stage=preflight
 trap 'echo "Bootstrap failed: $stage (line $LINENO)" >&2' ERR
 source /etc/os-release
 [[ $ID == ubuntu && ( $VERSION_ID == 22.04 || $VERSION_ID == 24.04 ) && $(uname -m) == x86_64 && -d /run/systemd/system ]]
 [[ $(nproc) -ge 1 && $(df -Pk /var | awk 'END{print $4}') -ge 8388608 && $(awk '/MemTotal/{print $2}' /proc/meminfo) -ge 1900000 ]]
 revision=${ZETA_REVISION:-main}
 [[ $revision == main || $revision =~ ^[0-9a-f]{40}$ ]]
 stage=dependencies
 export DEBIAN_FRONTEND=noninteractive
 apt-get update -q
 apt-get install -qy git ca-certificates curl openssl iproute2
 if ! command -v docker >/dev/null; then apt-get install -qy docker.io; fi
 systemctl enable --now docker
 docker info >/dev/null
 stage=network
 getent ahosts github.com >/dev/null
 stage=source
 work=$(mktemp -d /var/tmp/zetacloud.XXXXXXXX)
 cleanup(){
  if [[ -n ${cid:-} ]]; then docker rm "$cid" >/dev/null; fi
  rm -rf -- "$work"
 }
 trap cleanup EXIT
 git init -q "$work/app"
 git -C "$work/app" fetch -q --depth=1 https://github.com/sannforvnc/vncv2.git "$revision"
 git -C "$work/app" checkout -q --detach FETCH_HEAD
 cmp install.sh "$work/app/install.sh"
 config=${ZETA_CONFIG:-}
 if [[ -z $config ]]; then
  if [[ -e .env ]]; then config=$PWD/.env; elif [[ -e runtime.env ]]; then config=$PWD/runtime.env; fi
 fi
 [[ -z $config || $config == /* ]]
 cd "$work/app"
 git rev-parse HEAD >REVISION
 stage=build
 docker build -q -f deploy/Buildfile . >"$work/image"
 cid=$(docker create "$(cat "$work/image")" /zetacloud)
 docker cp "$cid:/zetacloud" .
 docker cp "$cid:/dist" .
 stage=install
 if [[ -L /opt/zetacloud/current && ${1:-} != --update && -t 0 ]] && ! cmp -s REVISION /opt/zetacloud/current/REVISION; then
  read -rp 'Versi sebelumnya terdeteksi. Lanjutkan update dan pertahankan konfigurasi? [y/N] ' answer
  [[ $answer == y || $answer == Y ]] || exit 1
  set -- --update
 fi
 if [[ ${1:-} == --update ]]; then
  ZETA_CONFIG=$config bash ./update.sh
 else
  ZETA_CONFIG=$config bash ./install.sh
 fi
 trap - EXIT
 cleanup
 exit 0
fi
[[ -s REVISION && -x zetacloud && -s dist/index.html ]] || { echo 'Extract the verified linux-amd64 bundle first'; exit 1; }
base=/opt/zetacloud
conf=/etc/zetacloud
stage=preflight
old=
switched=0
source deploy/install-lock.sh
acquire_install_lock /run/zetacloud.install.lock 60
log=/var/log/zetacloud-install.log
step(){ stage=$1; echo "$(date -u +%FT%TZ) $stage" | tee -a "$log"; }
failure(){
 trap - ERR
 echo "Failed: $stage (line $1). Check configuration and service journal; data retained." | tee -a "$log" >&2
 if [[ $switched == 1 && -n $old ]]; then
  ln -s "$old" "$base/rollback.$$"
  mv -Tf "$base/rollback.$$" "$base/current"
  if [[ -e $conf/configured ]]; then systemctl restart zetacloud-api zetacloud-worker; else systemctl stop zetacloud-api zetacloud-worker; fi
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
 if [[ $old != "$base/releases/$rev" ]]; then
  if [[ ${1:-} != --update ]]; then
   echo 'Existing installation detected. Run the downloaded installer again with --update.' >&2
   exit 1
  fi
  # Protect direct bundle calls as well as calls routed through update.sh.
  for sql in "$old"/migrations/*.sql; do
   cmp "$sql" "migrations/${sql##*/}"
  done
 fi
else
 [[ -z $(ss -Hlt 'sport = :8080') ]]
fi
mode=${ZETA_MODE:-public}
if [[ -f $conf/configured && ! -f $conf/public && -z ${ZETA_MODE:-} ]]; then
 mode=staging
 if [[ -t 0 ]]; then
  read -rp 'Aktifkan enam domain publik melalui Caddy? [Y/n] ' answer
  if [[ -z $answer || $answer == y || $answer == Y ]]; then mode=public; fi
 fi
fi
[[ -f $conf/public ]] && mode=public
[[ $mode == staging || $mode == public ]]
step configuration
install -d -m700 "$conf"
install -d -m755 "$base"
source deploy/env.sh
for unit in zetacloud-activate.path zetacloud-setup.service; do
 if [[ -f /etc/systemd/system/$unit ]]; then systemctl disable --now "$unit"; fi
done
if [[ -f /etc/systemd/system/zetacloud-activate.service ]]; then systemctl stop zetacloud-activate.service; fi
if [[ -f $conf/runtime.env && -e $base/.env ]]; then
 cmp -s "$conf/runtime.env" "$base/.env" || { echo 'Konfigurasi /opt dan /etc berbeda. Keduanya dipertahankan.' >&2; exit 1; }
fi
if [[ ! -e $base/supabase-root-2021.crt ]]; then
 install -m644 deploy/supabase-root-2021.crt "$base/"
fi
cmp deploy/supabase-root-2021.crt "$base/supabase-root-2021.crt"
if [[ ! -e $conf/runtime.env ]]; then
 [[ ! -L $conf/runtime.env ]]
 if [[ -e $conf/.env ]]; then
  pending=$conf/.env
 elif [[ -e $base/.env ]]; then
  pending=$base/.env
 elif [[ -n ${ZETA_CONFIG:-} ]]; then
  pending=$ZETA_CONFIG
 elif [[ -e .env ]]; then
  pending=$PWD/.env
 elif [[ -e runtime.env ]]; then
  pending=$PWD/runtime.env
 else
  [[ -t 0 ]] || { echo 'Terminal interaktif atau konfigurasi root diperlukan.' >&2; exit 1; }
  [[ ! -e $conf/configured && ! -e $conf/owner-initialized && ! -L $base/.env ]]
  ./zetacloud init-terminal
  pending=$base/.env
 fi
fi
load_config "${pending:-$conf/runtime.env}"
if [[ ( ! -t 0 || ${ZETA_REQUIRE_AUTH:-} != 1 ) && ! -e $conf/configured && -n ${ZETA_FIRST_MODE:-} ]]; then mode=${ZETA_MODE:-$ZETA_FIRST_MODE}; fi
if [[ ${ZETA_REQUIRE_AUTH:-} == 1 ]]; then
 step supabase-auth
 printf 'header = "apikey: %s"\n' "$SUPABASE_PUBLISHABLE_KEY" |
  curl --config - --fail --silent --show-error --max-time 10 "$SUPABASE_URL/auth/v1/settings" |
  grep -Eq '"external"[[:space:]]*:'
fi
if [[ ! -e $BACKUP_KEY_FILE ]]; then openssl rand -base64 48 > "$BACKUP_KEY_FILE"; fi
[[ -s $BACKUP_KEY_FILE ]]
step dependencies
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -qy ca-certificates curl gnupg postgresql-client
step database
./zetacloud check-db
version=$(psql -XAt -v ON_ERROR_STOP=1 -c 'show server_version_num')
[[ $version -ge 150000 ]]
client="postgresql-client-$((version/10000))"
if [[ ! -x /usr/lib/postgresql/$((version/10000))/bin/pg_dump ]]; then
 if ! apt-cache show "$client" >/dev/null 2>&1; then bash scripts/pg-repo.sh; fi
 apt-get install -qy "$client"
fi
source scripts/pg-client.sh
select_pg_client
if [[ -n ${pending:-} ]]; then
 if [[ $pending != "$conf/.env" ]]; then
  [[ ! -L $conf/.env ]]
  install -m600 "$pending" "$conf/.env"
 fi
 ln "$conf/.env" "$conf/runtime.env"
fi
if [[ ! -e $base/.env ]]; then
 [[ ! -L $base/.env ]]
 install -m600 "$conf/runtime.env" "$base/.env"
fi
[[ ! -L $base/.env && $(stat -c '%u:%a' "$base/.env") == 0:600 ]]
cmp "$conf/runtime.env" "$base/.env"
schema=$(psql -XAt -v ON_ERROR_STOP=1 -c "select to_regnamespace('zeta') is not null")
if [[ $schema == t ]]; then ./backup.sh; fi
scripts/migrate.sh
if [[ -n ${ZETA_FIRST_OWNER:-} && ! -e $conf/owner-initialized ]]; then
 step first-owner
 scripts/bootstrap-admin.sh "$ZETA_FIRST_OWNER"
 touch "$conf/owner-initialized"
fi
if [[ -t 0 && -n ${ZETA_FIRST_OWNER:-} && ! -e $conf/integrations-prompted ]]; then
 step integrations
 ./zetacloud init-integrations
 touch "$conf/integrations-prompted"
fi
if [[ $mode == public ]]; then
 step dns-and-ports
 apt-get install -qy dnsutils iproute2
 [[ ${ZETA_REQUIRE_AUTH:-} == 1 && $PGHOST != /var/run/postgresql && $PGHOST != 127.0.0.1 ]]
 source deploy/public.sh
 check_routes
 prepare_proxy
fi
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
 systemctl enable --now caddy
 systemctl reload caddy
 systemctl is-active --quiet caddy
 for domain in zetacloud admin login console vnc api-zetav1; do
  url="https://$domain.zeetasi.cloud"
  echo "HTTPS: $url"
  curl --retry 6 --retry-delay 5 --retry-all-errors -fsS --max-time 10 "$url/api/health" | grep -qF '"database":"ok"'
  curl -fsS --max-time 10 "$url/" | grep -qi '<html'
 done
 ./zetacloud check-wss
 touch "$conf/public"
fi
./zetacloud check-integrations
touch "$conf/configured"
step "Healthy: $rev ($mode). Securely escrow /etc/zetacloud/backup.key separately."
echo 'Backend: OK | Frontend: OK | Database: OK | Worker: OK'
if [[ $mode == public ]]; then
 cat <<'END'
ZETACLOUD INSTALLATION COMPLETED
Website: https://zetacloud.zeetasi.cloud
Admin: https://admin.zeetasi.cloud
API: https://api-zetav1.zeetasi.cloud
Login: https://login.zeetasi.cloud
VNC: https://vnc.zeetasi.cloud
Console: https://console.zeetasi.cloud
Reverse Proxy: OK | HTTPS: OK | WebSocket: OK (handshake console)
END
else
 echo 'STAGING · Reverse Proxy, HTTPS dan WebSocket publik belum diuji.'
fi
