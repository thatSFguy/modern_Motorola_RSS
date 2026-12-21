"""Radio Wide, Scan, Call List and Accessory: one change per save (and a
few combinations), each value the screen offers that a pattern needs.
Skips saves already in archives/gm300-oracle. Each save takes an empty
folder of rss/E, made before the VM boots.

    python3 -I tools/gm300vm/batch_screens.py
"""
import os, sys; sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from gm import *


def pick(label, n):
    return [('goto', label)] + ['down'] * n + ['ret']


def cell(r, c, n):
    return [('at', r, c)] + ['down'] * n + ['ret']


RW, SC, CL, AC = radio_wide, scan_options, call_list, accessory
B = [
    ('rw_all', RW, pick('TOT Rekey Time', 1) + pick('Forced Monitor', 1) + pick('Handset', 1)),
    ('sc_rate08', SC, pick('Priority Sampling Rate', 1)),
    ('sc_rate05', SC, pick('Priority Sampling Rate', 4)),
    ('sc_rate42', SC, pick('Priority Sampling Rate', 5)),
    ('sc_method', SC, pick('Priority Sampling Method', 1)),
    ('sc_tone', SC, pick('Priority Channel Tone', 1)),
    ('sc_fast', SC, pick('Scan Speed', 2)),
    ('sc_hang24', SC, pick('Scan Hang Time', 1)),
    ('sc_hang00', SC, pick('Scan Hang Time', 25)),
    ('sc_hang41', SC, pick('Scan Hang Time', 26)),
    ('sc_talkback', SC, pick('Scan Talk Back', 1)),
    ('sc_prio2_user', SC, pick('Priority 2 Mode', 1) + pick('User PRI 2 Allowed', 1)),
    ('sc_combo', SC, pick('Priority Sampling Rate', 4) + pick('Priority Sampling Method', 1) +
     pick('Priority Channel Tone', 1) + pick('Scan Speed', 1) + pick('Scan Hang Time', 15) + pick('Scan Talk Back', 1)),
    ('cl_name200', CL, [('goto', 'DISPLAY NAME'), ('t', '200'), 'ret']),
    ('cl_revert', CL, pick('REVERT MODE', 1)),
    ('cl_id12ab', CL, [('goto', '  ID...'), ('t', '12AB'), 'ret']),
    ('cl_all', CL, pick('ID TYPE', 1)),
    ('cl_fleet', CL, pick('ID TYPE', 2)),
    ('cl_fleet5', CL, pick('ID TYPE', 2) + [('goto', 'FLEET ID'), ('t', '5'), 'ret']),
    ('cl_group', CL, pick('ID TYPE', 3)),
    ('cl_group23', CL, pick('ID TYPE', 3) + [('goto', 'GROUP ID'), ('t', '23'), 'ret']),
    ('cl_e2ack', CL, ['f4'] + pick('ACKNOWLEDGE EXPECTED', 1)),
    ('cl_add', CL, ['f8', 'ret']),
    ('cl_del1', CL, ['f7', 'ret']),
]
B += [('ac_ext%d' % n, AC, ['f4'] * n) for n in range(1, 10)]
B += [('ac_p8f%02d' % n, AC, cell(14, 18, n)) for n in range(1, 21)]
B += [('ac_p%df1' % p, AC, cell(r, 18, 1)) for p, r in ((4, 12), (6, 13), (9, 15), (12, 16))]
B += [('ac_p%d%s' % (p, k), AC, cell(r, c, 1)) for p, r in ((4, 12), (6, 13), (8, 14), (9, 15), (12, 16), (14, 17))
      for k, c in (('deb', 54), ('lvl', 67)) if (p, k) != (4, 'lvl')]  # acc_pin4_debounce was the level
B += [('ac_delay0', AC, cell(20, 25, 11)), ('ac_delaymax', AC, cell(20, 25, 12))]
B += [('ac_ext%d' % n, AC, ['f4'] * n) for n in range(10, 18)]  # 18 types in all
B += [
    ('ac_back', AC, [('at', 14, 18), 'down', 'ret', ('at', 14, 18), 'up', 'ret']),  # does Custom clear?
    ('ac_ext_custom', AC, cell(14, 18, 1) + cell(20, 25, 1) + ['f4']),  # does a type undo pins and delay?
    ('cl_name100', CL, [('goto', 'DISPLAY NAME'), ('t', '100'), 'ret']),
    ('cl_del2', CL, ['f7', 'f7', 'ret']),
    ('cl_del2add', CL, ['f7', 'f7', 'f8', 'ret']),
    ('cl_100', CL, ['f8'] * 98 + ['ret']),
]


if __name__ == '__main__':
    todo = [b for b in B if not os.path.exists(os.path.join(ORACLE, b[0] + '.bin'))]
    E = os.path.join(V, 'rss', 'E')
    free = [int(d) for d in sorted(os.listdir(E)) if not os.listdir(os.path.join(E, d))]
    if len(free) < len(todo):
        print('%d saves to do, %d empty folders in rss/E' % (len(todo), len(free)))
    for i, (b, n) in enumerate(zip(todo, free)):
        if i % 18 == 0:
            restart_rss()
        try:
            exp(n, b[0], b[1], b[2])
        except SystemExit as e:
            if os.listdir(os.path.join(E, '%03d' % n)):
                raise
            print(b[0], 'again:', str(e).split('\n')[0], flush=True)
            restart_rss()
            exp(n, b[0], b[1], b[2])  # a second failure stops the batch
