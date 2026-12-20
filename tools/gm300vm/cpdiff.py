"""Diff GM300 oracle saves against the base, in the plain image.

    python3 -I cpdiff.py NAME...     (names from archives/gm300-oracle/log.jsonl)

Uses mrss (built at the repo root: make build) to unscramble. Prints the
changed offsets (key and header checksum left out) and the screen as it
was before saving."""
import glob, json, os, subprocess, sys
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', '..')
O = os.path.join(ROOT, 'archives', 'gm300-oracle')
BASE = os.environ.get('GM300_BASE') or [g for g in glob.glob(os.path.join(ROOT, 'archives', 'gm300vm', 'rss', 'E', '001', '*')) if not g.lower().endswith('.dbf')][0]


def plain(path):
    out = os.path.join(O, '.plain.tmp')
    subprocess.run([os.path.join(ROOT, 'mrss'), 'decrypt', path, out], check=True)
    return open(out, 'rb').read()


if __name__ == '__main__':
    base = plain(BASE)
    log = {}
    for l in open(os.path.join(O, 'log.jsonl')):
        d = json.loads(l); log[d['name']] = d
    for name in sys.argv[1:]:
        p = plain(os.path.join(O, name + '.bin'))
        ch = ['%x:%02x>%02x' % (i, base[i], p[i]) for i in range(len(p)) if p[i] != base[i] and i not in (0x10, 0x11)]
        print(name, ' '.join(ch))
        rows = log[name]['screen'].split('\n')
        print('   ', ' | '.join(r.strip() for r in rows[6:21] if r.strip())[:400])
