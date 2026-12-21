#!/usr/bin/env bash
set -Eeuo pipefail
cd "$(dirname "$0")"
source deploy/env.sh
load_config /etc/zetacloud/runtime.env
systemctl is-active --quiet zetacloud-api
systemctl is-active --quiet zetacloud-worker
curl -fsS --retry 8 --retry-connrefused --retry-delay 1 --max-time 5 http://127.0.0.1:8080/api/health | grep -F '"database":"ok"'
curl -fsS http://127.0.0.1:8080/ | grep -qi '<html'
for _ in {1..25}; do
 if [[ $(psql -XAtc "select count(*) from zeta.worker_health where worker in ('email','checkout','provider','renewal') and healthy and heartbeat>now()-interval '45 seconds'") == 4 ]]; then break; fi
 sleep 1
done
[[ $(psql -XAtc "select count(*) from zeta.worker_health where worker in ('email','checkout','provider','renewal') and healthy and heartbeat>now()-interval '45 seconds'") == 4 ]]
if [[ -f /etc/zetacloud/public ]]; then
 for domain in zetacloud admin login console vnc api-zetav1; do
  scripts/health-check.sh "https://$domain.zeetasi.cloud"
 done
fi
