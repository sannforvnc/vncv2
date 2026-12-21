#!/bin/sh
set -eu
Xvfb :1 -screen 0 240x320x24 -nolisten tcp &
for i in $(seq 1 100); do
 if xdpyinfo >/dev/null 2>&1; then break; fi
 sleep .1
done
for i in $(seq 1 300); do
 if test -s /tmp/game.jar; then break; fi
 sleep .1
done
test -s /tmp/game.jar
x11vnc -display :1 -localhost -forever -nopw -rfbport 5900 -noshm -nolookup -quiet &
exec java -Xmx128m -Duser.home=/tmp -jar /opt/freej2me.jar file:///tmp/game.jar 240 320 1
