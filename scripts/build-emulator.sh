#!/usr/bin/env bash
set -euo pipefail
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
curl -fsSL https://codeload.github.com/hex007/freej2me/tar.gz/eb4ac87e9a0b212ba701691eb67ee4892b2b1173 -o "$tmp/source.tar.gz"
echo "a94aa6ea0cf86dc5165e54489e5c2406b5a4ee8d8defa41749c2d1b30842f06c  $tmp/source.tar.gz" | sha256sum -c -
mkdir "$tmp/source"
tar xzf "$tmp/source.tar.gz" --strip-components=1 -C "$tmp/source"
rm "$tmp/source.tar.gz"
io="$tmp/source/src/javax/microedition/io"
sed -i '/public static InputStream openInputStream/,$d' "$io/Connector.java"
cat emulator/net/methods >>"$io/Connector.java"
cp emulator/net/Online.java "$io/"
CGO_ENABLED=0 go build -trimpath -o "$tmp/jarcheck" ./cmd/jarcheck
chmod 755 "$tmp/jarcheck"
cp emulator/{Dockerfile,run.sh} "$tmp/"
chmod 644 "$tmp/run.sh"
docker build --network=host --target build -t zetacloud-builder:1 "$tmp"
docker build --network=host -t zetacloud-freej2me:1 "$tmp"
