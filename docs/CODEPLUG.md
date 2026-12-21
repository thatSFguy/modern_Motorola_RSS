# M1225 VHF codeplug

For the format alone, see [spec/M1225.md](spec/M1225.md); this file records
how each part was found and proven.

Other 1225 models (UHF M1225, P1225, R1225): see MODELS.md for how RSS
identifies them, their bands, and how their synthesizer words differ.

What this tool knows about the 640-byte codeplug of an M43… (VHF,
150–174 MHz) M1225. Each item says how it was established.

## Blocks

From 0x6C the codeplug is a run of blocks:

    [type][count][check][count × entry]

The bytes of a block, check included, sum to 0 mod 256. This held in
every archive on the bench (14 blocks of type 0x2F, the alias blocks).
There is no checksum over the whole codeplug: two saves that differ in
one alias differ only in that alias, its block's check, and the
archive's key and header checksum.

| Type | Entry | What |
|---|---|---|
| 0x2F | 15 bytes | Modes (channels), in the radio's mode order |
| 0x5A | 22 bytes | Not decoded |
| 0x5E | 8 bytes | Aliases, ASCII, space-padded |

### Layout: block addresses and the used end

Established from all 46 archives on the bench and 9 RSS 3.2 saves of the
Mode screen's Add, Delete, Copy and Display Type (see `TestModesMatchRSS`).

The blocks follow each other from 0x6C in this order: modes (0x2F), the
optional signalling systems (0x5A), the optional phone list (0x40), aliases (0x5E), then
the optional talkaround table.
The radio-wide area points at them with big-endian radio addresses
(codeplug offset + 0x2D80):

| Offset | What |
|---|---|
| 0x5C–0x5D | End of the used space (codeplug offset) |
| 0x5F–0x60 | Modes block (always 0x2DEC, i.e. 0x6C) |
| 0x61–0x62 | Signalling systems block (0x5A), 0 when there is none |
| 0x63–0x64 | Phone list block (0x40), 0 when there is none |
| 0x65–0x66 | 0 in every archive so far. RSS's table of blocks (below) gives it to a block of 21 bytes with no header: the size of the copyright text at 0x26B, which stays put and needs no address |
| 0x67–0x68 | Alias block |
| 0x69–0x6A | Talkaround table, 0 when Talkaround is off |

RSS's own table (1225RSS.DLL, 3:2748) has ten kinds of block, each with a
slot, a header size and an item size: the serial (0x00, 0x13 bytes), the
radio-wide area (0x13, 0x27), the part from 0x3A (0x32), modes (slot 0x5F,
15 an item, 16 on the R1225), signalling (0x61; 22 on the R1225), phones
(0x63, 10), aliases (0x67), one of 15 bytes also on slot 0x67, the 21-byte
one on 0x65, and talkaround (0x69, 3 an item).

**CHECKCHECKSUMS** (the DLL export, 3:39DE) is what RSS checks before it
trusts a codeplug: it adds up the used bytes from the start, block by block
in the order above, and each block must sum to zero where the table says it
ends. Nothing else: no check over the whole, none of the free space or the
copyright text. mrss checks the same sums. It is RSS's check, not the
radio's: what the radio itself checks at power-up can only be learnt from one.

Unused space up to the copyright text at 0x26B is 0xFF. Every change of
size moves what follows, updates these addresses and the used end, and
fills freed bytes with 0xFF; the header check at 0x6B is redone.

### Mode screen operations (as RSS 3.2 does them)

- **Add** appends a copy of mode 1's record that shows its mode number
  (byte 0 = the new mode's number). With Talkaround on, the table gets
  an entry too (a copy of mode 1's). Limited by Maximum channels (20/24).
- **Delete** removes the record (and its talkaround entry). The modes after
  it move up. Its alias leaves the table if no other mode shows it, and
  the modes' alias references above it drop by one; modes that show their
  number are renumbered.
- **Copy** overwrites the target's 15 bytes (and talkaround entry). The
  target's old alias stays in the table even if nothing shows it.
- **Display Type**: Default puts the mode number in byte 0. Moving a mode
  off an alias no other mode shows removes that alias, as Delete does. A
  new alias is appended to the table.

## Mode record (15 bytes)

| Byte | What | How known |
|---|---|---|
| 0 | 0x40 + alias index; or the mode number when the mode shows its number (RSS: Display Default) | Bench radios; RSS saves of Display Type |
| 1–3 | Receive synthesizer word: the LO, 44.85 MHz above the receive frequency | DLL decoder; all 30 bench modes decode to their known frequencies |
| 4–6 | Transmit synthesizer word | Same |
| 7–8 | RX squelch code, big-endian. TPL: round(496800 / tone). DPL: the code's octal value (754 → 0x01EC). 0 for CSQ | RSS saves, below |
| 9–10 | TX squelch code: TPL round(165600 / tone); DPL as RX | RSS saves |
| 11 | 0x80 power High, 0x40 X-Pand, 0x10 Local (clear: Distance), 0x08 set with RX TPL of 67.0–114.8, 179.9, 203.5, 206.5, 225.7, 229.1, 250.3 or 254.1 Hz, clear with the others (a save per tone on the R1225, 20 tones on the M1225; meaning unknown). Bits 0–2: the VCO code for the transmit frequency (MODELS.md) | RSS saves |
| 12 | Squelch types. RX: TPL 0x04, DPL 0x28, INV.DPL 0x0C. TX: TPL 0x01, DPL 0x02, INV.DPL 0x13. 0x80 TX inhibit on busy (RSS calls it Busy Channel LockOut when RX has TPL or DPL). 0x40: the receive frequency is within 15 kHz (12.5 kHz from 403 MHz up) of a harmonic of about 1.9874 MHz | RSS saves; 0x40 from the DLL (seg2:2ee0), and every bench mode agrees |
| 13 | **0x08 = 12.5 kHz channel spacing** | Confirmed in RSS, see below |
| 14 | 0 | |

### Squelch and options

Established on 2026-12-19 from 20 RSS 3.2 saves of mode 1, one setting
changed in each (RX and TX TPL at 67.0, 69.3 and 107.2 Hz; DPL 023, 043,
143 and 754; INV.DPL; TX inhibit; X-Pand; Local; Low power; combinations).
`TestModesMatchRSS` reproduces each byte for byte. The TPL list (42 tones,
with Motorola's codes) was read off RSS's Squelch Code list; the 84 DPL
codes are a table in 1225RSS.DLL. Power and Local/Distance are greyed in
RSS when an option button sets them; mrss refuses to change them then.
### Signalling systems (F6)

From RSS 3.2 saves on 2026-12-19 of MM-RADIO, which has one DTMF/PHONE
system (SG2–SG4, SG7, SGC–SGI, SGM: one field changed in each, all
reproduced byte for byte). RSS cannot add a system: on the bench radio,
which has none, F6 shows "No Signalling Systems Defined" and offers no Add,
even with a Phone option button set. DCII and Generic need an option board.
Block type 0x5A, slot 0x61, 22 bytes a system:

| Byte | What |
|---|---|
| 0 | The type. RSS's DLL makes 0x29 for DTMF/PHONE, 0x2B for QCII and 0x2D for Generic, and reads the rest of the record by it |
| 1 | 0 in MM-RADIO; no field changed it. The GM300's MDC-1200 system, whose bytes 2–5 have the same kind of settings, keeps its ACK pretime here |
| 2 | Pause duration, 16.5 ms units (MM-RADIO 0x79 = 1.9965 s) |
| 3 | Pretime, 16.5 ms units (0x1E = 0.495 s) |
| 5 | 0x40 sidetone, 0x20 short sidetone |
| 8–11 | Access code, up to 8 digits, packed as the phone list, 0xF padded |
| 12–15 | Deaccess code, the same |
| 16 | TX tone duration, 16.5 ms units (0x12 = 297 ms); 0 = continuous |
| 17 | TX tone interval, 16.5 ms units (0x04 = 66 ms) |
| 19 | 0x80 auto monitor, 0x10 do not override busy channel lockout |
| 4, 6–7, 18, 20–21 | 0 in MM-RADIO |

A mode's Phone Sys is byte 14 of its record: 0x40 for system 1, 0 for
none (SGM). The RX/TX "Signalling Sys" fields on the Mode screen are for
option-board systems and stay None.

### Phone List (F7)

From RSS 3.2 saves on 2026-12-19 (MPH3, MPA–MPF, MPN–MPN4, MPS, MPB2,
MP0, MPMAX, all reproduced byte for byte). A block of type 0x40 before the
aliases, slot 0x63 pointing at it, 10 bytes an entry, at most 9 entries:

| Byte | What |
|---|---|
| 0 | Display: 0x00+n shows "phone entry n", 0xC0+n the number, 0x40+a alias a of the table (from 0). n counts from 1; deleting an entry renumbers those after it |
| 1 | Number of digits, 1–16 |
| 2–9 | Digits, two a byte, high nibble first: 1–9, 0xA for 0, 0xB for *, 0xC for #; 0xF pads the last byte, 0xFF the rest |

RSS's Add makes 0123456789 shown as its entry number. Deleting the last
entry removes the block and zeroes the slot. RSS warns, on close and on
save, that the list does nothing without a Phone Repertoire option button
and a DTMF/Phone signalling system on the mode; it keeps the list anyway.

### External Accessories (F4)

From RSS 3.2 saves on 2026-12-19, one setting changed in each (ME1–ME7,
MX01–MX21, MY8–MY9 and MZ1–MZ3 reproduced byte for byte):

| Offset | What |
|---|---|
| 0x46 | 0x08 External Mic. Audio, 0x02 RX audio Unmuted/Flat (continuous discriminator audio on pin 11), 0x01 TX flat audio Post limiter (pin 5). 0x20 is the handset |
| 0x52 | Acc External 1 General I/O, 2 Remote, 3 Phone Patch, 8 Public Address; 0x80 once a pin is changed from the preset (Acc Custom). Choosing a type loads its preset into every pin and clears 0x80 |
| 0x53 | Power-up delay, 16.5 ms units, 0.1–4.2 s. RSS rewrites it from the shown value (2.5 s: 0x97 → 0x98) whenever focus passes through the field |
| 0x54 | Pin 6 (input) |
| 0x55 | Pin 9 (input) |
| 0x56 | Pin 8 (input or output) |
| 0x57 | Pin 12 (input or output) |
| 0x58 | Pin 14 (input or output); RSS's Remote preset sets 0x22 here (I/O Hook, debounce) |
| 0x59 | Pin 4 (output) |

A pin byte: 0x80 output, 0x40 active high, 0x20 debounce (inputs), low
bits the function's place in its list. Outputs: Null, External Alarm,
PL/DPL - CSQ Detect, CSQ Detect. Inputs: Null, External PTT, I/O Hook,
Rx Audio Mute, Public Address. The bench radio is General I/O with every
pin Null (pin 4 active high, pin 8 an output).

Presets (pins 4, 6, 8, 9, 12, 14): General I/O c0 00 80 00 00 00; Remote
c0 00 80 00 00 22 (pin 14 I/O Hook, debounce); Phone Patch c0 00 82 00 00
83 (pin 8 PL/DPL - CSQ Detect, pin 14 CSQ Detect output); Public Address
c0 00 00 00 00 24 (pin 8 input, pin 14 Public Address, debounce).

### Scan screen (F8)

Established on 2026-12-19 from 19 RSS 3.2 saves, one setting changed in
each; `TestModesMatchRSS` reproduces every one. RSS opens the screen only
when the Scan button is Scan/NuisDel(/Prog), but the bytes are there in
every codeplug. RSS's rules, which mrss follows:

- Times are kept in 16.5 ms steps; RSS shows them to three decimals
  (61 = 1.007 s). Hang time 0.1–4.191 s, sampling rate 0.6–4.191 s.
- Turning priority on sets the sampling rate to 0x37 (0.908 s) and the
  priority channel to mode 1; turning it off sets both bytes to 0xFF.
- Each time a priority channel is chosen, RSS takes it off the scan list
  (and never puts it back).
- RSS will not save Dual Priority with fewer than two modes in the list.

### Synthesizer word

Decoded in 1225RSS.DLL at seg2:2868, with the arithmetic at seg2:29b0.
FFFFFF means unset.

    bits 23–22 r   reference divider: 16.8 MHz / 7 (r=0), / 8 (r=2), / 7.5506 (r=1,3)
    bits 21–20 s   step: 6.25, 5, 3.75, 2.5 kHz
    bit  19    m   prescaler P: 4 when set, 8 when clear
    bits 18–9  N   fractional numerator
    bits  8–5  B
    bits  4–0  A

    ref = 16.8 MHz / divider
    f   = ref × (N / (ref/step) + 16 − B + (33 − A)·P − 6)

The 16.8 MHz reference and the prescaler mapping are not read from the
DLL. They are the only choice that decodes every bench mode exactly.

### Channel spacing

RSS's mode report has a per-mode SPACING column (20/25/30 kHz or 12.5 kHz).
Byte 13 bit 0x08 is that setting. **Confirmed in RSS 3.2 on 2026-12-18.**
`mrss narrow` set the bit on modes 11, 12 and 13 of a bench archive, and
RSS opened the result ("Archive Successful"). Its Mode screen shows 12.5kHz
on exactly those three modes and 20/25/30kHz on the other ten, and every
frequency and alias matches `mrss show`.

## Radio-wide area (0x13–0x6B)

Two areas, each summing to zero mod 256: 0x13–0x39 with its check byte at
0x39, and 0x3A–0x6B with its check byte at 0x6B. The serial number area
0x00–0x12 is a third, checked at 0x12. All three hold in all 429 archives on
hand (2026-12-21), and mrss refuses a codeplug where one does not. Every
setting mrss edits is in 0x3A–0x6B, so edits fix 0x6B only, as RSS does.

| Byte | Contents | How sure |
|---|---|---|
| 0x3E | Scan button: 0x00 Null/Opt Board Button, 0x85 Scan/NuisDel (with 0x49 bit 0x10: Scan/NuisDel/Prog) | Confirmed |
| 0x3F, 0x40, 0x41 | Option buttons A, B, C, one code each (below) | Confirmed |
| 0x42 | Flags: 0x01 24 channels (else 20), 0x04 Talkaround CSQ, 0x08 amber (else green), 0x10 start-up power Hi, 0x20 unmute AND/STD (else AND/OR), 0x40 TOT rekey delay, 0x80 power up in Monitor. 0x02 not seen to change | Confirmed |
| 0x43 | Time-out timer, seconds, 0–255 (RSS calls 300 out of range) | Confirmed in RSS 3.2: 60 → 15 changed only 0x43 (0x3C → 0x0F) and 0x6B |
| 0x46 | 0x20 handset enable; other bits kept | Confirmed |
| 0x47 | Scan: priority sampling rate, 16.5 ms units (0.6–4.191 s); 0xFF with no priority | Confirmed |
| 0x48 | Scan: hang time, 16.5 ms units (0.1–4.191 s) | Confirmed |
| 0x49 | 0x10 scan button programs the scan list. Scan screen: 0x80 dual priority, 0x40 single priority, 0x20 scan talkback, 0x08 priority channel tone, 0x02 active channel tone | Confirmed |
| 0x4C–0x4D | Scan list, big-endian: bit n−1 for mode n (modes 1–16) | Confirmed |
| 0x4F | Scan: priority one channel (mode number); 0xFF with no priority | Confirmed |
| 0x5A | Option board: 0x00 None, 0x01 Simple SelCall, 0x02 Simple Decoder Code, 0x13 Full Serial Interface; 0x40 MOOIS 2.0 (RSS then forces Full Serial: 0x53) | Confirmed |
| 0x5C–0x5D | End of the used part of the codeplug (0x01AD on the bench radio), moved past the talkaround table | Confirmed |
| 0x69–0x6A | Radio address of the talkaround table, 0 when there is none | Confirmed |

Option button codes: 0x00 Null/Opt Board Button, 0x04 Volume Set,
0x08 LCD BackLight, 0x09 Talkaround, 0x0A Local/Distance, 0x0C Phone
Repertoire, 0x12 Hi/Low Power, 0x83 Mon/VolSet. RSS refuses two buttons
with the same function (Null excepted), enables Start-up Power only when
a button is Hi/Low Power, and Talkaround CSQ only when one is Talkaround.

How these were found (2026-12-19): RSS 3.2 in the scratch VM, one field
changed from the bench radio's read per archive, then saved and diffed.
`MRSS_RSS_ARCHIVES=DIR go test ./codeplug` replays such saves: mrss, given
the settings RSS shows, writes the same codeplug from 0x13 to the end. Most
of the first saves were lost, and were made again on 2026-12-21 with
tools/rssvm/batch_m1225.py; a save that is missing fails the test. Pick from the open list (Alt+Down, arrows, Enter):
RSS does not store a value changed in a closed combo from the keyboard.

Talkaround. Giving a button Talkaround makes RSS add a table where the
used part of the codeplug ends (0x5C–0x5D; 0x1AD on the bench radio): for
each mode, the TX synthesizer word for its RX frequency (talkaround
transmits on the receive frequency), then one byte that makes the table
sum to zero, 3 × modes + 1 bytes in all. 0x5C–0x5D move past the table,
0x69–0x6A hold its radio address (0x2F2D = 0x2D80 + 0x1AD), Talkaround
CSQ is checked, and bits 0–2 of byte 13 of every mode record get the VCO
code for its RX frequency (0 below 150 MHz). Retuning a mode with
Talkaround on rewrites its entry, the table check and those bits.
Removing Talkaround removes the table and its address, but leaves the VCO
codes in byte 13 of every mode; a later retune does not touch them. All of
this was checked against archives RSS 3.2 saved (MA2, MA2R, MA2N and its
variants, MA2F): mrss produces the same bytes.

Until 2026-12-21 this said that removing it restored the codeplug, from one
save (the first MA2X) that is lost. Five new ones, by different routes, all
keep the VCO codes, so mrss now does too. RSS also applies each choice
arrowed past in the open button list: MA3 only passed Talkaround, and has the
codes.
