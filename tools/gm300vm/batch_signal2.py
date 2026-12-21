"""More signalling saves: what batch_signal.py's rows do not reach.
Takes the last empty folders of rss/E (made before the VM boots)."""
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
    'sg_add3': ['f8', 'f8'],
    # Deleting (F7, F2) is not here: RSS then refuses to save, error 92,
    # no signalling system for the emergency alarm.
}

if __name__ == '__main__':
    done = open(os.path.join(ORACLE, 'log.jsonl')).read()
    E = os.path.join(V, 'rss', 'E')
    free = [int(d) for d in sorted(os.listdir(E)) if not os.listdir(os.path.join(E, d))]
    for name, seq in B2.items():
        if (sys.argv[1:] and name not in sys.argv[1:]) or '"%s"' % name in done:
            continue
        try:
            exp(free.pop(), name, signal_system, seq)
        except SystemExit as e:
            print('FAILED', name, re.sub(r'\s+', ' ', str(e))[:500], flush=True)
            restart_rss()
