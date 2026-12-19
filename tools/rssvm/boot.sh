#!/bin/bash
# Boot Win98 with RSS in QEMU, headless, driven over QMP (vm.py).
# Needs (not in git): $RSSVM/win98.vhd from the RSS download, QEMU unpacked
# into $RSSVM/qemu/root (see README.md), and $RSSVM/floppy.img as drive A:.
# The disk is a snapshot: Windows' own changes are thrown away.
V=${RSSVM:-$(cd "$(dirname "$0")/../../archives/vm" && pwd)}
Q=$V/qemu/root
export LD_LIBRARY_PATH=$Q/usr/lib/x86_64-linux-gnu:$Q/lib/x86_64-linux-gnu
rm -f "$V/qmp.sock"
exec "$Q/usr/bin/qemu-system-i386" -L "$Q/usr/share/seabios" -L "$Q/usr/share/qemu" \
  -M pc -cpu pentium2 -m 64 -vga cirrus \
  -drive file="$V/win98.vhd",format=vpc,if=ide,index=0,snapshot=on \
  -drive file="$V/floppy.img",format=raw,if=floppy,index=0 \
  -nic none -rtc base=localtime -display none \
  -qmp unix:"$V/qmp.sock",server,nowait "$@"
