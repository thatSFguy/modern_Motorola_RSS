"""RSS reads and programs a simulated radio for each archive given
(NAME=ARCHIVE): simradio.sh loads it, Ctrl+R reads, Ctrl+P programs. A
dialog before the write (RSS's warnings about the archive's settings) is
screenshot as sim_NAME_dialog and answered No, which programs the codeplug
as it is. Before a read, RSS's "not saved... continue?" is answered Yes
(screenshot sim_NAME_readdialog): it drops only what RSS holds in memory. Logs: archives/simcap/NAME.log. RSS must be running (vm.py).

    python3 -I tools/rssvm/simbatch.py p93=archives/.../MP93 ...
"""
import os, subprocess, sys, time
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import vm

R = os.path.join(os.path.dirname(os.path.abspath(__file__)), '..', '..')


def byes(name):
    p = os.path.join(R, 'archives', 'simcap', name + '.log')
    return sum(1 for l in open(p) if ' bye ' in l) if os.path.exists(p) else 0


def lines(name):
    p = os.path.join(R, 'archives', 'simcap', name + '.log')
    return sum(1 for l in open(p) if ' raw ' not in l) if os.path.exists(p) else 0


def wait_byes(name, n, t):
    end = time.time() + t
    while time.time() < end:
        if byes(name) >= n:
            return True
        time.sleep(2)
    return False


for arg in sys.argv[1:]:
    name, path = arg.split('=', 1)
    for f in os.listdir(os.path.join(R, 'archives', 'simcap')):
        if f.startswith(name + '.log'):
            os.remove(os.path.join(R, 'archives', 'simcap', f))
    subprocess.run([os.path.join(R, 'tools', 'rssvm', 'simradio.sh'), name, path], check=True)
    vm.keys('ctrl-r')
    time.sleep(8)
    if lines(name) == 0:  # "You have not saved your Codeplug Data... continue?"
        vm.shot('sim_%s_readdialog' % name)
        vm.keys('y')
    ok = wait_byes(name, 1, 120)
    time.sleep(4)
    vm.shot('sim_%s_read' % name)
    if not ok:
        print(name, 'read did not finish'); continue
    before = lines(name)
    vm.keys('ctrl-p')
    time.sleep(12)
    if lines(name) == before:  # RSS has not started on the radio: a dialog
        vm.shot('sim_%s_dialog' % name)
        vm.keys('n')
    ok = wait_byes(name, 2, 300)
    time.sleep(4)
    vm.shot('sim_%s_prog' % name)
    print(name, 'programmed' if ok else 'program did not finish', flush=True)
