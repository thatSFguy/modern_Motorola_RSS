import os, sys; sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from gm import *
restart_rss()
for n, name, seq in [
    (41, 'rw_rekey_down', [('goto', 'TOT Rekey Time'), 'down', 'ret']),
    (42, 'rw_monitor_down', [('goto', 'Forced Monitor'), 'down', 'ret']),
    (43, 'rw_handset_down', [('goto', 'Handset'), 'down', 'ret']),
]:
    exp(n, name, radio_wide, seq)
