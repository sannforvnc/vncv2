#!/usr/bin/env bash
set -Eeuo pipefail
[[ $EUID == 0 ]]
read -r -p 'Type DETACH to stop and disable ZetaCloud; retain data, config and releases: ' answer
[[ $answer == DETACH ]]
systemctl disable --now zetacloud-backup.timer zetacloud-worker zetacloud-api
echo 'Services disabled. Retained backups, releases and configuration. Review Caddy and firewall separately.'
