#!/usr/bin/env bash
set -Eeuo pipefail
[[ $EUID == 0 ]]
read -r -p 'Type DETACH to stop and disable ZetaCloud; retain data, config and releases: ' answer
[[ $answer == DETACH ]]
for unit in zetacloud-activate.path zetacloud-setup.service; do
 if [[ -f /etc/systemd/system/$unit ]]; then systemctl disable --now "$unit"; fi
done
if [[ -f /etc/systemd/system/zetacloud-api.service ]]; then
systemctl disable --now zetacloud-backup.timer zetacloud-worker zetacloud-api
fi
echo 'Services disabled. Retained backups, releases and configuration. Review Caddy and firewall separately.'
