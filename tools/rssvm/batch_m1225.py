"""The M1225 (VHF) saves that TestRadioWideMatchesRSS and
TestModesMatchRSS replay (MRSS_RSS_ARCHIVES): one change per RSS save, as
batch_p1225.py. The bases are read off the floppy, archives/vm/m1225.img:
MREAD (the bench radio's read), MS1, MCUST and MM-RADIO. A save that is
already in archives/rss-oracle is left alone, so a stopped batch goes on
where it stopped.

    python3 -I tools/rssvm/batch_m1225.py [NAME ... | wide | modes | scan | acc]

It puts m1225.img in the drive over QMP. About 35 s a save; to halve that,
boot a second VM (RSSVM=another folder, with its own m1225.img and links to
win98.vhd and qemu) and give each its groups: wide with modes, scan with acc.

Enter in an open drop-down also moves the focus on, so only the first
drop-down of a sequence is sure: change one field per save.
"""
import os, sys, time
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import vm
from vm import keys, typ, shot, rgb, dialog, V
import qmp, floppy
import batch_p1225 as p

p.IMG = os.path.abspath(os.path.join(V, 'm1225.img'))
p.OUT = os.path.join(p.R, 'archives', 'rss-oracle')


def t(n):
    return ['tab'] * n


def pick(*k):
    """Choose from a drop-down: only the open list stores a value."""
    return ['alt-down'] + list(k) + ['ret', 'tab']


def nth(k):
    return pick('home', *['down'] * k)


def button(k):
    """Option button choice k of 8, without arrowing past Talkaround (2):
    RSS applies each choice as it is passed, and Talkaround leaves its VCO
    bits in the modes when it goes again (MA3, where it was only passed)."""
    return nth(k) if k <= 2 else pick('end', *['up'] * (7 - k))


def text(s):
    return [('t', s), 'tab']


# Mode (F5), Tab order: 0 mode list, 1 Display Type, 2 alias, 3 spacing, 4
# RX frequency, 5 RX squelch type (then its code, unless CSQ), 6 RX
# signalling, 7 Copy arrow, 8-10 the same for TX, 11 Phone Sys, 12 TX
# Inhibit on Busy, 13 X-Pand (with no button for them: 12 Local/Distance,
# 13, 14, 15 Power). Alt+A Add, Alt+D Delete, Alt+O Copy.
CSQ, TPL, DPL, INV = range(4)


def sq(tab, kind, code):
    return t(tab) + pick('home', *['down'] * kind) + text(code)


def copy(a, b):  # from the mode list: copy mode a over mode b
    return ['down'] * (a - 1) + ['alt-o', 'tab', 'alt-down', 'home'] + ['down'] * (b - 1) + ['ret', 'tab', 'ret']


MODES = [
    ('MADD', 'MREAD', 'f5', ['alt-a']),
    ('MADDC', 'MREAD', 'f5', copy(6, 1) + ['alt-a']),
    ('MDEL', 'MREAD', 'f5', ['down'] * 6 + ['alt-d', 'y']),
    ('MCPY', 'MREAD', 'f5', copy(6, 9)),
    ('MTADD', 'MA2', 'f5', ['alt-a']),
    ('MTDEL', 'MA2', 'f5', ['down'] * 6 + ['alt-d', 'y']),
    ('MALIAS', 'MADD', 'f5', ['down'] * 13 + ['tab', 'up', 'tab']),
    ('MALIAS2', 'MADD', 'f5', ['down'] * 12 + ['tab', 'down', 'tab']),
    ('MALIAS3', 'MADD', 'f5', ['down'] * 12 + t(2) + pick('up')),
    ('MQ1', 'MREAD', 'f5', sq(5, TPL, '67.0 XZ')),
    ('MQ2', 'MREAD', 'f5', sq(5, TPL, '69.3 WZ')),
    ('MQ3', 'MREAD', 'f5', sq(5, DPL, '023')),
    ('MQ4', 'MREAD', 'f5', sq(5, DPL, '043')),
    ('MQ5', 'MREAD', 'f5', sq(5, INV, '023')),
    ('MQ7', 'MREAD', 'f5', sq(5, DPL, '143')),
    ('MT1', 'MREAD', 'f5', sq(9, TPL, '67.0 XZ')),
    ('MT2', 'MREAD', 'f5', sq(9, DPL, '023')),
    ('MT3', 'MREAD', 'f5', sq(9, INV, '023')),
    ('MT4', 'MREAD', 'f5', sq(5, DPL, '754')),
    ('MT5', 'MREAD', 'f5', sq(9, DPL, '754')),
    ('MT6', 'MREAD', 'f5', sq(9, TPL, '107.2 1B')),
    ('MT7', 'MREAD', 'f5', sq(5, TPL, '107.2 1B')),
    ('MC4', 'MREAD', 'f5', t(12) + ['spc', 'tab']),
    ('MC5', 'MREAD', 'f5', t(13) + ['spc', 'tab']),
    ('MC6', 'MREAD', 'f5', sq(5, TPL, '67.0 XZ') + t(7) + ['spc', 'tab']),
    ('MC7', 'MNOBTN', 'f5', t(12) + ['up', 'tab']),  # Local/Distance and Power are stops there
    ('MC8', 'MNOBTN', 'f5', t(15) + ['down', 'tab']),
    ('MC9', 'MREAD', 'f5', sq(5, TPL, '67.0 XZ') + t(6) + ['spc', 'tab']),
    ('MCA', 'MREAD', 'f5', sq(9, DPL, '023') + t(2) + ['spc', 'tab']),
]

# Scan (F8), Tab order: 0 the tab strip (Right: the ScanList tab, one stop
# per mode, Alt+A Enable All), 1 talkback, 2 active tone, 3 priority type
# (Enter moves on to 4), 4 hang time, 5 sampling rate, 6 priority channel, 7
# priority tone.
PRIO = {'non': 0, 'single': 1, 'dual': 2}


def prio(k):
    return t(3) + ['alt-down', 'home'] + ['down'] * PRIO[k] + ['ret']


SCAN = [
    ('MS0', 'MS1', 'f8', []),
    ('MSA', 'MS1', 'f8', t(1) + ['spc', 'tab']),
    ('MSB', 'MS1', 'f8', t(2) + ['spc', 'tab']),
    ('MSC', 'MS1', 'f8', prio('single')),
    ('MSE', 'MS1', 'f8', t(4) + text('2')),
    ('MH1', 'MS1', 'f8', t(4) + text('0.1')),
    ('MH2', 'MS1', 'f8', t(4) + text('4')),
    ('MP3', 'MS1', 'f8', prio('single')),
    ('ML2', 'MS1', 'f8', ['right'] + t(2) + ['spc', 'tab']),
    ('ML9', 'MS1', 'f8', ['right'] + t(9) + ['spc', 'tab']),
    ('MLD', 'MS1', 'f8', ['right'] + t(13) + ['spc', 'tab']),
    ('MLA', 'MS1', 'f8', ['right', 'alt-a']),
    ('MP1', 'MSC', 'f8', t(6) + pick('down')),
    ('MDP', 'MLA', 'f8', prio('dual')),
    ('MDQ', 'ML2', 'f8', prio('dual')),
    ('MPT', 'MDP', 'f8', t(7) + ['spc', 'tab']),
    ('MPR', 'MDP', 'f8', t(5) + text('2')),
    ('MPC', 'MDP', 'f8', t(6) + pick('down', 'down')),
    ('MNP', 'MDP', 'f8', prio('non')),
]

# External Accessories (F4), Tab order: 0 type, 1 power-up delay, 2 RX
# audio, 3 external mic, 4 TX flat audio, then per pin its enabled boxes: pin 4 function 5, level 6;
# pin 6 function 7, debounce 8, level 9; pin 8 function 10, direction 11,
# level 12; pin 9 function 13, debounce 14, level 15; from 16 pins 12, 14.
ACC = [
    ('ME1', 'MREAD', 'f4', pick('down')),
    ('ME2', 'MREAD', 'f4', t(1) + text('3')),
    ('ME3', 'MREAD', 'f4', t(2) + pick('down')),
    ('ME4', 'MREAD', 'f4', t(3) + pick('up')),
    ('ME5', 'MREAD', 'f4', t(4) + pick('down')),
    ('ME6', 'MREAD', 'f4', t(5) + nth(1)),
    ('ME7', 'MREAD', 'f4', t(2)),
    ('MX01', 'MREAD', 'f4', t(5) + nth(2)),
    ('MX02', 'MREAD', 'f4', t(5) + nth(3)),
    ('MX03', 'MREAD', 'f4', t(6) + pick('up')),
    ('MX04', 'MREAD', 'f4', t(7) + nth(1)),
    ('MX05', 'MREAD', 'f4', t(7) + pick('end')),
    ('MX06', 'MREAD', 'f4', t(8) + pick('down')),
    ('MX07', 'MREAD', 'f4', t(9) + pick('down')),
    ('MX08', 'MREAD', 'f4', t(10) + nth(1)),
    ('MX09', 'MREAD', 'f4', t(11) + pick('up')),
    ('MX10', 'MREAD', 'f4', t(12) + pick('down')),
    ('MX11', 'MREAD', 'f4', t(13) + nth(1)),
    ('MX12', 'MREAD', 'f4', t(14) + pick('down')),
    ('MX13', 'MREAD', 'f4', t(15) + pick('down')),
]

# Radio Wide (F2), Tab order: 0 button A, 1 button B, 2 unmute/mute, 3
# start-up power (only with a Hi/Low Power button), 4 button C, 5 scan
# button, 6 time-out timer, 7 rekey, (Talkaround CSQ, only with a
# Talkaround button), 8 handset, 9 the tab strip, 10 colour, 11 channels.
# Alt+A: the Advanced tab; from there 1 power up, 2 protocol, 3 board type.
WIDE = [
    ('MCB0', 'MREAD', 'f2', t(4) + nth(0)),
    ('MNOBTN', 'MCB0', 'f2', nth(0)),  # A and C: Null, so Power and Local/Distance are per mode
    ('MA2', 'MREAD', 'f2', nth(2)),  # A: Talkaround
    ('MA2N', 'MA2', 'f2', button(5)),  # back to Hi/Low Power
    ('MA2X', 'MA2', 'f2', nth(5)),  # the same, passing Talkaround again
    ('MA2D', 'MA2', 'f2', pick('down', 'down', 'down')),  # the same, straight down the list
    ('MA2M', 'MA2', 'f2', button(5) + ['f5']),  # the same, then the Mode screen opened before saving
    ('MA2F', 'MA2N', 'f5', ['down'] * 5 + t(4) + text('151.94')),  # then a retune
    ('MA3', 'MREAD', 'f2', nth(3)),  # Volume Set, passing Talkaround
    ('MA2R', 'MA2', 'f5', ['down'] * 5 + t(4) + text('151.94')),
    ('MA2C', 'MA2', 'f2', t(7) + ['spc', 'tab']),  # Talkaround CSQ off
    ('MA0', 'MREAD', 'f2', nth(0)),
    ('MAV', 'MREAD', 'f2', button(3)),
    ('MAM', 'MREAD', 'f2', button(4)),
    ('MAP', 'MREAD', 'f2', button(6)),
    ('MB0', 'MREAD', 'f2', t(1) + nth(0)),
    ('MBV', 'MREAD', 'f2', t(1) + button(3)),
    ('MCM', 'MREAD', 'f2', t(4) + button(4)),
    ('MSCN', 'MREAD', 'f2', t(5) + nth(0)),  # Scan/NuisDel; MS1 is .../Prog
    ('MUM', 'MREAD', 'f2', t(2) + ['up', 'tab']),
    ('MSU', 'MREAD', 'f2', t(3) + ['down', 'tab']),
    ('MTO0', 'MREAD', 'f2', t(6) + text('0')),
    ('MTO255', 'MREAD', 'f2', t(6) + text('255')),
    ('MRK', 'MREAD', 'f2', t(7) + ['spc', 'tab']),
    ('MHS', 'MREAD', 'f2', t(8) + ['spc', 'tab']),
    ('MGRN', 'MREAD', 'f2', t(10) + ['up', 'tab']),
    ('MCH20', 'MREAD', 'f2', t(11) + ['up', 'tab']),
    ('MMON', 'MREAD', 'f2', ['alt-a'] + t(1) + ['up', 'tab']),
    ('MMO2', 'MREAD', 'f2', ['alt-a'] + t(2) + nth(1)),
    ('MBD1', 'MREAD', 'f2', ['alt-a'] + t(3) + nth(1)),
    ('MBD2', 'MREAD', 'f2', ['alt-a'] + t(3) + nth(2)),
    ('MBD3', 'MREAD', 'f2', ['alt-a'] + t(3) + nth(3)),
]

GROUPS = {'wide': WIDE, 'modes': MODES, 'scan': SCAN, 'acc': ACC}
PLAN = WIDE + MODES + SCAN + ACC


def insert():
    """m1225.img in drive A:, unless it is there."""
    f = vm.f()
    d = next(x for x in qmp.cmd(f, 'query-block')['return'] if 'floppy' in x['device'])
    if d.get('inserted', {}).get('file') != p.IMG:
        qmp.cmd(f, 'eject', device=d['device'])
        r = qmp.cmd(f, 'blockdev-change-medium', device=d['device'], filename=p.IMG, format='raw')
        if 'error' in r:
            raise RuntimeError(r['error'])
        time.sleep(2)


def fresh(name, screen):
    """vm.fresh with shorter waits: what they miss, check() catches."""
    keys('ctrl-a'); time.sleep(2)
    c = rgb(222, 233)
    if c[0] > 180 and c[1] < 60:  # "You have not saved..."
        keys('y'); time.sleep(2)
    dialog(name); time.sleep(4)
    keys(screen); time.sleep(3)


def run(plan):
    for n, base, screen, seq in plan:
        if os.path.exists(os.path.join(p.OUT, n)):
            continue
        p.room(b for _, b, _, _ in PLAN)
        t0 = time.time()
        fresh(base, screen)
        for k in seq:
            if isinstance(k, tuple):
                typ(k[1])
            else:
                keys(k, delay=0.35)
            time.sleep(0.15)
        time.sleep(0.5)
        shot('e_' + n)
        keys('ctrl-s'); time.sleep(2.5)
        dialog(n); time.sleep(4)
        p.check(n, base)
        print('  %.0f s' % (time.time() - t0), flush=True)


if __name__ == '__main__':
    insert()
    want = {e[0] for a in sys.argv[1:] for e in GROUPS.get(a, [(a,)])}
    run([e for e in PLAN if not want or e[0] in want])
