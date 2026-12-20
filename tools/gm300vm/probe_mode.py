"""Reverse mapping, step 2: open each variant variants.py wrote (rss/E/NNN)
in RSS and keep the Mode screen it shows, one JSON line per variant in
archives/gm300-oracle/probe_mode.jsonl. RSS is restarted every 20 loads
(it runs out of DOS memory after about 40). Resumes past variants already
in the output."""
import json, os, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from gm import *

OUT = os.path.join(ORACLE, 'probe_mode.jsonl')
m = json.load(open(os.path.join(V, 'rss', 'variants.json')))
done = set()
if os.path.exists(OUT):
    done = {json.loads(l)['n'] for l in open(OUT)}
loads = 0
for n in sorted(m, key=int):
    if int(n) in done:
        continue
    if loads and loads % 20 == 0:
        restart_rss()
    off, v = m[n]
    r = probe('D:\\E\\%03d' % int(n))
    loads += 1
    with open(OUT, 'a') as f:
        f.write(json.dumps({'n': int(n), 'off': off, 'val': v, **r}) + '\n')
    print(n, hex(off), hex(v), 'error' if 'error' in r else 'ok', flush=True)
