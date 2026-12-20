"""R1225 fields, one change per RSS save: as
batch_p1225.py, from Motorola's R1225 training archive MR44 (M44GRC90C2AA).
An R1225 save asks no phone-list question.

    python3 -I tools/rssvm/batch_r1225.py
"""
import os, sys, time
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from vm import *
from batch_p1225 import OUT, saved

# Tab counts from the mode list on the R1225 Mode screen.
T = {'alias': 1, 'tot': 10, 'xpand': 11, 'power': 12}
PLAN = [
    ('RAL1', 'MR44', 'f5', ['tab'] * T['alias'] + [('t', 'AB'), 'tab']),
    ('RAL2', 'MR44', 'f5', ['tab'] * T['alias'] + [('t', 'Z9'), 'tab']),
    ('RAL3', 'MR44', 'f5', ['tab'] * T['alias'] + [('t', '7'), 'tab']),
    ('RTO1', 'MR44', 'f5', ['tab'] * T['tot'] + [('t', '30'), 'tab']),
    ('RTO2', 'MR44', 'f5', ['tab'] * T['tot'] + [('t', '255'), 'tab']),
    ('RTO3', 'MR44', 'f5', ['tab'] * T['tot'] + [('t', '1'), 'tab']),
    ('RXP1', 'MR44', 'f5', ['tab'] * T['xpand'] + ['spc', 'tab']),
    ('RPL1', 'MR44', 'f5', ['tab'] * T['power'] + ['down', 'tab']),
    ('RAL4', 'MR44', 'f5', ['tab'] * T['alias'] + [('t', '70'), 'tab']),
    ('RAL5', 'MR44', 'f5', ['tab'] * T['alias'] + [('t', '99'), 'tab']),
    ('RAL6', 'MR44', 'f5', ['tab'] * T['alias'] + [('t', '00'), 'tab']),
    ('RAL7', 'MR44', 'f5', ['tab'] * T['alias'] + ['delete', 'tab']),
    ('RAL8', 'MR44', 'f5', ['tab'] * T['alias'] + [('t', '45'), 'tab']),
    # Radio Wide (F2), Tab order: 1 power-up mode, 2 unmute/mute, 3
    # operation mode (base: Uni-Directional, the 2nd of 5), 4 repeater
    # audio mode, 5-10 Handset Enable, CWID Signalling, Courtesy Over Beep,
    # Permanent On-Hook, Internal Speaker Mute, Flat Tx DPL Polarity, 11
    # hang time, 12 RPT EN button, 13 option board type.
    ('RWPM', 'MR44', 'f2', ['tab', 'down', 'tab']),
    ('RWUM', 'MR44', 'f2', ['tab'] * 2 + ['down', 'tab']),
    ('RWOM0', 'MR44', 'f2', ['tab'] * 3 + ['up', 'tab']),
    ('RWOM2', 'MR44', 'f2', ['tab'] * 3 + ['down', 'tab']),
    ('RWOM3', 'MR44', 'f2', ['tab'] * 3 + ['down', 'down', 'tab']),
    ('RWOM4', 'MR44', 'f2', ['tab'] * 3 + ['down', 'down', 'down', 'tab']),
    ('RWAF', 'MR44', 'f2', ['tab'] * 4 + ['down', 'tab']),
] + [('RWE%d' % k, 'MR44', 'f2', ['tab'] * k + ['spc', 'tab']) for k in range(5, 11)] + [
    ('RWH1', 'MR44', 'f2', ['tab'] * 11 + ['alt-down', 'down', 'ret', 'tab']),
    ('RWH2', 'MR44', 'f2', ['tab'] * 11 + ['alt-down', 'down', 'down', 'ret', 'tab']),
    ('RWH4', 'MR44', 'f2', ['tab'] * 11 + ['alt-down'] + ['down'] * 4 + ['ret', 'tab']),
    ('RWHE', 'MR44', 'f2', ['tab'] * 11 + ['alt-down', 'end', 'ret', 'tab']),
    ('RWRN', 'MR44', 'f2', ['tab'] * 12 + ['alt-down', 'up', 'ret', 'tab']),
    ('RWB1', 'MR44', 'f2', ['tab'] * 13 + ['alt-down', 'down', 'ret', 'tab']),
    ('RWB2', 'MR44', 'f2', ['tab'] * 13 + ['alt-down', 'down', 'down', 'ret', 'tab']),
    ('RWB3', 'MR44', 'f2', ['tab'] * 13 + ['alt-down', 'down', 'down', 'down', 'ret', 'tab']),
    # Back from Base-Station (which zeroed 0x53) to Uni-Directional.
    ('RWOMU', 'RWOM0', 'f2', ['tab'] * 3 + ['down', 'tab']),
    # CWID off again, from RWE6 (CWID on): is its block dropped?
    ('RWE6X', 'RWE6', 'f2', ['tab'] * 6 + ['spc', 'tab']),
    # The CWID Signalling tab (Right from the tab strip), from RWE6. Tab
    # order: 1 frequency (750/1000/1250/1500 Hz; base 1500), 2 operation
    # (Always / Only w/Rep Activity; base the latter), 3 CWID text, 4
    # interval (15/10 min), 5 internal speaker (Muted/Unmuted), 6 PL Strip,
    # 7 Interruptible by PTT (base on).
    ('RCF0', 'RWE6', 'f2', ['right', 'tab', 'alt-down', 'home', 'ret', 'tab']),
    ('RCF1', 'RWE6', 'f2', ['right', 'tab', 'alt-down', 'up', 'up', 'ret', 'tab']),
    ('RCF2', 'RWE6', 'f2', ['right', 'tab', 'alt-down', 'up', 'ret', 'tab']),
    ('RCOA', 'RWE6', 'f2', ['right'] + ['tab'] * 2 + ['alt-down', 'up', 'ret', 'tab']),
    ('RCT1', 'RWE6', 'f2', ['right'] + ['tab'] * 3 + [('t', 'AB1CD'), 'tab']),
    ('RCT2', 'RWE6', 'f2', ['right'] + ['tab'] * 3 + [('t', 'W/1234567890XYZ'), 'tab']),
    ('RCI10', 'RWE6', 'f2', ['right'] + ['tab'] * 4 + ['down', 'tab']),
    ('RCSM', 'RWE6', 'f2', ['right'] + ['tab'] * 5 + ['up', 'tab']),
    ('RCPL', 'RWE6', 'f2', ['right'] + ['tab'] * 6 + ['spc', 'tab']),
    ('RCIP', 'RWE6', 'f2', ['right'] + ['tab'] * 7 + ['spc', 'tab']),
    # Squelch and spacing read as on the M1225? RX TPL and TX DPL at RSS's
    # first codes, and 12.5 kHz.
    ('RSQ1', 'MR44', 'f5', ['tab'] * 4 + ['alt-down', 'down', 'ret', 'tab']),
    ('RSQ2', 'MR44', 'f5', ['tab'] * 8 + ['alt-down', 'down', 'down', 'ret', 'tab']),
    ('RNAR', 'MR44', 'f5', ['tab'] * 2 + ['up', 'tab']),
    # Delete mode 1 of RADD (modes 01, 02): does RSS renumber the alias?
    ('RDEL', 'RADD', 'f5', ['alt-d', 'y']),
    # RDEL could not tell which mode went (they differ only in alias): mode
    # 2 of RADD gets alias 45 and timer 9, then mode 1 is deleted.
    ('RA45', 'RADD', 'f5', ['down', 'tab', ('t', '45')] + ['tab'] * 9 + [('t', '9'), 'tab']),
    ('RDL1', 'RA45', 'f5', ['alt-d', 'y']),
    # RX TPL is stored with another constant on the R1225 (67.0 Hz: 7836):
    # the last tone and the 11th, to pin it down.
    ('RSQ3', 'MR44', 'f5', ['tab'] * 4 + ['alt-down', 'down', 'ret', 'tab', 'alt-down', 'end', 'ret', 'tab']),
    ('RSQ4', 'MR44', 'f5', ['tab'] * 4 + ['alt-down', 'down', 'ret', 'tab', 'alt-down'] + ['down'] * 10 + ['ret', 'tab']),
    ('RSQ5', 'MR44', 'f5', ['tab'] * 4 + ['alt-down', 'down', 'ret', 'tab', 'alt-down'] + ['down'] * 25 + ['ret', 'tab']),
    ('RSQ6', 'MR44', 'f5', ['tab'] * 4 + ['alt-down', 'down', 'ret', 'tab', 'end', 'tab']),
    ('RSQ7', 'MR44', 'f5', ['tab'] * 4 + ['alt-down', 'down', 'ret', 'tab', 'end', 'up', 'up', 'up', 'tab']),
    # PgDn in the open code list moves 8 tones (End and Down did not).
    ('RSQ8', 'MR44', 'f5', ['tab'] * 4 + ['alt-down', 'down', 'ret', 'tab', 'alt-down'] + ['pgdn'] * 6 + ['ret', 'tab']),
    ('RSQ9', 'MR44', 'f5', ['tab'] * 4 + ['alt-down', 'down', 'ret', 'tab', 'alt-down'] + ['pgdn'] * 3 + ['ret', 'tab']),
    # Byte 11 bit 0x08 with an RX TPL: set for 67.0, 69.3 and 254.1 Hz but
    # not 136.5 on the R1225. Tones by list index (PgDn moves 7), on the
    # R1225 and on the M1225 (MM43: RX squelch type at 5 Tabs).
] + [('%s%02d' % (pre, k), base, 'f5', ['tab'] * tabs + ['alt-down', 'down', 'ret', 'tab', 'alt-down']
      + ['pgdn'] * (k // 7) + ['down'] * (k % 7) + ['ret', 'tab'])
     for pre, base, tabs in (('RT', 'MR44', 4), ('MT', 'MM43', 5))
     for k in (7, 12, 14, 18, 21, 28, 32, 35, 42)] + [
    # The code box takes typed text ("123.0 3Z"); arrows did not step it.
    # Bit 0x08 edges: between 107.2 and 136.5 Hz, and 218.1 and 254.1.
] + [('%s%d' % (pre, int(hz * 10)), base, 'f5', ['tab'] * tabs + ['alt-down', 'down', 'ret', 'tab', ('t', '%.1f %s' % (hz, code)), 'tab'])
     for pre, base, tabs in (('RY', 'MR44', 4), ('MY', 'MM43', 5))
     for hz, code in ((110.9, '2Z'), (114.8, '2A'), (118.8, '2B'), (123.0, '3Z'), (127.3, '3A'), (131.8, '3B'),
                      (225.7, 'M4'), (229.1, '9Z'), (233.6, 'M5'), (241.8, 'M6'), (250.3, 'M7'))] + [
    # Every other tone, for the whole bit 0x08 table (R1225 only: MT and RT agree).
] + [('RZ%d' % int(hz * 10), 'MR44', 'f5', ['tab'] * 4 + ['alt-down', 'down', 'ret', 'tab', ('t', '%.1f %s' % (hz, code)), 'tab'])
     for hz, code in ((71.9, 'XA'), (74.4, 'WA'), (77.0, 'XB'), (79.7, 'WB'), (82.5, 'YZ'), (88.5, 'YB'), (91.5, 'ZZ'),
                      (94.8, 'ZA'), (97.4, 'ZB'), (100.0, '1Z'), (103.5, '1A'), (141.3, '4A'), (146.2, '4B'), (151.4, '5Z'),
                      (156.7, '5A'), (162.2, '5B'), (167.9, '6Z'), (179.9, '6B'), (186.2, '7Z'), (192.8, '7A'), (203.5, 'M1'),
                      (206.5, '8Z'), (210.7, 'M2'))] + [
    # TX TPL on the R1225 (TX squelch type at 8 Tabs).
] + [('RX%d' % int(hz * 10), 'MR44', 'f5', ['tab'] * 8 + ['alt-down', 'down', 'ret', 'tab', ('t', '%.1f %s' % (hz, code)), 'tab'])
     for hz, code in ((67.0, 'XZ'), (136.5, '4Z'), (254.1, '0Z'))] + [
    # Add: what a new R1225 mode gets (alias, timer).
    ('RADD', 'MR44', 'f5', ['alt-a']),
]


def run(plan):
    for n, base, screen, seq in plan:
        if os.path.exists(os.path.join(OUT, n)):
            continue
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
            dialog(n); time.sleep(6)
            print(n, base, 'saved' if saved(n) else 'NOT saved', flush=True)
        except SystemExit as e:
            print(n, 'failed', e, flush=True); shot('fail_' + n)
            keys('esc'); time.sleep(1); keys('esc'); time.sleep(1)


if __name__ == '__main__':
    run(PLAN)
