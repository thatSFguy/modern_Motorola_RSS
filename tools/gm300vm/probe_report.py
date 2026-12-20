"""Summarise probe_mode.jsonl: for each changed byte/bit, which lines of
the Mode screen differ from the base's (taken from the log entry named
BASE_ENTRY, a save that changed nothing)."""
import json, os, sys
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', '..')
O = os.path.join(ROOT, 'archives', 'gm300-oracle')
BASE_ENTRY = 'name_up'
base = None
for l in open(os.path.join(O, 'log.jsonl')):
    d = json.loads(l)
    if d['name'] == BASE_ENTRY:
        base = d['screen'].split('\n')
rows = range(5, 21)  # the Mode screen's fields
for l in open(os.path.join(O, 'probe_mode.jsonl')):
    d = json.loads(l)
    tag = '+%02x=%02x' % (d['off'] - 0x200, d['val'])
    if 'error' in d:
        msg = [x.strip() for x in d['error'].split('\n')[:4] if x.strip()]
        print(tag, 'ERROR', ' / '.join(msg)[:150]); continue
    s = d['mode'].split('\n')
    diff = [s[r].strip() for r in rows if s[r] != base[r]]
    print(tag, ' || '.join(diff) if diff else '-')
