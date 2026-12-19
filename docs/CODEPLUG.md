# M1225 VHF codeplug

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
optional 0x5A block, aliases (0x5E), then the optional talkaround table.
The radio-wide area points at them with big-endian radio addresses
(codeplug offset + 0x2D80):

| Offset | What |
|---|---|
| 0x5C–0x5D | End of the used space (codeplug offset) |
| 0x5F–0x60 | Modes block (always 0x2DEC, i.e. 0x6C) |
| 0x61–0x62 | The 0x5A block, 0 when there is none |
| 0x63–0x66 | 0 in every archive so far |
| 0x67–0x68 | Alias block |
| 0x69–0x6A | Talkaround table, 0 when Talkaround is off |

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
| 0 | 0x40 + alias index | Matches in both bench radios |
| 1–3 | Receive synthesizer word: the LO, 44.85 MHz above the receive frequency | DLL decoder; all 30 bench modes decode to their known frequencies |
| 4–6 | Transmit synthesizer word | Same |
| 7–10 | Squelch: bytes 7–8 RX, 9–10 TX, big-endian; 0 = carrier squelch. TPL word = 496800/tone (RX), 165600/tone (TX) | TPL: two samples checked in RSS (103.5 both ways; TX 94.8). DPL not decoded |
| 11 | 0x80/0x81/0x83 | Not decoded |
| 12 | 0x40 seen on one split mode, 0x80 on narrow modes of one radio (perhaps X-Pand) | Not decoded |
| 13 | **0x08 = 12.5 kHz channel spacing** | Confirmed in RSS, see below |
| 14 | 0 | |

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

Bytes 0x13–0x6B sum to zero mod 256 in all 16 archives on hand; 0x6B is
the check byte. Edits here must fix it, as RSS does.

| Byte | Contents | How sure |
|---|---|---|
| 0x3E | Scan button: 0x00 Null/Opt Board Button, 0x85 Scan/NuisDel (with 0x49 bit 0x10: Scan/NuisDel/Prog) | Confirmed |
| 0x3F, 0x40, 0x41 | Option buttons A, B, C, one code each (below) | Confirmed |
| 0x42 | Flags: 0x01 24 channels (else 20), 0x04 Talkaround CSQ, 0x08 amber (else green), 0x10 start-up power Hi, 0x20 unmute AND/STD (else AND/OR), 0x40 TOT rekey delay, 0x80 power up in Monitor. 0x02 not seen to change | Confirmed |
| 0x43 | Time-out timer, seconds, 0–255 (RSS calls 300 out of range) | Confirmed in RSS 3.2: 60 → 15 changed only 0x43 (0x3C → 0x0F) and 0x6B |
| 0x46 | 0x20 handset enable; other bits kept | Confirmed |
| 0x49 | 0x10 scan button programs the scan list; 0x20 is set in MM-RADIO, meaning not known | Confirmed for 0x10 |
| 0x5A | Option board: 0x00 None, 0x01 Simple SelCall, 0x02 Simple Decoder Code, 0x13 Full Serial Interface; 0x40 MOOIS 2.0 (RSS then forces Full Serial: 0x53) | Confirmed |
| 0x5C–0x5D | End of the used part of the codeplug (0x01AD on the bench radio), moved past the talkaround table | Confirmed |
| 0x69–0x6A | Radio address of the talkaround table, 0 when there is none | Confirmed |

Option button codes: 0x00 Null/Opt Board Button, 0x04 Volume Set,
0x08 LCD BackLight, 0x09 Talkaround, 0x0A Local/Distance, 0x0C Phone
Repertoire, 0x12 Hi/Low Power, 0x83 Mon/VolSet. RSS refuses two buttons
with the same function (Null excepted), enables Start-up Power only when
a button is Hi/Low Power, and Talkaround CSQ only when one is Talkaround.

How these were found (2026-12-19): RSS 3.2 in the scratch VM, one field
changed from the bench radio's read per archive, 25 archives saved and
diffed. `MRSS_RSS_ARCHIVES=DIR go test ./codeplug` replays them: mrss,
given the settings RSS shows, writes the same codeplug from 0x13 to the
end in all 26, Talkaround included. Pick from the open list (Alt+Down, arrows, Enter):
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
Removing Talkaround undoes everything, leaving the codeplug as it was.
All three were checked against archives RSS 3.2 saved (MA2, MA2R, MA2X):
mrss produces the same bytes.
