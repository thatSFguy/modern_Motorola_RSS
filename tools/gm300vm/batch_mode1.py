import os, sys; sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from gm import *
B = [
 (3, 'tot000', [('goto','Time Out Timer'), ('t','000'), 'ret']),
 (4, 'bcl_y', [('goto','Busy Channel Lockout'), 'down', 'ret']),
 (5, 'local', [('goto','Local/Distance'), 'down', 'ret']),
 (6, 'rx462562', [('goto','Rx Frequency'), ('t','462.56250'), 'ret']),
 (7, 'tx462562', [('goto','Tx Frequency'), ('t','462.56250'), 'ret']),
 (8, 'rxsq_down', [('goto','Rx Squelch Type'), 'down', 'ret']),
 (9, 'txsq_down', [('goto','Tx Squelch Type'), 'down', 'ret']),
 (10, 'rxcode_down', [('goto','Rx Squelch Code'), 'down', 'ret']),
 (11, 'name_up', [('goto','Name'), 'up', 'ret']),
]
only = sys.argv[1:]
for n, name, seq in B:
    if only and name not in only: continue
    exp(n, name, mode_screen, seq)
    r = [l for l in text().split('\n')]
