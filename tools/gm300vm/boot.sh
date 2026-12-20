#!/bin/bash
# Boot FreeDOS 1.3 (live, from the Lite USB image) with the GM300 RSS on
# drive D:, headless, driven over QMP (gm.py). Needs, in $GM300VM (default
# archives/gm300vm, not in git): FD13LITE.img from freedos.org's
# FD13-LiteUSB.zip, and rss/: a copy of the GM300 RSS folder. D: is QEMU's
# virtual FAT view of rss/, writable, so files RSS saves land in rss/ARCHIVE.
# QEMU is the one unpacked for the 1225 VM (archives/vm/qemu/root).
V=${GM300VM:-$(cd "$(dirname "$0")/../../archives/gm300vm" && pwd)}
Q=${RSSQEMU:-$(cd "$(dirname "$0")/../../archives/vm/qemu/root" && pwd)}
export LD_LIBRARY_PATH=$Q/usr/lib/x86_64-linux-gnu:$Q/lib/x86_64-linux-gnu
rm -f "$V/qmp.sock"
exec "$Q/usr/bin/qemu-system-i386" -L "$Q/usr/share/seabios" -L "$Q/usr/share/qemu" \
  -M pc -cpu 486 -m 16 \
  -drive file="$V/FD13LITE.img",format=raw,if=ide,index=0,snapshot=on \
  -drive file=fat:rw:"$V/rss",format=raw,if=ide,index=1 \
  -nic none -rtc base=localtime -display none \
  -qmp unix:"$V/qmp.sock",server,nowait "$@"
