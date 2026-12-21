#!/usr/bin/env bash
set -Eeuo pipefail
cd "$(dirname "$0")/.."
[[ $(uname -m) == x86_64 ]]
npm ci --ignore-scripts --no-audit --no-fund
npm run lint
npm run build
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o "$tmp/zetacloud" .
git rev-parse HEAD > "$tmp/REVISION"
cp -r -- dist deploy migrations scripts Caddyfile .env.example ./*.md ./*.sh docs "$tmp/"
mkdir -p release
tar -C "$tmp" -czf release/zetacloud-linux-amd64.tar.gz .
cd release
sha256sum zetacloud-linux-amd64.tar.gz > SHA256SUMS
