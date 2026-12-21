"""One change per save on the SIGNAL SYSTEM screen (CHANGE/VIEW F7, F7),
except sg_combo. Saves go in rss/E/700 on; names already logged are
skipped, so an interrupted run can be started again."""
import os, sys; sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from gm import *

L, R = 23, 67  # the two columns


def signal_system():
    main_menu(); keys('f4'); wait('CHANGE/VIEW CODEPLUG MENU'); time.sleep(1)
    keys('f7'); wait('SIGNALLING CONFIGURATION MENU'); time.sleep(1)
    keys('f7'); wait('Signalling Squelch'); time.sleep(1)


def down(r, c, n=1, key='down'):
    return [('at', r, c)] + [key] * n + ['ret']


def put(r, c, s):
    return [('at', r, c), ('t', s), 'ret']


B = [
    ('sg_id', put(9, L, '2ABC')),
    ('sg_squelch', down(10, L)),
    ('sg_group', put(11, L, '123')),
    ('sg_call', down(12, L)),
    ('sg_alert', down(13, L)),
    ('sg_pl', down(15, L)),
    ('sg_horn1', down(18, L)), ('sg_horn2', down(18, L, 2)),
    ('sg_dosmax', down(20, L)), ('sg_dos1', down(20, L, 1, 'up')), ('sg_dos5', down(20, L, 5, 'up')),
    ('sg_ptt1', down(9, R)), ('sg_ptt2', down(9, R, 2)), ('sg_ptt3', down(9, R, 3)),
    ('sg_side', down(10, R)), ('sg_short', down(11, R)),
    ('sg_pre1', down(12, R)), ('sg_pre6', down(12, R, 6)), ('sg_preup', down(12, R, 1, 'up')), ('sg_preup4', down(12, R, 4, 'up')),
    ('sg_retmax', down(13, R)), ('sg_ret1', down(13, R, 1, 'up')), ('sg_ret7', down(13, R, 7, 'up')),
    ('sg_decode', down(16, R)), ('sg_console', down(17, R)),
    ('sg_ack1', down(20, R)), ('sg_ack3', down(20, R, 3)), ('sg_ackup', down(20, R, 1, 'up')),
]

if __name__ == '__main__':
    log = os.path.join(ORACLE, 'log.jsonl')
    done = open(log).read()
    loads = 0
    for i, (name, seq) in enumerate(B):
        if '"%s"' % name in done:
            continue
        if loads and loads % 15 == 0:
            restart_rss()
        loads += 1
        exp(700 + i, name, signal_system, seq)
