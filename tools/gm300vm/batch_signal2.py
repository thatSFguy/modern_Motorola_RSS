"""More signalling saves: what batch_signal.py's rows do not reach.
Folders rss/E/760 on."""
import os, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from batch_signal import *

B2 = {
    'sg_call2': down(12, L, 2), 'sg_call3': down(12, L, 3),
    'sg_ack5': down(20, R, 5),
    'sg_hd1': down(18, L) + [('goto', 'Horn/Lights Delay'), 'down', 'ret'],
    'sg_hdup': down(18, L) + [('goto', 'Horn/Lights Delay'), 'up', 'ret'],
    'sg_hdup3': down(18, L) + [('goto', 'Horn/Lights Delay'), 'up', 'up', 'up', 'ret'],
    'sg_hd2': down(18, L, 2) + [('goto', 'Horn/Lights Delay'), 'down', 'down', 'ret'],
    'sg_add': ['f8'],
}

if __name__ == '__main__':
    done = open(os.path.join(ORACLE, 'log.jsonl')).read()
    for i, (name, seq) in enumerate(B2.items()):
        if (sys.argv[1:] and name not in sys.argv[1:]) or '"%s"' % name in done:
            continue
        try:
            exp(760 + i, name, signal_system, seq)
        except SystemExit as e:
            print('FAILED', name, re.sub(r'\s+', ' ', str(e))[:500], flush=True)
            restart_rss()
