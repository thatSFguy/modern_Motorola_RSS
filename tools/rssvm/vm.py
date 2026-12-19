"""Drive RSS 3.2 in the QEMU VM (boot.sh) from the keyboard: the mouse does
not work there. Used to make oracle archives: open a base archive, change
one setting, save under a new name on A:.

    python3 -I vm.py "start()"            # after boot: launch RSS
    python3 -I vm.py "exp('MX14', ['tab']*16, 'f4')"

RSS habits learnt the hard way:
- Combo values change only from the open list: Alt+Down, arrows, Enter.
  Typing a letter does not select. Long lists: Page Down moves by 7.
- A check box or text field is committed when focus leaves it: end with Tab.
- Ctrl+PgDn switches a tabbed screen's tab. Alt+S opens the Service menu
  (alignment): never press Enter there.
- Saving closes the screen. A Value Out of Range box blocks the save.
"""
import os, sys, time
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import qmp
from PIL import Image

V = os.environ.get('RSSVM') or os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', '..', 'archives', 'vm')
SHOTS = os.path.join(V, 'shots')
os.makedirs(SHOTS, exist_ok=True)
_f = None


def f():
    global _f
    if _f is None:
        _f = qmp.conn(os.path.join(V, 'qmp.sock'))
    return _f


def shot(name):
    p = os.path.join(SHOTS, name + '.png')
    qmp.cmd(f(), 'screendump', filename=p, format='png')
    time.sleep(0.4)
    return p


def keys(*ks, delay=0.4):
    for k in ks:
        qmp.key(f(), k)
        time.sleep(delay)


def typ(s):
    qmp.typ(f(), s)


def rgb(x, y):
    return Image.open(shot('_w')).convert('RGB').getpixel((x, y))


def is_blue(p):
    return p[2] > 100 and p[0] < 60


def start():
    """From the Windows 98 desktop: run RSS."""
    keys('esc'); time.sleep(8); keys('esc'); time.sleep(8)
    keys('ctrl-esc'); time.sleep(2); keys('r'); time.sleep(3)
    typ('C:\\MRSS\\1225\\1225.EXE'); keys('ret'); time.sleep(25)


def name_box_has_text():
    im = Image.open(shot('_w')).convert('L')
    return any(im.getpixel((x, y)) < 80 for x in range(128, 250) for y in range(189, 203))


def dialog(name):
    """In RSS's open or save dialog: dismiss warnings, type a:\\NAME, Enter."""
    for _ in range(3):
        if not is_blue(rgb(300, 72)):
            keys('ret'); time.sleep(1.5)
    for _ in range(6):
        typ('q'); time.sleep(0.5)
        if name_box_has_text():
            keys('backspace'); time.sleep(0.3)
            break
        keys('shift-tab'); time.sleep(0.5)
    else:
        raise SystemExit('no file name box')
    typ('a:\\' + name); time.sleep(0.5)
    keys('ret')


def fresh(name='mread', screen='f2'):
    """Open archive NAME from A: (dropping unsaved edits) and go to SCREEN."""
    keys('ctrl-a'); time.sleep(4)
    p = rgb(222, 233)
    if p[0] > 180 and p[1] < 60:  # "You have not saved..."
        keys('y'); time.sleep(4)
    dialog(name); time.sleep(8)
    keys(screen); time.sleep(6)


def save(name):
    keys('ctrl-s'); time.sleep(4)
    dialog(name); time.sleep(6)


def exp(name, seq, screen, base='mread', dosave=True):
    """Open BASE, go to SCREEN, press SEQ (a tuple ('t', text) types text),
    screenshot e_NAME, save as NAME."""
    fresh(base, screen)
    for k in seq:
        if isinstance(k, tuple):
            typ(k[1])
        else:
            keys(k)
        time.sleep(1.0)
    shot('e_' + name)
    if dosave:
        save(name)


if __name__ == '__main__':
    for a in sys.argv[1:]:
        eval(a)
