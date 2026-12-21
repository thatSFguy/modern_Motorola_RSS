"""P1225 Mode screen fields, one change per RSS save:
open a base from the floppy (archives/vm/r1225.img), go to the field by
its Tab count, change it, save under a new name; saves are copied to
archives/rss-oracle-models. A P1225 save first warns about the phone
repertoire: answered No, which saves the codeplug as it is.

    python3 -I tools/rssvm/batch_p1225.py
"""
import os, subprocess, sys, time
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from vm import *
import floppy

R = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', '..')
IMG = os.path.join(R, 'archives', 'vm', 'r1225.img')
OUT = os.path.join(R, 'archives', 'rss-oracle-models')


def room(bases):
    """Before a save: keep the floppy's root folder from filling (floppy.py)."""
    floppy.make_room(IMG, OUT, set(bases), os.path.join(V, 'qmp.sock'))


def check(n, base):
    """After a save: stop the batch if RSS did not write it."""
    ok = saved(n)
    print(n, base, 'saved' if ok else 'NOT saved', flush=True)
    if not ok:
        shot('notsaved_' + n)
        # not SystemExit: the loops catch that to recover a stuck screen
        raise RuntimeError('%s not saved: see shots/notsaved_%s.png' % (n, n))

# Tab counts from the mode list on the P1225 LCD Mode screen (MPD).
T = {'chtype': 3, 'power': 15, 'vox': 16, 'bsave': 17}
PLAN = [
    # Channel Type needs a second mode (RSS wants one Conventional mode):
    # MPAD adds one, MPCT1 adds one and makes it Scan.
    ('MPAD', 'MPD', 'f5', ['alt-a']),
    ('MPCT1', 'MPD', 'f5', ['alt-a'] + ['tab'] * T['chtype'] + ['up', 'tab']),
    ('MPVX1', 'MPD', 'f5', ['tab'] * T['vox'] + ['spc', 'tab']),
    ('MPBS1', 'MPD', 'f5', ['tab'] * T['bsave'] + ['alt-down', 'down', 'ret', 'tab']),
    ('MPBS2', 'MPD', 'f5', ['tab'] * T['bsave'] + ['alt-down', 'down', 'down', 'ret', 'tab']),
    ('MPBS3', 'MPD', 'f5', ['tab'] * T['bsave'] + ['alt-down', 'down', 'down', 'down', 'ret', 'tab']),
    ('MPPL1', 'MPD', 'f5', ['tab'] * T['power'] + ['down', 'tab']),
    # Battery Options (F3): Status Indicator, Type, Offset, Low Battery, in
    # Tab order. Base: off, NiCad, 0.10, Lght/Tone.
    ('MBSI', 'MPD', 'f3', ['spc', 'tab']),
    ('MBT1', 'MPD', 'f3', ['tab', 'alt-down', 'down', 'ret', 'tab']),
    ('MBT2', 'MPD', 'f3', ['tab', 'alt-down', 'down', 'down', 'ret', 'tab']),
    ('MBT3', 'MPD', 'f3', ['tab', 'alt-down', 'down', 'down', 'down', 'ret', 'tab']),
    ('MBO0', 'MPD', 'f3', ['tab'] * 2 + ['alt-down', 'up', 'up', 'ret', 'tab']),
    ('MBO1', 'MPD', 'f3', ['tab'] * 2 + ['alt-down', 'up', 'ret', 'tab']),
    ('MBO3', 'MPD', 'f3', ['tab'] * 2 + ['alt-down', 'down', 'ret', 'tab']),
    ('MBL0', 'MPD', 'f3', ['tab'] * 3 + ['alt-down', 'up', 'up', 'up', 'ret', 'tab']),
    ('MBL1', 'MPD', 'f3', ['tab'] * 3 + ['alt-down', 'up', 'up', 'ret', 'tab']),
    ('MBL2', 'MPD', 'f3', ['tab'] * 3 + ['alt-down', 'up', 'ret', 'tab']),
    # The 2-channel LED portable (MP93: no Display or Channel Type; VOX at
    # 15 Tabs, Battery Saver at 16), and its battery type thresholds.
    ('MQVX1', 'MP93', 'f5', ['tab'] * 15 + ['spc', 'tab']),
    ('MQBS2', 'MP93', 'f5', ['tab'] * 16 + ['alt-down', 'down', 'down', 'ret', 'tab']),
    ('MQBT1', 'MP93', 'f3', ['tab', 'alt-down', 'down', 'ret', 'tab']),
    ('MQBT2', 'MP93', 'f3', ['tab', 'alt-down', 'down', 'down', 'ret', 'tab']),
    ('MQBT3', 'MP93', 'f3', ['tab', 'alt-down', 'down', 'down', 'down', 'ret', 'tab']),
    # Back to NiCad from FM NiCad: the thresholds RSS writes for NiCad.
    ('MQBT0', 'MQBT1', 'f3', ['tab', 'alt-down', 'up', 'ret', 'tab']),
    ('MBT0', 'MBT1', 'f3', ['tab', 'alt-down', 'up', 'ret', 'tab']),
    # Radio Wide (F2) on a portable: Option Button A set to each item of the
    # portable's list (Null/Opt Board Button, Talkaround, Opt Board Disable,
    # Volume Set, Mon/VolSet (the base), Hi/Low Power, Tight/Loose Squelch,
    # Nuisance Delete, Scan/NuisDel, Mem (on button C)), VOX SideVoice (8
    # Tabs) and Accessories (7 Tabs).
] + [('MWA%d' % k, 'MPD', 'f2', ['alt-down', 'home'] + ['down'] * k + ['ret', 'tab'])
     for k in (0, 1, 2, 3, 4, 5, 6, 7)] + [
    # Scan/NuisDel needs two modes (RSS: "To activate Scan..."): from MPAD.
    ('MWA8', 'MPAD', 'f2', ['alt-down', 'home'] + ['down'] * 8 + ['ret', 'tab']),
    ('MWVS', 'MPD', 'f2', ['tab'] * 8 + ['up', 'tab']),
    ('MWAC1', 'MPD', 'f2', ['tab'] * 7 + ['alt-down', 'down', 'ret', 'tab']),
    ('MWAC2', 'MPD', 'f2', ['tab'] * 7 + ['alt-down', 'down', 'down', 'ret', 'tab']),
]


def saved(n):
    r = subprocess.run(['7z', 'e', '-y', '-o' + OUT, IMG, n], capture_output=True)
    return r.returncode == 0 and os.path.exists(os.path.join(OUT, n))


def run(plan):
    for n, base, screen, seq in plan:
        if os.path.exists(os.path.join(OUT, n)):
            continue
        room(b for _, b, _, _ in plan)
        try:
            fresh(base, screen)
            for k in seq:
                if isinstance(k, tuple):
                    typ(k[1])
                else:
                    keys(k)
                time.sleep(0.6)
            shot('e_' + n)
            keys('ctrl-s'); time.sleep(4)
            keys('n'); time.sleep(3)  # the phone repertoire warning
            dialog(n); time.sleep(6)
            check(n, base)
        except SystemExit as e:
            print(n, 'failed', e, flush=True); shot('fail_' + n)
            keys('esc'); time.sleep(1); keys('esc'); time.sleep(1)


if __name__ == '__main__':
    run(PLAN)
