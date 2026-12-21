"""Other models: RSS opens copies of the base whose model bytes (0x0b,
0x0c), band code (0x12) and frequency words were changed, shows them, and
saves them with other frequencies. That proves how each band stores
frequencies without having such a radio's archive.

    GM300VM=... python3 -I batch_models.py make   # VM stopped: write the copies
    GM300VM=... python3 -I batch_models.py        # VM at RSS's main menu

The copies go in rss/E/900 on and, as var_NAME.bin, in the oracle folder."""
import glob, os, shutil, subprocess, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from gm import *

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', '..')
# name: family, model, byte 0x12, base Hz, Rx in the copy, then Rx and Tx for RSS
M = {
    'vhf': (0x1b, 0x90, 0x4c, 136_000_000, 154_600_000, '157.45000', '151.62500'),
    'vhflow': (0x1b, 0x8e, 0x44, 136_000_000, 140_000_000, '141.90625', '139.98500'),
    'uhf403': (0x1b, 0x91, 0x41, 402_590_000, 410_000_000, '412.12500', '420.00625'),
    'uhf465': (0x1b, 0x95, 0x51, 402_590_000, 480_000_000, '480.17500', '469.00000'),
    'uhf490': (0x1b, 0x6f, 0x59, 402_590_000, 500_000_000, '501.55000', '512.51250'),
    'uhf385': (0x1b, 0xd7, 0x41, 384_810_000, 410_000_000, '408.24000', '418.00625'),
    'low36': (0x1b, 0x8c, 0x4f, 0, 40_000_000, '38.88000', '39.50000'),
    'low42': (0x1b, 0x8d, 0x57, 0, 45_000_000, '46.65500', '44.00000'),
    'm120': (0x20, 0xaf, 0x4c, 136_000_000, 154_600_000, '159.40000', '151.62500'),
    'm10': (0x21, 0xb3, 0x49, 402_590_000, 460_000_000, '456.84000', '461.00000'),
    'm130': (0x29, 0xaf, 0x4c, 136_000_000, 154_600_000, '161.35000', '151.62500'),
}


def make():
    mrss = os.path.join(ROOT, 'mrss')
    tmp = os.path.join(V, 'variant.plain')
    base = sorted(g for g in glob.glob(os.path.join(V, 'rss', 'ARCHIVE', '*')) if not g.lower().endswith('.dbf'))[0]
    for i, (name, (fam, model, bnd, b0, rx, _, _)) in enumerate(M.items()):
        subprocess.run([mrss, 'decrypt', base, tmp], check=True)
        p = bytearray(open(tmp, 'rb').read())
        p[0x0b], p[0x0c], p[0x12] = model, fam, bnd
        w = (rx - b0) // 5000
        p[0x204:0x208] = bytes([w >> 8, w & 255]) * 2
        for a, c, z in ((0x12, 0x56, 0x57), (0x200, 0x202, 0x215)):
            p[c] = 0; p[c] = -sum(p[a:z]) & 255
        p[0x11] = -sum(p[:0x11]) & 255
        open(tmp, 'wb').write(p)
        d = os.path.join(V, 'rss', 'E', '%03d' % (900 + i)); os.makedirs(d, exist_ok=True)
        for n in (950, 970):
            os.makedirs(os.path.join(V, 'rss', 'E', '%03d' % (n + i)), exist_ok=True)
        out = os.path.join(d, os.path.basename(base))
        subprocess.run([mrss, 'encrypt', tmp, out, '0x5a'], check=True)
        shutil.copy(os.path.join(V, 'rss', 'ARCHIVE', 'GM300.DBF'), d)
        shutil.copy(out, os.path.join(ORACLE, 'var_%s.bin' % name))


def run():
    done = open(os.path.join(ORACLE, 'log.jsonl')).read()
    for i, (name, m), pre, folder in [(*x, *y) for y in (('mv_', 950), ('mi_', 970)) for x in enumerate(M.items())]:
        # mi_: inverted DPL, whose receive bit differs by band
        if (sys.argv[1:] and name not in sys.argv[1:]) or '"%s"' % (pre + name) in done:
            continue
        try:
            load_base('D:\\E\\%03d' % (900 + i)); mode_screen()
        except SystemExit as e:
            print(name, 'not opened:', re.sub(r'\s+', ' ', str(e))[:600], text()[:400], flush=True)
            restart_rss()
            continue
        was = text()
        if pre == 'mv_':
            for label, f in (('Rx Frequency', m[5]), ('Tx Frequency', m[6])):
                goto(label); typ(f); keys('ret'); time.sleep(0.5)
        else:
            goto('Rx Squelch Type'); keys('down', 'down', 'ret'); time.sleep(0.5)
            goto('Rx Squelch Code'); typ('023'); keys('ret'); time.sleep(0.5)
        keep(folder + i, pre + name, base='var_' + name, was=was, screen=text())


if __name__ == '__main__':
    make() if sys.argv[1:] == ['make'] else run()
