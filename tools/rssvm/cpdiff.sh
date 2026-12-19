#!/bin/bash
# cpdiff.sh A B: codeplug bytes that differ between two archives (the key
# at 0x10 and header sum at 0x12 change on every save, so they are left out).
d() { "$(dirname "$0")/../../mrss" dump "$1" | awk '{for(i=2;i<=17;i++) print $i}' | head -640; }
paste <(d "$1") <(d "$2") | awk '$1!=$2 && NR-1!=16 && NR-1!=18 {printf "%#04x:%s->%s ", NR-1, $1, $2} END {print ""}'
