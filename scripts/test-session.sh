#!/usr/bin/env bash
set -euo pipefail
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
tar -C emulator/fixture -cf - . | docker run -i --rm --network none --cap-drop ALL --security-opt no-new-privileges zetacloud-builder:1 sh -c 'mkdir /fixture && tar --no-same-owner -xf - -C /fixture && cd /tmp && javac --release 8 -cp /src/build/freej2me.jar -d . /fixture/Probe.java && jar cfm probe.jar /fixture/MANIFEST.MF *.class && cat probe.jar' > "$tmp/game.jar"
ZETA_EMULATOR_ENABLED=1 ZETA_PROBE="$tmp/game.jar" scripts/test-db.sh
