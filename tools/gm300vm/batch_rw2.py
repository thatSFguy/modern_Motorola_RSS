import os, sys; sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from gm import *
# Run before goto() checked the cursor's column: scan_hang_down changed Scan
# Speed, scan_talkback_down User PRI 2, and acc_pin4_debounce pin 4's level.
restart_rss()
B = [
    (44, 'scan_hang_down', scan_options, [('goto', 'Scan Hang Time'), 'down', 'ret']),
    (45, 'scan_talkback_down', scan_options, [('goto', 'Scan Talk Back'), 'down', 'ret']),
    (46, 'scan_prio2_down', scan_options, [('goto', 'Priority 2 Mode'), 'down', 'ret']),
    (47, 'call_strippl_down', call_list, [('goto', 'STRIP PL'), 'down', 'ret']),
    (48, 'call_ack_down', call_list, [('goto', 'ACKNOWLEDGE EXPECTED'), 'down', 'ret']),
    (49, 'acc_pin4_debounce', accessory, [('goto', 'External Alarm'), 'ret', 'ret', 'down', 'ret']),
]
for i, (n, name, fn, seq) in enumerate(B):
    if i == 3:
        restart_rss()
    exp(n, name, fn, seq)
