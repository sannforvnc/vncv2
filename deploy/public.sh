#!/usr/bin/env bash
check_routes(){
 local domain host records bad=0
 for domain in zetacloud admin login console vnc api-zetav1; do
  host=$domain.zeetasi.cloud
  if ! records=$(dig +time=4 +tries=2 +short "$host" A) || [[ $records != 49.128.188.216 ]]; then
   echo "Cloudflare DNS: $host harus A 49.128.188.216 (DNS only)." >&2
   bad=1
  fi
  if ! records=$(dig +time=4 +tries=2 +short "$host" AAAA) || [[ -n $records ]]; then
   echo "Periksa AAAA $host: target VPS hanya IPv4." >&2
   bad=1
  fi
 done
 [[ $bad == 0 ]] || return 1
 if [[ -e /etc/caddy/Caddyfile ]]; then
  cmp -s Caddyfile /etc/caddy/Caddyfile || { echo 'Caddyfile lain terdeteksi. Konfigurasi dipertahankan.' >&2; return 1; }
 elif [[ -n $(ss -Hlt '( sport = :80 or sport = :443 )') ]]; then
  echo 'Port 80/443 dipakai layanan lain. Tidak dihentikan.' >&2
  return 1
 fi
}

prepare_proxy(){
 local key
 if ! command -v caddy >/dev/null; then
  if ! apt-cache show caddy >/dev/null 2>&1; then
   key=$(mktemp)
   curl -fsSL https://dl.cloudsmith.io/public/caddy/stable/gpg.key -o "$key"
   [[ $(gpg --batch --show-keys --with-colons "$key" | awk -F: '$1=="fpr"{print $10;exit}') == 65760C51EDEA2017CEA2CA15155B6D79CA56EA34 ]]
   install -m644 "$key" /usr/share/keyrings/zetacloud-caddy.asc
   rm "$key"
   echo 'deb [signed-by=/usr/share/keyrings/zetacloud-caddy.asc] https://dl.cloudsmith.io/public/caddy/stable/deb/debian any-version main' >/etc/apt/sources.list.d/zetacloud-caddy.list
   chmod 644 /etc/apt/sources.list.d/zetacloud-caddy.list
   apt-get update -q
  fi
  apt-get install -qy caddy
 fi
 caddy validate --config Caddyfile --adapter caddyfile
 if ! cmp -s Caddyfile /etc/caddy/Caddyfile; then install -m644 Caddyfile /etc/caddy/Caddyfile; fi
 apt-get install -qy ufw
 ufw status verbose
 echo "Port SSH yang sedang mendengarkan (aturan lama dipertahankan):"
 ss -Hltnp | awk '/sshd/ {print $4}'
 echo 'Periksa firewall Civo: masuk TCP 80/443, SSH hanya admin; keluar TCP 443/5432 dan DNS. SMTP2GO memakai HTTPS.'
 ufw allow 80/tcp
 ufw allow 443/tcp
 if ! ufw status | grep -q '^Status: active'; then
  echo 'UFW tidak aktif. Tidak mengaktifkan secara paksa agar layanan dan akses SSH lama tetap tersedia.'
 fi
 ufw status verbose
}
