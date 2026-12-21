"""The VM's floppy (drive A:) fills up: FAT12's root folder holds 224
files, whatever their size, and RSS then cannot save. RSS says nothing a
batch can see, so every save after that is "NOT saved". make_room() is
called before each save: when fewer than MIN_FREE entries are left, it
swaps in a copy that keeps only the bases and the files not yet copied
out (to OUT), after backing up the full image beside it.

The swap goes through QMP (eject, then blockdev-change-medium), so Windows
sees a disk change; writing the image under a running VM would not be
seen and could be overwritten from its cache.
"""
import os, shutil, struct, subprocess, sys, tempfile, time
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import qmp

MIN_FREE = 4
HERE = os.path.dirname(os.path.abspath(__file__))


def _geometry(img):
    bps, spc, res, nfat, rootn, _, _, spf = struct.unpack_from('<HBHBHHBH', img, 11)
    fat = res * bps
    root = fat + nfat * spf * bps
    return bps, spc, nfat, spf, rootn, fat, root


def names(path):
    """The files in the floppy's root folder (8.3 names, no extension)."""
    img = open(path, 'rb').read()
    _, _, _, _, rootn, _, root = _geometry(img)
    out = []
    for e in range(rootn):
        o = root + e * 32
        if img[o] == 0:
            break
        if img[o] == 0xe5 or img[o + 11] & 0x18:  # deleted, volume label, folder
            continue
        n, x = img[o:o + 8].decode('ascii', 'replace').strip(), img[o + 8:o + 11].decode('ascii', 'replace').strip()
        out.append(n + ('.' + x if x else ''))
    return out


def free_entries(path):
    img = open(path, 'rb').read()
    _, _, _, _, rootn, _, root = _geometry(img)
    return sum(1 for e in range(rootn) if img[root + e * 32] in (0, 0xe5))


def make_room(path, out, keep, sock):
    """Swap in a pruned floppy when its root folder is nearly full. keep:
    names that must stay (the plan's bases). A file goes only once it is
    in out, byte for byte."""
    if free_entries(path) >= MIN_FREE:
        return
    stay, gone = [], []
    with tempfile.TemporaryDirectory() as tmp:
        for n in names(path):
            mine = os.path.join(out, n)
            if n not in keep and os.path.exists(mine):
                data = subprocess.run(['7z', 'e', '-so', path, n], capture_output=True, check=True).stdout
                if data == open(mine, 'rb').read():
                    gone.append(n)
                    continue
            stay.append(n)
        if len(stay) > 224 - MIN_FREE:
            sys.exit('floppy: %d files cannot go (not copied out, or bases): make room by hand' % len(stay))
        subprocess.run(['7z', 'e', '-y', '-o' + tmp, path] + stay, capture_output=True, check=True)
        img = bytearray(open(path, 'rb').read())
        bps, spc, nfat, spf, rootn, fat, root = _geometry(img)
        dstart = root + rootn * 32
        for k in range(nfat):  # empty FATs (keep the media bytes), root and data
            o = fat + k * spf * bps
            img[o + 3:o + spf * bps] = bytes(spf * bps - 3)
        img[root:] = bytes(len(img) - root)
        new = os.path.join(tmp, 'new.img')
        open(new, 'wb').write(img)
        for n in stay:
            subprocess.run([sys.executable, '-I', os.path.join(HERE, 'addfloppy.py'), new, n, os.path.join(tmp, n)], check=True)
        for n in stay:
            got = subprocess.run(['7z', 'e', '-so', new, n], capture_output=True, check=True).stdout
            if got != open(os.path.join(tmp, n), 'rb').read():
                sys.exit('floppy: %s did not copy; the image is unchanged' % n)
        backup = path[:-4] + '-full-%s.img' % time.strftime('%Y%m%d-%H%M%S')
        shutil.copyfile(path, backup)
        f = qmp.conn(sock)
        dev = next(d['device'] for d in qmp.cmd(f, 'query-block')['return']
                   if d.get('inserted', {}).get('file') == os.path.abspath(path))
        r = qmp.cmd(f, 'eject', device=dev)
        if 'error' in r:
            sys.exit('floppy: eject: %s' % r['error'])
        shutil.copyfile(new, path)
        r = qmp.cmd(f, 'blockdev-change-medium', device=dev, filename=os.path.abspath(path), format='raw')
        if 'error' in r:
            sys.exit('floppy: insert: %s (the full image is %s)' % (r['error'], backup))
    print('floppy: %d files copied out removed, %d kept; the full image is %s' % (len(gone), len(stay), backup), flush=True)
    time.sleep(2)
