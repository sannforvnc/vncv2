#!/usr/bin/env bash
# ZetaCloud terminal installer. This selects a tested candidate, not a production release.
set -Eeuo pipefail
umask 077
[[ $EUID == 0 ]] || { echo 'Jalankan sudo bash install.sh' >&2; exit 1; }
[[ $# == 0 || ( $# == 1 && $1 == --update ) ]] || { echo 'Gunakan install.sh [--update]' >&2; exit 1; }
echo 'ZetaCloud · kandidat pengujian · belum untuk transaksi produksi'
export ZETA_REVISION=ba53e5ff809ec6e1c4fe775045bff4f1b81dc624
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
curl -fsSL --proto '=https' --proto-redir '=https' --retry 3 "https://raw.githubusercontent.com/sannforvnc/vncv2/$ZETA_REVISION/install.sh" -o "$tmp/install.sh"
printf '%s  %s\n' 75a5dd5652983224131f4b2e19cf3cf559fed4bccb7dfdb7e7a9d471d89fc08a "$tmp/install.sh" | sha256sum --check --status
bash "$tmp/install.sh" "$@"
