#!/usr/bin/env bash
set -euo pipefail
umask 077
aws-emulator -v | grep -Fx 'Version: 1.0.1348'
unset AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY AWS_SESSION_TOKEN AWS_PROFILE AWS_IGNORE_CONFIGURED_ENDPOINT_URLS
for var in ${!AWS_ENDPOINT_URL_@}; do unset "$var"; done
export AWS_ENDPOINT_URL=https://127.0.0.1:9297
folder="$HOME/.aws/emulator/9297"
export AWS_CONFIG_FILE="$folder/config" AWS_CA_BUNDLE="$folder/ca.pem" AWS_SHARED_CREDENTIALS_FILE="$folder/emulator_credentials"
export AWS_EC2_METADATA_DISABLED=true AWS_DISABLE_HOST_PREFIX_INJECTION=true AWS_REGION=us-east-1 AWS_DEFAULT_REGION=us-east-1
if curl -s --max-time 1 http://127.0.0.1:9297/ >/dev/null; then exit 1; fi
tmp=$(mktemp)
aws-emulator --telemetry off >"$tmp" 2>&1 &
pid=$!
trap 'kill "$pid" 2>/dev/null || true; wait "$pid" || true; rm -f "$tmp"' EXIT
for attempt in {1..30}; do
 kill -0 "$pid"
 if [[ -s "$AWS_CA_BUNDLE" ]] && curl --cacert "$AWS_CA_BUNDLE" -fs "$AWS_ENDPOINT_URL/__admin/health" >/dev/null;then break;fi
 sleep 1
done
curl --cacert "$AWS_CA_BUNDLE" -fsS "$AWS_ENDPOINT_URL/__admin/health" >/dev/null
[[ $(aws sts get-caller-identity --query Account --output text) == 000000000000 ]]
ZETA_EMULATOR=1 go test -run '^TestEC2Emulator$' -count=1 -v .
