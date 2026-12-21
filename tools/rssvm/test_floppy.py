"""Tests for floppy.py and addfloppy.py on a made-up FAT12 image; the QEMU
side (QMP) is faked, so no VM is needed. Needs 7z, as floppy.py does.

    python3 -I tools/rssvm/test_floppy.py
"""
import contextlib, io, os, struct, subprocess, sys, tempfile, unittest, warnings
HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import floppy


def blank(path):
    """An empty 1.44 MB FAT12 floppy."""
    img = bytearray(1474560)
    img[0:3] = b'\xeb\x3c\x90'
    img[3:11] = b'MSDOS5.0'
    struct.pack_into('<HBHBHHBHHHII', img, 11, 512, 1, 1, 2, 224, 2880, 0xf0, 9, 18, 2, 0, 0)
    img[38] = 0x29
    img[43:62] = b'NO NAME    FAT12   '
    img[510:512] = b'\x55\xaa'
    for k in range(2):
        o = 512 + k * 9 * 512
        img[o:o + 3] = b'\xf0\xff\xff'
    open(path, 'wb').write(img)


class QMP:
    """Answers as QEMU would, and notes the commands."""

    def __init__(self, img, fail=None):
        self.img, self.fail, self.sent = os.path.abspath(img), fail, []

    def conn(self, sock):
        return self

    def cmd(self, f, name, **kw):
        self.sent.append(name)
        if name == self.fail:
            return {'error': 'no'}
        if name == 'query-block':
            return {'return': [{'device': 'ide0'}, {'device': 'floppy0', 'inserted': {'file': self.img}}]}
        return {'return': {}}


class Floppy(unittest.TestCase):
    def setUp(self):
        warnings.simplefilter("ignore", ResourceWarning)
        self.tmp = tempfile.TemporaryDirectory()
        self.out = os.path.join(self.tmp.name, 'out')
        os.mkdir(self.out)
        self.img = os.path.join(self.tmp.name, 'a.img')
        blank(self.img)
        self.real, self.sleep = floppy.qmp, floppy.time.sleep
        floppy.time.sleep = lambda s: None
        self.qmp = floppy.qmp = QMP(self.img)

    def tearDown(self):
        floppy.qmp, floppy.time.sleep = self.real, self.sleep
        self.tmp.cleanup()

    def add(self, name, data, copied=None):
        """Put a file on the floppy; copied: what the out folder holds."""
        p = os.path.join(self.tmp.name, 'f')
        open(p, 'wb').write(data)
        subprocess.run([sys.executable, '-I', os.path.join(HERE, 'addfloppy.py'), self.img, name, p],
                       check=True, capture_output=True)
        if copied is not None:
            open(os.path.join(self.out, name), 'wb').write(copied)

    def read(self, name):
        return subprocess.run(['7z', 'e', '-so', self.img, name], capture_output=True, check=True).stdout

    def room(self, keep=()):
        with contextlib.redirect_stdout(io.StringIO()):
            floppy.make_room(self.img, self.out, set(keep), 'sock')

    def fill(self):
        """221 files, so 3 entries are free: under MIN_FREE."""
        self.add('BASE', b'b' * 700, b'b' * 700)
        self.add('NEW', b'n' * 700)
        self.add('DIFF', b'd' * 700, b'x' * 700)
        img = bytearray(open(self.img, 'rb').read())
        _, _, _, _, _, _, root = floppy._geometry(img)
        for i in range(3, 221):  # empty files are entries too
            n = b'E%03d' % i
            img[root + i * 32:root + i * 32 + 32] = n.ljust(11) + bytes([0x20]) + bytes(20)
            open(os.path.join(self.out, n.decode()), 'wb').close()
        open(self.img, 'wb').write(img)

    def test_names_and_free(self):
        self.assertEqual((floppy.names(self.img), floppy.free_entries(self.img)), ([], 224))
        self.add('MREAD', b'1' * 700)
        self.add('MS1', b'2' * 700)
        self.assertEqual((floppy.names(self.img), floppy.free_entries(self.img)), (['MREAD', 'MS1'], 222))
        self.assertEqual(self.read('MS1'), b'2' * 700)

    def test_leaves_a_floppy_with_room(self):
        self.add('MREAD', b'1' * 700, b'1' * 700)
        was = open(self.img, 'rb').read()
        self.room()
        self.assertEqual(open(self.img, 'rb').read(), was)
        self.assertEqual(self.qmp.sent, [])

    def test_prunes_only_what_is_copied_out(self):
        self.fill()
        was = open(self.img, 'rb').read()
        self.room(['BASE'])
        # Kept: the base, a save not copied out, and one that differs from its copy.
        self.assertEqual(sorted(floppy.names(self.img)), ['BASE', 'DIFF', 'NEW'])
        for n, c in (('BASE', b'b'), ('NEW', b'n'), ('DIFF', b'd')):
            self.assertEqual(self.read(n), c * 700)
        backup = [f for f in os.listdir(self.tmp.name) if '-full-' in f]
        self.assertEqual(len(backup), 1)
        self.assertEqual(open(os.path.join(self.tmp.name, backup[0]), 'rb').read(), was)
        self.assertEqual(self.qmp.sent, ['query-block', 'eject', 'blockdev-change-medium'])

    def test_eject_refused_changes_nothing(self):
        self.fill()
        was = open(self.img, 'rb').read()
        self.qmp.fail = 'eject'
        with self.assertRaises(SystemExit):
            self.room()
        self.assertEqual(open(self.img, 'rb').read(), was)

    def test_nothing_can_go(self):
        self.fill()
        for f in os.listdir(self.out):
            os.remove(os.path.join(self.out, f))
        with self.assertRaises(SystemExit):
            self.room()
        self.assertEqual(len(floppy.names(self.img)), 221)


if __name__ == '__main__':
    unittest.main()
