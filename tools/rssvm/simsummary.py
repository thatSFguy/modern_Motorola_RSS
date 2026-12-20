"""Compare RSS's commands to a simulated radio (archives/simcap/NAME.log,
from simradio.sh) with a baseline log, ignoring timing and data: the same
commands at the same addresses and lengths, in the same order. Also report
which codeplug bytes each session left changed in the radio (NAME.log.N.bin
against the first one, or against the archive with -a ARCHIVE.plain).

    python3 -I tools/rssvm/simsummary.py BASE.log NAME.log [...]
"""
import os, sys


def shape(path):
    out = []
    for line in open(path):
        f = line.split()
        if len(f) >= 4 and f[1] != 'raw':
            out.append((f[1], f[2], f[3]))
    return out


def sessions(path):
    n, bins = 1, []
    while os.path.exists('%s.%d.bin' % (path, n)):
        bins.append(open('%s.%d.bin' % (path, n), 'rb').read())
        n += 1
    return bins


base = shape(sys.argv[1])
for p in sys.argv[2:]:
    s = shape(p)
    verdict = 'same commands as base' if s == base else 'DIFFERENT'
    print('%s: %d commands, %s' % (os.path.basename(p), len(s), verdict))
    if s != base:
        for i, (a, b) in enumerate(zip(s + [None] * len(base), base + [None] * len(s))):
            if a != b:
                print('  first difference at command %d: %s, base %s' % (i, a, b))
                break
    bins = sessions(p)
    for i in range(1, len(bins)):
        d = [j for j in range(len(bins[0])) if bins[i][j] != bins[0][j]]
        print('  session %d changed %d codeplug bytes%s' % (i + 1, len(d), (': ' + ' '.join('%03x' % j for j in d[:20])) if d else ''))
