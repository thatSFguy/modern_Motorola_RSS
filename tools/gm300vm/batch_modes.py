"""Many changes per save on the Mode screen and its Scan List and Utility
screens: the layout is known from GM300.EXE (docs/gm300/CODEPLUG.md), and
these saves prove it. The log keeps the screen of every mode, and the test
sets what the screens show. Names already logged are skipped.

    python3 -I batch_modes.py [NAME...]"""
import os, sys; sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from gm import *

SQ = ['TPL', 'CSQ', 'INV.DPL', 'DPL']  # RSS's order with the down arrow


def add(n):
    """On the Mode screen: add N modes at the end, copies of mode 1."""
    keys('f8'); wait('MODE UTILITY'); time.sleep(1)
    for i in range(n):
        keys('f8'); wait(r'Insert After Mode\.+%03d' % (i + 2)); time.sleep(0.7)
    keys('f10'); time.sleep(1); mode_screen()


def utility(choice, *fields):
    """COPY, MOVE or DELETE: the CHOICE-th utility, then its fields."""
    keys('f8'); wait('MODE UTILITY'); time.sleep(1)
    keys(*['down'] * choice); time.sleep(0.5); keys('ret'); time.sleep(0.5)
    for f in fields:
        typ(f); keys('ret'); time.sleep(0.5)
    snap = text()
    keys('f8'); time.sleep(2)
    if 'MODE UTILITY' not in text():
        raise SystemExit('utility: ' + text())
    main_menu(); mode_screen()
    return snap


def pick(label, want):
    goto(label)
    for _ in range(6):
        if value(label) == want:
            keys('ret'); time.sleep(0.4)
            return
        keys('down'); time.sleep(0.4)
    raise SystemExit('%s: no %s\n%s' % (label, want, text()))


def put(label, v):
    goto(label); typ(v); keys('ret'); time.sleep(0.4)


def edit(rx=None, tx=None, rxsq=None, rxcode=None, txsq=None, txcode=None, tot=None, bcl=None, local=None, name=None, rxsig=None, txsig=None):
    if name: put('Name', name)
    if rx: put('Rx Frequency', rx)
    if tx: put('Tx Frequency', tx)
    if rxsq: pick('Rx Squelch Type', rxsq)
    if rxcode: put('Rx Squelch Code', rxcode)
    if txsq: pick('Tx Squelch Type', txsq)
    if txcode: put('Tx Squelch Code', txcode)
    if tot: put('Time Out Timer', tot)
    if bcl: pick('Busy Channel Lockout', 'Y')
    if local: pick('Local/Distance', 'Local')
    if rxsig: put('Rx Signalling System', rxsig)
    if txsig: put('Tx Signalling System', txsig)


def modes(*edits):
    """Edit mode 1, 2, ... in turn."""
    for i, e in enumerate(edits):
        if i:
            keys('f4'); wait('Mode %03d' % (i + 1)); time.sleep(0.5)
        edit(**e)


def snaps(n):
    """The Mode screen of modes 1 to N."""
    main_menu(); mode_screen()
    out = []
    for i in range(n):
        wait('Mode %03d' % (i + 1)); time.sleep(0.4)
        out.append(text())
        if i < n - 1:
            keys('f4')
    return out


def scan(mode, *presses):
    """Mode MODE's scan list: PRESSES[i] downs on row i+1."""
    main_menu(); mode_screen()
    for _ in range(mode - 1):
        keys('f4'); time.sleep(0.6)
    keys('f6'); wait('MODE SLAVED SCAN LIST'); time.sleep(1)
    for p in presses:
        keys(*['down'] * p); time.sleep(0.3); keys('ret'); time.sleep(0.4)
    s = text()
    keys('f10'); time.sleep(1)
    return s


def dpl():
    modes(dict(rxsq='DPL', rxcode='023', txcode='754'))
    return 1, []


def many(*edits):
    def fn():
        add(len(edits) - 1)
        modes(*edits)
        return len(edits), []
    return fn


def scans():
    add(3); modes({}, dict(rx='455.00000'), dict(rx='456.00000'), dict(rx='457.00000'))
    return 4, [scan(1, 1, 1, 0, 1), scan(2, 1, 1, 2, 0), scan(3, 0, 0, 1, 3)]


def util(choice, *fields):
    def fn():
        add(3); modes(dict(rx='454.00000', tot='010'), dict(rx='455.00000', tot='020'), dict(rx='456.00000', tot='030'), dict(rx='457.00000', tot='040'))
        s = [scan(1, 1, 1, 0, 1), scan(4, 0, 1, 1, 1)]
        main_menu(); mode_screen()
        s.append(utility(choice, *fields))
        return (4 if choice < 3 else 3), s
    return fn


T = '067.0 077.0 097.4 107.2 114.8 118.8 151.4 179.9 186.2 203.5 206.5 218.1 225.7 229.1 250.3 254.1'.split()
F = ('438.000 439.285 439.290 441.340 441.345 447.060 447.065 449.120 449.125 456.780 456.785 456.895 '
     '456.900 468.440 468.445 468.565').split()
B = {
    'mm_dpl': dpl,
    'mm_sq': many(dict(rxsq='INV.DPL', rxcode='023', txcode='172'), dict(rxsq='DPL', rxcode='445', txsq='INV.DPL', txcode='032'),
                  dict(rxsq='INV.DPL', rxcode='612', txsq='DPL', txcode='131'), dict(rxsq='DPL', rxcode='023', txsq='TPL'),
                  dict(txsq='INV.DPL', txcode='047'), dict(rxsq='CSQ', txsq='DPL', txcode='703'), dict(rxsq='INV.DPL', rxcode='025', txsq='CSQ')),
    'mm_edges': many(*[dict(rx=f + '00') for f in F]),
    'mm_tones': many(*[dict(rxcode=t) for t in T]),
    # the 6.25 kHz step, with flagged receive frequencies by RSS's arithmetic
    'mm_625': many(dict(rx='465.26250', rxsq='DPL', rxcode='023'), dict(rx='465.28750', txsq='CSQ'), dict(rx='460.00625'),
                   dict(rx='444.45625'), dict(rx='463.31250'), dict(rx='448.76875', tx='448.76250'), dict(rx='463.35625'), dict(rx='463.36250')),
    'mm_misc': many(dict(bcl=1, tot='255'), dict(local=1, name='55', tot='015'), dict(rxsig='00', txsig='01'), dict(rxsig='01', txsig='00', bcl=1, local=1)),
    'mm_scan': scans,
    'mm_copy': util(1, '001', '003'),
    'mm_move': util(2, '001', '003'),
    'mm_move2': util(2, '004', '002'),
    'mm_delete': util(3, '002'),
}

if __name__ == '__main__':
    done = open(os.path.join(ORACLE, 'log.jsonl')).read()
    for i, name in enumerate(B):
        if (sys.argv[1:] and name not in sys.argv[1:]) or '"%s"' % name in done:
            continue
        restart_rss()
        load_base(); mode_screen()
        n, extra = B[name]()
        s = snaps(n)
        keep(467 + i, name, screens=s, extra=extra)
