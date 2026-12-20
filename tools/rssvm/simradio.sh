#!/bin/bash
# Load the simulated radio on the VM's COM2 with ARCHIVE, logging RSS's
# commands to archives/simcap/NAME.log (see README.md: RSS against a
# simulated radio). Replaces a bridge already running.
#   tools/rssvm/simradio.sh NAME ARCHIVE
set -e
R=$(cd "$(dirname "$0")/../.." && pwd)
V=${RSSVM:-$R/archives/vm}
mkdir -p "$R/archives/simcap"
pkill -f "simbridge -sock $V/com2.sock" || true
go build -o "$R/archives/simcap/simbridge" "$R/tools/simbridge"
nohup "$R/archives/simcap/simbridge" -sock "$V/com2.sock" -log "$R/archives/simcap/$1.log" "$2" \
  >"$R/archives/simcap/$1.err" 2>&1 &
sleep 2
cat "$R/archives/simcap/$1.err"
