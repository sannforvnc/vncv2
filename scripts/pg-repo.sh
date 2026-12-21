#!/usr/bin/env bash
# Add the official PostgreSQL repository only when the distro lacks the client.
set -Eeuo pipefail
source /etc/os-release
[[ $EUID == 0 && $ID == ubuntu && ( $VERSION_CODENAME == jammy || $VERSION_CODENAME == noble ) ]]
key=$(mktemp)
trap 'rm -f "$key"' EXIT
curl -fsSL https://www.postgresql.org/media/keys/ACCC4CF8.asc -o "$key"
[[ $(gpg --batch --show-keys --with-colons "$key" | awk -F: '$1=="fpr"{print $10}') == B97B0AFCAA1A47F044F244A07FCC7D46ACCC4CF8 ]]
install -m644 "$key" /usr/share/keyrings/zetacloud-pgdg.asc
echo "deb [signed-by=/usr/share/keyrings/zetacloud-pgdg.asc] https://apt.postgresql.org/pub/repos/apt $VERSION_CODENAME-pgdg main" >/etc/apt/sources.list.d/zetacloud-pgdg.list
chmod 644 /etc/apt/sources.list.d/zetacloud-pgdg.list
apt-get update -q
