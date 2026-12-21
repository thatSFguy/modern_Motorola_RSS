"""Drive the GM300 RSS (DOS, text mode) in the FreeDOS VM (boot.sh).

    python3 -I gm.py "screen()"          # print the 80x25 text screen
    python3 -I gm.py "keys('f2')" "screen()"

The screen is read straight from VGA text memory (0xb8000) over QMP, so
scripts can wait for and match exact text instead of screenshots.
"""
import os, re, sys, time
sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', 'rssvm'))
import qmp

V = os.environ.get('GM300VM') or os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', '..', 'archives', 'gm300vm')
_f = None


def f():
    global _f
    if _f is None:
        _f = qmp.conn(os.path.join(V, 'qmp.sock'))
    return _f


def hmp(c):
    return qmp.cmd(f(), 'human-monitor-command', **{'command-line': c})['return']


def cells():
    """The 2000 (char, attr) pairs of the text screen."""
    out = hmp('xp /4000bx 0xb8000')
    b = [int(x, 16) for x in re.findall(r'0x([0-9a-f]{2})\b', re.sub(r'^[0-9a-f]+:', '', out, flags=re.M))]
    return list(zip(b[0::2], b[1::2]))


def lines():
    c = cells()
    return [''.join(chr(ch) if 32 <= ch < 127 else ' ' for ch, _ in c[r*80:(r+1)*80]) for r in range(25)]


def cursor():
    """(row, col) of the cursor, from the BIOS data area."""
    b = [int(x, 16) for x in re.findall(r'0x([0-9a-f]{2})\b', hmp('xp /2bx 0x450').split(':', 1)[1])]
    return b[1], b[0]


def field():
    """The text of the cursor's row: which field is being edited."""
    r, c = cursor()
    return lines()[r].rstrip()


def screen():
    r, c = cursor()
    for i, l in enumerate(lines()):
        print('%2d%s%s' % (i, '>' if i == r else ' ', l.rstrip()))


def text():
    return '\n'.join(lines())


def wait(s, t=30):
    """Wait until S (a regex) is on the screen."""
    end = time.time() + t
    while time.time() < end:
        if re.search(s, text()):
            return True
        time.sleep(0.5)
    raise SystemExit('timeout waiting for %r\n%s' % (s, text()))


def keys(*ks, delay=0.3):
    for k in ks:
        qmp.key(f(), k)
        time.sleep(delay)


def typ(s):
    qmp.typ(f(), s)


def start():
    """From power-on: leave the FreeDOS installer for DOS, run RSS from D:,
    and stop at its main menu."""
    wait('Turkish', 90); time.sleep(2); keys('ret')
    wait('Return to DOS'); time.sleep(2); keys('down'); time.sleep(1); keys('ret')
    wait('aborted'); time.sleep(2)
    typ('d:'); keys('ret'); typ('gm300'); keys('ret')
    wait('Press Any Key To Continue'); keys('spc')
    wait('MAIN MENU')


def main_menu():
    """F10 until the main menu shows (never from a screen that asks)."""
    for _ in range(4):
        if 'MAIN MENU' in text():
            return
        keys('f10'); time.sleep(2)
    wait('MAIN MENU', 5)


def run_rss():
    """At the D:\\> prompt: start RSS and stop at its main menu."""
    typ('gm300'); keys('ret')
    wait('Press Any Key To Continue'); time.sleep(1); keys('spc')
    wait('MAIN MENU'); time.sleep(1)


def restart_rss():
    """Quit RSS to DOS and start it again (it runs out of memory)."""
    main_menu()
    for _ in range(4):  # F10 answers both "changes will be lost" and "exit to DOS"
        keys('f10'); time.sleep(2.5)
        if re.search(r'D:\\>', text()) and 'MAIN MENU' not in text():
            break
    wait(r'D:\\>'); time.sleep(1)
    run_rss()


def path(p):
    """In an Archive Path field: overwrite it with P."""
    typ(p); keys(*['delete'] * 12, delay=0.1); keys('ret')


def load_base(p='D:\\ARCHIVE'):
    """GET the first archive listed in folder P (the base)."""
    main_menu(); keys('f3'); wait('GET / SAVE MENU'); time.sleep(1)
    keys('f3'); wait('GET FILE|Will Be Lost'); time.sleep(1)
    if 'Will Be Lost' in text():  # unsaved changes: F2 drops them, on this box only
        keys('f2'); wait('GET FILE'); time.sleep(1)
    if 'Path Does Not Exist' not in text():
        keys('f2')
        try:
            wait('Enter Path Name', 10)
        except SystemExit:  # a missed key: F2 is CHANGE ARCHIVE on this screen
            wait('GET FILE', 1); keys('f2'); wait('Enter Path Name')
        time.sleep(0.5)
    path(p); wait('RADIO SERIAL NUMBERS'); time.sleep(1)
    keys('f8'); wait('GET / SAVE MENU|Error Number')
    if 'Error Number' in text():
        raise SystemExit('RSS refused the archive')
    time.sleep(1)


def save_to(p):
    """Save the codeplug in RSS into folder P (which must exist and be
    empty), skipping the backup diskette."""
    main_menu(); keys('f3'); wait('GET / SAVE MENU'); time.sleep(1)
    keys('f7'); wait('Press F8 To Save File'); time.sleep(1)
    keys('f2'); wait('Enter Path Name'); time.sleep(0.5)
    path(p); wait('Continue to Create New File'); time.sleep(1)
    keys('f2'); wait('Press F8 To Save File'); time.sleep(1)
    keys('f8'); wait('FILE BACKUP PROCEDURE'); time.sleep(1)
    keys('f10'); wait('GET / SAVE MENU'); time.sleep(1)


def mode_screen():
    main_menu(); keys('f4'); wait('CHANGE/VIEW CODEPLUG MENU'); time.sleep(1)
    keys('f5'); wait('CHANGE/VIEW:MODE'); time.sleep(1)


def cv_screen(key, title):
    """A screen of the CHANGE/VIEW menu: KEY opens it, TITLE shows on it."""
    def fn():
        main_menu(); keys('f4'); wait('CHANGE/VIEW CODEPLUG MENU'); time.sleep(1)
        keys(key); wait(title); time.sleep(1)
    return fn


radio_wide = cv_screen('f2', 'CHANGE/VIEW:RADIO WIDE')
call_list = cv_screen('f9', 'CALL LIST CONFIGURATION')


def rw_sub(key, title):
    """A screen under Radio Wide (F7 scan options, F9 accessory)."""
    def fn():
        radio_wide(); keys(key); wait(title); time.sleep(1)
    return fn


scan_options = rw_sub('f7', 'RADIO-WIDE SCAN OPTIONS')
accessory = rw_sub('f9', 'ACCESSORY CONNECTOR CONFIG')


def on(label):
    """Is the cursor on LABEL's own field? Two fields can share a row, so
    the label must be the nearest one left of the cursor."""
    r, c = cursor()
    l = lines()[r]
    i = l.find(label)
    if i < 0 or i > c:
        return False
    # between the label and the cursor: dots, spaces and the value only
    return not re.search(r'\S\s{2,}[A-Z][A-Za-z]+ ?[A-Za-z0-9 ]*(\([a-z]+\))?\.{2,}', l[i:c + 1])


def goto(label, n=40):
    """Press Enter until the cursor is on LABEL's field."""
    for _ in range(n):
        if on(label):
            return
        keys('ret'); time.sleep(0.4)
    raise SystemExit('field %r not found' % label)


def at(r, c):
    """Press Enter until the cursor is at row R, column C (tables, where a
    label is not enough)."""
    for _ in range(40):
        if cursor() == (r, c):
            return
        keys('ret'); time.sleep(0.4)
    raise SystemExit('no field at %d,%d' % (r, c))


def value(label):
    """The value shown after LABEL, up to the next column."""
    l = next(x for x in lines() if label in x)
    return re.split(r'\s{2,}', re.sub(r'^.*?\.{2,}', '', l[l.index(label):]).strip())[0]


def values(label, n=60, key='down'):
    """Step LABEL's field through its choices (nothing is saved)."""
    goto(label)
    seen = [value(label)]
    for _ in range(n):
        keys(key); time.sleep(0.5)
        v = value(label)
        if v == seen[0]:
            break
        seen.append(v)
    print(label, '->', seen, flush=True)
    return seen


ORACLE = os.path.join(V, '..', 'gm300-oracle')


def exp(n, name, screen_fn, seq):
    """Load the base, open a screen, play SEQ (key names; ('t', s) types
    s; ('goto', label) moves to a field, ('at', row, col) to a table cell), save into D:\\E\\n and copy the
    file to archives/gm300-oracle/NAME.bin, logging what was done."""
    load_base(); screen_fn()
    play(seq)
    keep(n, name, seq=seq, screen=text())


def play(seq):
    """Play the steps of exp()."""
    for k in seq:
        if isinstance(k, tuple) and k[0] == 't':
            typ(k[1])
        elif isinstance(k, tuple) and k[0] == 'goto':
            goto(k[1])
        elif isinstance(k, tuple) and k[0] == 'at':
            at(k[1], k[2])
        else:
            keys(k)
        time.sleep(0.5)


def keep(n, name, **log):
    """Save the codeplug RSS holds into D:\\E\\n, copy the file to
    archives/gm300-oracle/NAME.bin and log what was done."""
    import glob, json, shutil
    save_to('D:\\E\\%03d' % n)
    time.sleep(1)
    got = [g for g in glob.glob(os.path.join(V, 'rss', 'E', '%03d' % n, '*')) if not g.lower().endswith('.dbf')]
    if len(got) != 1:
        raise SystemExit('expected one archive in E/%03d, found %s' % (n, got))
    os.makedirs(ORACLE, exist_ok=True)
    shutil.copy(got[0], os.path.join(ORACLE, name + '.bin'))
    with open(os.path.join(ORACLE, 'log.jsonl'), 'a') as lf:
        lf.write(json.dumps({'n': n, 'name': name, **log}) + '\n')
    print('saved', name, flush=True)


def probe(folder, screens=(('mode', None),)):
    """Load the archive in FOLDER and return {name: screen text} for each
    screen (name, function opening it; None = the Mode screen). If RSS
    complains on loading, returns {'error': screen text}."""
    try:
        load_base(folder)
    except SystemExit:
        t = text()
        main_menu()
        return {'error': t}
    out = {}
    for name, fn in screens:
        (fn or mode_screen)()
        out[name] = text()
    return out


if __name__ == '__main__':
    for a in sys.argv[1:]:
        eval(a)
