#!/usr/bin/env bash
# Exercise all routes locally without changing DNS or the host trust store.
set -euo pipefail
umask 077
tmp=$(mktemp -d)
cleanup(){
 if [[ -n ${pid:-} ]]; then kill "$pid" 2>/dev/null || true; wait "$pid" || true; fi
 rm -rf "$tmp"
}
trap cleanup EXIT
export XDG_DATA_HOME="$tmp/data" XDG_CONFIG_HOME="$tmp/config"
caddy validate --config Caddyfile
openssl req -x509 -newkey rsa:2048 -nodes -days 1 -keyout "$tmp/key" -out "$tmp/cert" -subj '/CN=*.zeetasi.cloud' -addext 'subjectAltName=DNS:*.zeetasi.cloud' 2>"$tmp/ssl.log"
cat > "$tmp/Caddyfile" <<CFG
{
 admin off
 auto_https off
 https_port 18443
}
CFG
sed -e "1a\\ bind 127.0.0.1\\n tls $tmp/cert $tmp/key" -e '1s/\.cloud/.cloud:18443/g' Caddyfile >>"$tmp/Caddyfile"
caddy run --config "$tmp/Caddyfile" >"$tmp/server.log" 2>&1 &
pid=$!
for site in zetacloud login console admin vnc api-zetav1; do
 host=$site.zeetasi.cloud
 curl --noproxy '*' --retry 3 --retry-connrefused --max-time 5 -fsS --resolve "$host:18443:127.0.0.1" --cacert "$tmp/cert" -D "$tmp/headers" "https://$host:18443/api/health" | grep -F '"database":"ok"'
 grep -qi '^X-Frame-Options: DENY' "$tmp/headers"
done
