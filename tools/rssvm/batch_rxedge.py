"""R1225 receive band select (codeplug mode byte 13): RSS saves of each
R1225 model with mode 1's RX frequency set either side of the edges mrss
guesses (thirds of the band), TX mid-band. Bases are on the floppy
(archives/vm/r1225.img); saves are copied to archives/rss-oracle-models.

    python3 -I tools/rssvm/batch_rxedge.py
"""
import os, subprocess, sys, time
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from vm import *
from batch_p1225 import room, check

R = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', '..')
IMG = os.path.join(R, 'archives', 'vm', 'r1225.img')
OUT = os.path.join(R, 'archives', 'rss-oracle-models')

# base, tag, TX, RX frequencies (MHz)
PLAN = [
    ('MR44', 'U', '460', ['453.5', '454', '454.5', '455', '463.5', '464', '464.5',
                               '453.75', '453.995', '464.005', '464.25']),
    ('MSR43', 'V', '160', ['154', '155', '155.5', '156', '160', '164', '164.5', '165', '170',
                                '152', '152.5', '153', '153.5', '153.995', '164.005', '164.25']),
    ('MSRC1', 'L', '148', ['138', '143.5', '144.5', '151.5', '152.5', '158']),
    ('MSRC4', 'H', '482', ['472', '477.5', '478.5', '485.5', '486.5', '492']),
    ('MSRC5', 'K', '502', ['492', '497.5', '498.5', '505.5', '506.5', '512']),
    ('MSR03', 'W', '160', ['150', '160', '170']),
    ('MSR04', 'X', '460', ['450', '460', '470']),
]


def saved(n):
    r = subprocess.run(['7z', 'e', '-y', '-o' + OUT, IMG, n], capture_output=True)
    return r.returncode == 0 and os.path.exists(os.path.join(OUT, n))


for base, tag, tx, rxs in PLAN:
    if not saved(base):
        print(base, 'not on the floppy'); continue
    for i, rx in enumerate(rxs):
        n = 'ME%s%02d' % (tag, i + 1)
        if os.path.exists(os.path.join(OUT, n)):
            continue
        room(b for b, _, _, _ in PLAN)
        try:
            fresh(base, 'f5')
            keys(*['tab'] * 3); typ(rx); keys('tab'); time.sleep(1)
            keys(*['tab'] * 3); typ(tx); keys('tab'); time.sleep(1)
            shot('e_' + n)
            save(n)
            time.sleep(2)
            check(n, '%s %s %s' % (base, rx, tx))
        except SystemExit as e:
            print(n, 'failed', e, flush=True); shot('fail_' + n)
            keys('esc'); time.sleep(1); keys('esc'); time.sleep(1)
