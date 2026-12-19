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
| 0x43 | Time-out timer, seconds | Confirmed in RSS 3.2: 60 → 15 changed only 0x43 (0x3C → 0x0F) and 0x6B |
