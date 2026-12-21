#!/usr/bin/env bash
set -euo pipefail
curl --fail --silent --show-error --max-time 10 "${1:-http://localhost:8080}/api/health" | grep -F '"database":"ok"'
