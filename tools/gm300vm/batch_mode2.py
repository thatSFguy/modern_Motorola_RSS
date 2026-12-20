import os, sys; sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from gm import *
B = []
n = 12
for f in ['462.55000','462.57500','462.60000','462.58750','462.56500','467.56250','450.00000','455.00000','460.00000','465.00000','470.00000','465.28750','465.26250','465.28000']:
    B.append((n, 'rx' + f.replace('.', ''), [('goto','Rx Frequency'), ('t', f), 'ret'])); n += 1
for f in ['450.00000','467.56250','465.28750']:
    B.append((n, 'tx' + f.replace('.', ''), [('goto','Tx Frequency'), ('t', f), 'ret'])); n += 1
for k in (2, 3, 4):
    B.append((n, 'rxsq_down%d' % k, [('goto','Rx Squelch Type')] + ['down'] * k + ['ret'])); n += 1
for k in (2, 3, 5, 10, 20):
    B.append((n, 'rxcode_down%d' % k, [('goto','Rx Squelch Code')] + ['down'] * k + ['ret'])); n += 1
for k in (1, 3):
    B.append((n, 'txcode_down%d' % k, [('goto','Tx Squelch Code')] + ['down'] * k + ['ret'])); n += 1
B.append((n, 'bcl_down2', [('goto','Busy Channel Lockout'), 'down', 'down', 'ret'])); n += 1
B.append((n, 'tot255', [('goto','Time Out Timer'), ('t','255'), 'ret'])); n += 1
print('last', n - 1)
for n, name, seq in B:
    try:
        exp(n, name, mode_screen, seq)
    except SystemExit as e:
        print('FAILED', name, str(e)[:300]); main_menu()
