# Modernize Motorola RSS

A modern, cross-platform replacement for Motorola's **Radius 1225 Series
Radio Service Software** (RSS 3.2, 2000). That is the 16-bit Windows program
that programs the M1225 mobile, the P1225 portable and the R1225 repeater.
Today it only runs in a Windows 98 VM, such as 86Box with the serial port
passed through.

**Supported radio:** the Radius **M1225 mobile**, VHF 150–174 MHz (model
M43…; tested on an M43DGC90J2AA). RSS 1225 also covers the P1225
portable, the R1225 repeater and UHF M1225s; mrss does not support those
yet and refuses their archives.

The goal is one Go program, standard library only, that reads a radio,
shows and edits its channels and options, writes it back, and opens and saves
RSS's own archive files, so the two stay interchangeable.

## Status

| Piece | State |
|---|---|
| RSS archive files: unscramble, rescramble, header checksum | **Done**: `archive/`. All 13 archives RSS saved on the bench decode, and re-encode byte for byte |
| Codeplug: modes, RX/TX frequencies, aliases, block checks (M43 VHF) | **Done**: `codeplug/`. Every bench mode decodes to its known frequency; see docs/CODEPLUG.md |
| Channel spacing per mode (12.5 vs 25 kHz) | **Done** (`mrss narrow`/`wide`); RSS 3.2 opens the edited archive and shows the change |
| Add, delete and copy modes; show an alias or the mode number (`mrss add`, `delete`, `copy`, `display`) | **Done**, in the UI too: 9 archives RSS 3.2 saved after Add, Delete, Copy and Display Type (with and without Talkaround) are reproduced byte for byte |
| Retune modes, rename and pick aliases (`mrss set`, `mrss alias`) | **Done**. The encoder reproduces every bench record byte for byte, and RSS 3.2 shows archives retuned by mrss with the frequencies set |
| Browser UI (`mrss ui`), laid out like RSS's Mode screen | **Done** for adding, deleting and copying modes, alias, spacing, RX/TX frequency and squelch, per-mode options, the Scan screen, the whole Radio Wide screen (with RSS's rules), and reading and writing the radio (port picker; backup read, same-radio check, list of changes to confirm, read-back). Saves new files and never overwrites. `mrss ui -sim ARCHIVE` adds a simulated radio to try it without one |
| Squelch (CSQ, TPL, DPL, INV.DPL, RX and TX) and per-mode options (TX inhibit / busy lockout, X-Pand, power, Local/Distance) (`mrss squelch`, `mrss options`) | **Done**, in the UI too: 20 archives RSS 3.2 saved, one setting changed in each, are reproduced byte for byte. Signalling and phone systems need an option board and are not done |
| Radio Wide (F2): option buttons, scan button, mute type, start-up power, time-out timer, rekey, handset, display colour, channels, power-up mode, option board (`mrss radiowide`, `mrss tot`) | **Done**, Talkaround included (mrss builds and maintains its table as RSS does): 26 archives RSS 3.2 saved, one field changed in each, are reproduced byte for byte, as are a retune and a removal with Talkaround on |
| External Accessories (F4): unsquelched flat RX audio, TX flat audio, power-up delay, the six accessory pins (`mrss accessories`) | **Done**, in the UI too (Accessories tab): 34 RSS 3.2 saves, every pin setting and every type preset, reproduced byte for byte |
| Phone List (F7): up to 9 numbers to dial, and what the display shows for each (`mrss phones`) | **Done**, in the UI too (Phone list tab): 14 RSS 3.2 saves reproduced byte for byte. Dialling needs a DTMF/Phone signalling system (option board) |
| Signalling (F6): DTMF/PHONE systems (access/deaccess codes, sidetone, tone timing) and each mode's Phone Sys (`mrss signalling`, `mrss phonesys`) | **Done**, in the UI too (Signalling tab, Phone Sys on each mode): 12 RSS 3.2 saves reproduced byte for byte. Like RSS, edits the systems a codeplug has and cannot add one; DCII and Generic need an option board |
| Scan (F8): scan list, talkback, tones, hang time, single/dual priority (`mrss scan`) | **Done**, in the UI too (Scan tab): 19 archives RSS 3.2 saved, one setting changed in each, are reproduced byte for byte |
| Read a radio (`mrss read PORT OUT`) | **Done** on Linux and Windows (COM27, 2026-12-19). Saves an archive RSS opens, byte-identical to RSS's read; see docs/PROTOCOL.md |
| Write a radio (`mrss write PORT ARCHIVE`) | **Done** on Linux and Windows. Reads and saves the radio first, refuses another radio's archive, shows the changes and asks, writes 0x3A–0x27F as RSS does, reads back and compares. Tested 2026-12-19: time-out timer 15 → 60 → 15 s, radio identical to RSS's own write after |

## Speed: mrss against RSS

Same radio, same Belkin cable, 2026-12-19.

| | RSS 3.2 (Windows 98 in 86Box) | mrss, Linux | mrss, Windows (native COM port) |
|---|---|---|---|
| Read the radio | 41 s | **5.6 s** (3 s of it transferring) | **5.5 s** |
| Write the radio | 186 s: 41 s "Verifying radio", then 140 s writing. No read-back | **17.6 s**, including a full backup read before and a read-back after | **15.4 s**, the same steps |

RSS was timed from its serial traffic, captured with strace on 86Box: its
first frame to its last, not counting time in menus. mrss was timed with
`time` on the whole command, from opening the port to closing it. Both
speak the same protocol at 9600 baud. In the trace RSS switches the port
back to 1200 baud between reads, and takes about 4 s per 16-byte write
frame, which needs about 0.05 s on the wire (whether that is RSS or the
emulated Windows 98 is not known). mrss stays at 9600 and sends each frame
as soon as the radio acknowledges the last.

## Try it

    make build
    ./mrss info  MM-RADIO
    ./mrss show  MM-RADIO
    ./mrss narrow MM-RADIO MNARROW 11 12 13   # by number or alias
    ./mrss set MM-RADIO MRETUNE 6 151.82       # RX and TX; add a second MHz for split
    ./mrss alias MM-RADIO MRENAME 6 MURS1A
    ./mrss add MM-RADIO MADDED                 # a 14th mode, a copy of mode 1
    ./mrss display MADDED MNAMED 14 NEWCH      # give it a new alias
    ./mrss squelch MM-RADIO MTONE MURS1 tpl:100.0  # RX and TX; add a second for TX (dpl:023, inv:023, csq)
    ./mrss radiowide MM-RADIO MOPTS b=phone color=green tot=30
    ./mrss ui MM-RADIO                         # then open http://127.0.0.1:8225/
    ./mrss ui -sim MM-RADIO                    # the same, with a simulated radio to read and write

Name the files you save M plus up to 7 letters or digits, because RSS's
Read Archive dialog lists only those.

The loop: `mrss read PORT MNOW`; edit a copy (`mrss tot`, `mrss narrow`,
`mrss ui`...); `mrss write PORT MNEW`. RSS can still open every file
mrss saves, so you can check anything there first.

## Where the knowledge comes from

All of it comes from reading `1225RSS.DLL`, the C part of RSS; `1225.EXE`
is Visual Basic 4 and holds only the screens. Byte layouts are checked
against archives that RSS saved from real radios. None of Motorola's files
are in this repo, and none should be added: bring your own copy of RSS to
compare against.
