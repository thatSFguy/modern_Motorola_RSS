"""What the mode utilities do to the settings that name a mode: Priority 2,
a call's revert mode, the emergency revert mode, and scan lists in a copy.
Takes the last empty folders of rss/E (made before the VM boots). Names logged are skipped.

    python3 -I batch_refs.py [NAME...]"""
import os, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from batch_modes import *
from batch_signal import signal_wide


def pick_n(label, n):
    """Step LABEL down to mode N (0: Off), reading the screen after each key."""
    goto(label)
    for _ in range(12):
        v = value(label)
        if re.match(r'0*%d\b' % n if n else 'Off', v):
            keys('ret'); time.sleep(0.4)
            return
        keys('down'); time.sleep(0.8)
    raise SystemExit('%s: %s, not mode %d' % (label, v, n))


def refs(choice, *fields, scanlist=False):
    """Four modes; Priority 2, the emergency and call 2 name mode 3, call 1
    mode 2. Then a utility. Returns the screens after it."""
    def fn():
        add(3); modes(dict(rx='454.00000', tot='010'), dict(rx='455.00000', tot='020'), dict(rx='456.00000', tot='030'), dict(rx='457.00000', tot='040'))
        x = [scan(1, 1, 1, 0, 1), scan(4, 0, 1, 1, 1)]
        scan_options(); pick_n('Priority 2 Mode', 3)
        call_list(); pick_n('REVERT MODE', 2); keys('f4'); wait(r'ENTRY NUMBER\.+002'); pick_n('REVERT MODE', 3)
        signal_wide(); pick_n('Revert Mode', 3)
        main_menu(); mode_screen()
        keys('f8'); wait('MODE UTILITY'); time.sleep(1)
        keys(*['down'] * choice); time.sleep(0.5); keys('ret'); time.sleep(0.5)
        for f in fields:
            typ(f); keys('ret'); time.sleep(0.5)
        if scanlist:
            goto('Copy Scan List'); keys('down'); time.sleep(0.4)
        x.append(text())
        keys('f8'); time.sleep(2); x.append(text())
        scan_options(); x.append(text())
        call_list(); x.append(text()); keys('f4'); time.sleep(1); x.append(text())
        signal_wide(); x.append(text())
        return (4 if choice < 3 else 3), x
    return fn


def pri2(*steps):
    """Four modes, then in turn: a number sets Priority 2 (0 Off), a list is
    the scan list of its first mode, downs on each row after it. The scan
    lists of modes 1 and 4 are read after every step."""
    def fn():
        add(3); modes(dict(rx='454.00000', tot='010'), dict(rx='455.00000', tot='020'), dict(rx='456.00000', tot='030'), dict(rx='457.00000', tot='040'))
        x = []
        for s in steps:
            if isinstance(s, int):
                scan_options(); pick_n('Priority 2 Mode', s); x.append(text())
            else:
                scan(*s)
            x += [scan(1), scan(4)]
        return 4, x
    return fn


R = {
    'mp_off': pri2([1, 1, 1, 0, 1], [4, 0, 1, 1, 1], 3, 0),
    'mp_change': pri2([1, 1, 1, 0, 1], [4, 0, 1, 1, 1], 3, 2),
    'mp_after': pri2(3, [1, 1, 1, 0, 1]),
    'mr_move': refs(2, '001', '003'),
    'mr_delete2': refs(3, '002'),
    'mr_delete3': refs(3, '003'),
    'mr_copylist': refs(1, '001', '003', scanlist=True),
    'mr_copyover': refs(1, '002', '004'),
}

if __name__ == '__main__':
    done = open(os.path.join(ORACLE, 'log.jsonl')).read()
    E = os.path.join(V, 'rss', 'E')
    free = [int(d) for d in sorted(os.listdir(E)) if not os.listdir(os.path.join(E, d))]
    for name in R:
        if (sys.argv[1:] and name not in sys.argv[1:]) or '"%s"' % name in done:
            continue
        try:
            restart_rss()
            load_base(); mode_screen()
            n, extra = R[name]()
            s = snaps(n)
            keep(free.pop(), name, screens=s, extra=extra)
        except SystemExit as e:
            print('FAILED', name, re.sub(r'\s+', ' ', str(e))[:700], flush=True)
