"""Reverse mapping, the mode record. Write variants of the base plain image: one byte of the mode record
(0x200-0x214, 21 bytes) changed, record checksum (0x202) refixed, then scrambled by
mrss encrypt. Each goes in rss/E/NNN (VM must be stopped). Prints a map."""
import glob, json, os, shutil, subprocess, sys
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', '..')
R = os.path.join(ROOT, 'archives', 'gm300vm', 'rss', 'E')
MRSS = os.path.join(ROOT, 'mrss')
subprocess.run([MRSS, 'decrypt', [g for g in glob.glob(os.path.join(R, '001', '*')) if not g.lower().endswith('.dbf')][0], os.path.join(R, '..', 'base.plain')], check=True)
NAME = os.path.basename(glob.glob(os.path.join(R, '001', 'a*'))[0]).upper()  # RSS names files from the serial
DBF = [os.path.basename(g) for g in glob.glob(os.path.join(R, '001', '*')) if g.lower().endswith('.dbf')][0]
base = bytearray(open(os.path.join(R, '..', 'base.plain'), 'rb').read())
known = {0x200, 0x201, 0x202} | set(range(0x204, 0x210))
todo = []
for off in range(0x200, 0x215):  # mode 1 only: the next record starts at 0x215
    if off in known: continue
    for bit in range(8):
        todo.append((off, base[off] ^ (1 << bit)))
start = int(sys.argv[1]) if len(sys.argv) > 1 else 200
m = {}
for i, (off, v) in enumerate(todo):
    n = start + i
    p = bytearray(base); p[off] = v
    p[0x202] = (p[0x202] - (sum(p[0x200:0x215]) & 0xff)) & 0xff
    assert sum(p[0x200:0x215]) & 0xff == 0
    d = '%s/%03d' % (R, n); os.makedirs(d, exist_ok=True)
    plain = os.path.join(R, '..', 'variant.plain')
    open(plain, 'wb').write(p)
    key = '0x%02x' % (1 + n % 255)
    subprocess.run([MRSS, 'encrypt', plain, os.path.join(d, NAME), key], check=True)
    shutil.copy(os.path.join(R, '001', DBF), os.path.join(d, 'GM300.DBF'))  # RSS lists archives from it
    m[n] = [off, v]
json.dump(m, open(os.path.join(R, '..', 'variants.json'), 'w'))
print(len(todo), 'variants', start, '-', start + len(todo) - 1)
