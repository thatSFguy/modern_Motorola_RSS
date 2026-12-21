# Modern Motorola RSS

> [!IMPORTANT]
> **Back up the original codeplug first.** Before you change anything, read
> the radio and keep that file somewhere safe, on another disk too. It is the
> way back if a write goes wrong. Never edit or overwrite it.
>
> **Found a problem, or have a codeplug to share?**
> [Open an issue](https://github.com/thatSFguy/modern_Motorola_RSS/issues/new/choose):
> there is one form for problems and one for sending a codeplug for analysis.
> With a problem, please attach the codeplug if you have one. It holds the
> radio's serial number and channels, and others can download it from the
> issue, so do not send one that is private.

**mrss** reads, edits and writes the Motorola **Radius M1225** VHF mobile
radio, from a browser page on Windows, macOS or Linux. It replaces
Motorola's Radius 1225 Series Radio Service Software (RSS 3.2, 2000), a
16-bit Windows program that today only runs in a Windows 98 virtual machine.

- **One file, no installer.** Download, run, and the page opens in your browser.
- **Fast.** A read takes about 5 seconds and a write about 16, where RSS takes 41 and 186.
- **Safe by default.** Every write first reads the radio and saves a backup,
  refuses another radio's file, lists exactly what will change and asks,
  then reads the radio back to check.
- **Compatible with RSS.** It opens and saves RSS's own archive files, so
  the two can be used side by side.
- **Explains itself.** Every control has an ⓘ that says what it does.

![The Channels tab: the radio's modes on the left, the selected mode's settings on the right](docs/img/channels.png)

## Radios and the software that programs them

Each supported radio has a [specification](docs/spec/README.md): its models and
limits, its file and codeplug byte by byte, and what is still unknown.

Each Motorola radio family has its own programming software (RSS, later
CPS); mrss takes that software's place one family at a time.

| Radios | Motorola software | Runs on | mrss |
|---|---|---|---|
| Radius **M1225** mobile, VHF (M43…) | Radius 1225 Series RSS (HVN9054): v3.1, v3.2, v4.0 (2005) | v3.2: Windows 98 (a VM); v4.0: Windows 3.1, 95, XP | **Supported** |
| Radius M1225, other bands (M33…, M34…, M44…: low band, UHF) and the 4-channel E models | Radius 1225 Series RSS (the same) | as above | **Files: supported**, proven against RSS's saves. Radio read and write wait for a radio to test with |
| Radius **P1225** portable, **R1225** repeater | Radius 1225 Series RSS (the same) | as above | Files edited, proven against RSS saves. P1225: Battery Options, VOX, battery saver, Scan channels, its Radio Wide; not its Scan screen yet. R1225: two-digit aliases, per-mode timers, its Radio Wide (operation mode, hang time…) and CWID; not its accessories or signalling yet. Radio read/write on both waits on a radio. See docs/MODELS.md |
| Radius M1225LS, P1225LS (LTR trunking) | Radius 1225*LS RSS: v1.2 (1999) to v3.0 (2005) | Windows 3.1, 95, XP | Not planned |
| Radius **GM300**, **M10**, **M120**, **M130** mobiles, **GR300** repeater | Radius GM300 RSS (1994) | MS-DOS (a DOS VM) | Archive files only: the browser UI, `mrss show` and the editing commands (modes, signalling, scan, radio wide, accessories, call list), each proven against RSS's own saves (docs/gm300/CODEPLUG.md). Reading and writing the radio is not possible yet (the protocol is worked out but untried, docs/gm300/PROTOCOL.md): it needs a tester with a radio |
| **CDM750**, **CDM1250**, **CDM1550** mobiles (export names PRO3100/5100/7100), HT750/1250/1550 portables, EX500/EX600 | Professional Radio CPS (HVN9025): R01.00 (1998) to R06.12.09 (2016, the last) | Windows (32-bit; R06.12.05 also 64-bit) | Not started |
| CP150/CP200, CM200/CM300, PR400/PM400 | Commercial Series CPS (RVN4191) | Windows | Not planned |

Other Motorola radios (MaxTrac, GP300, Spectra, MOTOTRBO…) use other
software and are not planned yet; ask if you have one. Sources:
repeater-builder.com's Motorola RSS master list (2012) and CDM pages, and,
for the GM300 family, the RSS program's own text. Tuning and alignment stay
in Motorola's software for every family.

## Quickstart

### 1. What you need

- A Radius M1225 VHF mobile (model number on the label starts with M43).
- A programming cable to the radio's front microphone jack, and a USB-serial
  adapter. Either a **RIB-less cable** (one with the level converter built in,
  as most current Motorola multi-cables are), or the old **RIB box**, its
  power supply and an RS-232 cable. If the adapter needs a driver (Prolific,
  FTDI, Belkin…), install it first: get it from the chip maker's site or
  Windows Update, not a download site.
- The radio powered on, with the cable plugged in.

### 2. Download mrss

From this repo's [Releases](../../releases/latest) page, take the file for
your computer (the repo is private: you need to have been invited to see it):

| Computer | File | Then |
|---|---|---|
| Windows (most PCs) | `mrss-windows-x64.zip` | Unzip, double-click `mrss.exe`. If Windows SmartScreen says it doesn't know the app, choose **More info → Run anyway** (mrss is not code-signed) |
| Mac with Apple silicon (M1 and later) | `mrss-macos-apple-silicon.tar.gz` | See below |
| Intel Mac | `mrss-macos-intel.tar.gz` | See below |
| Linux PC | `mrss-linux-x64.tar.gz` | See below |
| Raspberry Pi | `mrss-linux-arm64.tar.gz` (64-bit OS) or `mrss-linux-armv6.tar.gz` (32-bit, Pi Zero) | See below |

On macOS and Linux, in a terminal, in the folder you downloaded to:

    tar xzf mrss-*.tar.gz
    xattr -d com.apple.quarantine mrss    # macOS only: allow an unsigned download
    sudo usermod -aG dialout $USER        # Linux only, once: then log out and in
    ./mrss

mrss keeps its files (reads, backups, saved edits) in the folder it is run
from, so give it a folder of its own.

### 3. Read the radio

The page opens at <http://127.0.0.1:8225/>. If it doesn't, open that
address yourself. Pick the cable's **Port** (COM3 on Windows,
/dev/ttyUSB0 on Linux, /dev/cu.usbserial… on a Mac; ↻ looks again after
plugging in), then press **Read radio**.

The read is saved as a file named `MR` plus the time (for example
`MR165320`). **Keep the first one: it is your backup** of the radio as it was.

### 4. Make changes

Use the tabs: **Channels** (frequencies, names, bandwidth, squelch tones,
per-channel options), **Radio wide** (buttons, time-out timer, display),
**Accessories** (the rear connector), **Phone list**, **Signalling** and
**Scan**. Press **Apply** on a form to keep its changes; a dot on the tab
shows it has changes not yet written. Not sure what a control does? Press
its ⓘ.

![An info popup explaining channel spacing](docs/img/info.png)

**Save** keeps the edits as a file without touching the radio;
**Undo all changes** goes back to what was read.

### 5. Write to the radio

Press **Write to radio…**. mrss reads the radio again and saves that as a
backup (`MB…`), checks it is the same radio, and shows the list of changes:

![The write dialog, listing the one change: time-out timer 60 s to 15 s](docs/img/write-confirm.png)

Press **Write to radio** to go ahead. Don't unplug the cable or turn the
radio off during the write (about 20 seconds). mrss then reads the radio
back and compares:

![Written and read back: the radio matches](docs/img/write-done.png)

If anything ever goes wrong, open the backup with **Open archive…** and
write it back.

### Try it without a radio

`mrss ui -sim FILE` opens an archive with a simulated radio on the port
list, so the whole read and write flow can be tried at a desk.

### Programming from a Raspberry Pi

On a Pi with no screen, start mrss there and reach it through an SSH tunnel
from your PC (mrss only answers on the Pi's own address, on purpose):

    ssh -L 8225:127.0.0.1:8225 pi@yourpi.local
    mkdir -p ~/radio && cd ~/radio && mrss ui -open=false

then open <http://127.0.0.1:8225/> on the PC. On a Plexport node, stop
Plexport first so the two don't share the radio; its QUICKSTART has the steps.

### Building from source

With Go installed (standard library only, no other downloads):

    git clone https://github.com/thatSFguy/modern_Motorola_RSS
    cd modern_Motorola_RSS && make build && ./mrss

## The screens

| | |
|---|---|
| ![Radio wide tab](docs/img/wide.png) **Radio wide**: option buttons, time-out timer, display colour, power-up mode | ![Accessories tab](docs/img/accessories.png) **Accessories**: the rear connector's audio and programmable pins |
| ![Scan tab](docs/img/scan.png) **Scan**: scan list, talkback, hang time, priority | ![Channels tab](docs/img/channels.png) **Channels**: add, copy and delete modes; frequency, spacing, squelch |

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
| Radio Wide (F2): option buttons, scan button, mute type, start-up power, time-out timer, rekey, handset, display colour, channels, power-up mode, option board (`mrss radiowide`, `mrss tot`) | **Done**, Talkaround included (mrss builds and maintains its table as RSS does): 27 archives RSS 3.2 saved, one field changed in each, are reproduced byte for byte, as are retunes and removals with Talkaround on |
| External Accessories (F4): unsquelched flat RX audio, TX flat audio, power-up delay, the six accessory pins (`mrss accessories`) | **Done**, in the UI too (Accessories tab): 34 RSS 3.2 saves, every pin setting and every type preset, reproduced byte for byte |
| Phone List (F7): up to 9 numbers to dial, and what the display shows for each (`mrss phones`) | **Done**, in the UI too (Phone list tab): 14 RSS 3.2 saves reproduced byte for byte. Dialling needs a DTMF/Phone signalling system (option board) |
| Signalling (F6): DTMF/PHONE systems (access/deaccess codes, sidetone, tone timing) and each mode's Phone Sys (`mrss signalling`, `mrss phonesys`) | **Done**, in the UI too (Signalling tab, Phone Sys on each mode): 12 RSS 3.2 saves reproduced byte for byte. Like RSS, edits the systems a codeplug has and cannot add one; DCII and Generic need an option board |
| Scan (F8): scan list, talkback, tones, hang time, single/dual priority (`mrss scan`) | **Done**, in the UI too (Scan tab): 19 archives RSS 3.2 saved, one setting changed in each, are reproduced byte for byte |
| Runs on | Windows, Linux (also a Raspberry Pi) and macOS: one file, no installer. Read and write tested on Windows and Linux; the macOS build is new and not yet tried with a radio |
| Read a radio (`mrss read PORT OUT`) | **Done** on Linux and Windows (COM27, 2026-12-19). Saves an archive RSS opens, byte-identical to RSS's read; see docs/PROTOCOL.md |
| Write a radio (`mrss write PORT ARCHIVE`) | **Done** on Linux and Windows. Reads and saves the radio first, refuses another radio's archive, shows the changes and asks, writes 0x3A–0x27F as RSS does, reads back and compares. Tested 2026-12-19: time-out timer 15 → 60 → 15 s, radio identical to RSS's own write after |

**Checked on a real radio** (an M43DGC90J2AA on the bench): reading,
writing the time-out timer (15 → 60 → 15 s, identical to RSS's own write
after), and the External Accessories settings, written from the UI.
Everything else is proven against files saved by RSS 3.2, not yet by
writing it to a radio: a new mode, squelch tones and the scan list are the
next to try. **Not covered on purpose:** tuning and alignment (keep those in
RSS: a mistake takes the radio off frequency). **Not possible yet:** option
board features (DCII, Generic signalling, adding phone systems), as no board
was available to decode them.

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

## Command line

Every screen can also be edited from the command line, for scripts
(`mrss help` lists the commands):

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

## No Motorola software here

mrss is an independent program. This repo and its downloads contain no
Motorola software, code or manuals, and none can be supplied: please don't
ask for RSS or attach it to an issue. mrss does not need it to run.

This project is not affiliated with or endorsed by Motorola. Motorola, Radius
and the radio names are trademarks of their owners, and RSS is Motorola's
copyrighted software. They are named here only to say what mrss works with.
