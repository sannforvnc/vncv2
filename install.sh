#!/usr/bin/env bash
# ZetaCloud terminal installer. This selects a tested candidate, not a production release.
set -Eeuo pipefail
umask 077
[[ $EUID == 0 ]] || { echo 'Jalankan sudo bash install.sh' >&2; exit 1; }
[[ $# == 0 || ( $# == 1 && $1 == --update ) ]] || { echo 'Gunakan install.sh [--update]' >&2; exit 1; }
echo 'ZetaCloud · kandidat pengujian · belum untuk transaksi produksi'
export ZETA_REVISION=8689edf189112d93426091a0e9554dc0cfc210f7
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 "https://raw.githubusercontent.com/sannforvnc/vncv2/$ZETA_REVISION/install.sh" -o "$tmp/install.sh"
printf '%s  %s\n' fbdbc530407eedb7d3537795a68c032503ffa698ed874cd95a0d45ad95a9d3dc "$tmp/install.sh" | sha256sum --check --status
bash "$tmp/install.sh" "$@"
