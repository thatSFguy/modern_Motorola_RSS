"""What the SIGNALLING RADIO WIDE and SIGNAL SYSTEM fields offer around
their limits: steps each down past its lowest value. Saves nothing.

    python3 -I probe_wide.py"""
import os, sys
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from batch_signal import *

if __name__ == '__main__':
    load_base(); signal_wide()
    for label, n in (('Auto Reset Timer', 12), ('PTT Repeat Timer', 12), ('Tx Hold Time', 16), ('Call List Time Out', 20), ('Select V Sidetones', 4), ('Revert Mode', 4)):
        values(label, n)
    signal_system(); play(down(18, L)); values('Horn/Lights Delay', 6)
