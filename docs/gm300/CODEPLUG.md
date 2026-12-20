# GM300 codeplug (plain archive image)

Offsets are into the plain 2560-byte image (docs/gm300/ARCHIVE.md). Model
on the bench: one UHF GM300 (M04 prefix, 450-470 MHz) from the sample
archives shipped with the RSS. Marks: **CONFIRMED** (seen moving in RSS
R05.00.00 saves, one change per save: archives/gm300-oracle, log.jsonl),
**INFERRED**.

How the saves were made: tools/gm300vm (FreeDOS under QEMU, the RSS on a
virtual FAT drive, screens read as text from VGA memory). RSS saves the same
codeplug identically except for the random key byte (CONFIRMED, two saves).

## Records

From 0x200 the codeplug is a chain of records, each with a checksum at +2
that makes the record's bytes sum to 0 (CONFIRMED for the first: RSS
rejects a file whose other records were changed without their own
checksum, "Error Number 58 ... Radio Code Plug Error"). Spans, from the
zero sums in both samples (INFERRED except A):

| Record | Span (base sample) | Bytes 0-1 | Notes |
|---|---|---|---|
| A | 0x200-0x214 (21 bytes) | 2f 01 | Mode 1 (CONFIRMED) |
| B | 0x215-0x22e | 5a 01 | ? (every byte from 0x215 refused when only A's checksum was fixed) |
| C | 0x22f-0x23b | 10 43 | Radio-wide scan options; checksum moved at 0x23b, its last byte |
| D | 0x23c-0x256 | 30 02 | Call list: two 12-byte entries (IDs 2222, 3333); missing in the other sample |
| E | 0x257-0x26c | 50 06 | Accessory connector; identical in both samples |

The checksum is not always at +2: the byte RSS adjusted was 0x23b in C
and 0x243 in D (one change per save, CONFIRMED). Take the compensating
byte from a save before writing an encoder for a record.

After the last record: 0xff in the samples (RSS fills it with its own
copyright text when it saves; meaningless).

### Mode 1 record (A): 0x200-0x214

| Offset | What | |
|---|---|---|
| +0x00 | 0x2f: not a length; changing it is not yet tried | |
| +0x01 | 0x01: the mode number? | INFERRED |
| +0x02 | Checksum: the record's 21 bytes sum to 0 mod 256 | CONFIRMED (every save) |
| +0x03 | Name: the number shown as the mode's name, decimal | CONFIRMED (reverse mapping) |
| +0x04-05 | Rx frequency word, big-endian (below) | CONFIRMED, 16 frequencies |
| +0x06-07 | Tx frequency word, same encoding | CONFIRMED, 6 frequencies |
| +0x08-09 | Rx squelch code word, big-endian; TPL: round(486000 / Hz); 0 for CSQ and for a DPL with no code | CONFIRMED, 7 tones (97.4-192.8 Hz); formula INFERRED |
| +0x0a-0b | Tx squelch code word; TPL: round(243000 / Hz) | CONFIRMED, same tones |
| +0x0c | Squelch flags: bit 0 Tx coded, bit 2 Rx coded (0x35 TPL/TPL, 0x34 Tx CSQ, 0x30 both CSQ) | CONFIRMED |
| +0x0d | Options: 0x04 Busy Channel Lockout on, 0x01 Local (vs DX). Bit 0x08 set by RSS for Rx TPL 179.9 and 97.4 Hz but not 192.8, 186.2, 173.8, 162.2, 136.5: meaning unknown. The 1225 RSS sets its byte 11 bit 0x08 for exactly these tones, from a save of every tone (docs/CODEPLUG.md), so the GM300 likely uses the same table (INFERRED) | CONFIRMED |
| +0x0f | Time-out timer, seconds (0 = off?) | CONFIRMED (60, 30, 0) |
| +0x10 | Rx Signalling System number (1 = the one system defined; others show 00/NONE) | CONFIRMED (reverse mapping) |
| +0x11 | Tx Signalling System number, the same | CONFIRMED (reverse mapping) |
| +0x12-14 | not shown on the Mode screen (0 in both samples) | |

Squelch types cycle TPL, CSQ, INV.DPL, DPL with the arrow keys. Changing
Rx Squelch Type changes Tx Squelch Type to match: an RSS rule (CONFIRMED).
Choosing DPL or INV.DPL leaves the code Blank, which saves exactly like CSQ;
DPL code words and flags still need a save with a code set.

RSS ran out of DOS memory after about 40 get/save cycles in one session
("You Do Not Have Enough Memory"): restart it every 20 or so.

### Frequency word (CONFIRMED for this model, 450-470 MHz)

- On a 5 kHz step: word = f_kHz / 5 - 80518. RSS uses this whenever the
  frequency is on the 5 kHz grid, even when it is on the 6.25 kHz grid too
  (462.550).
- Otherwise, on a 6.25 kHz step: word = 0x8000 | (f_kHz / 6.25 - 64389).

Examples: 465.275 = 0x30f9, 462.5625 = 0xa595, 450.000 = 0x250a,
470.000 = 0x34aa. The offsets may differ per band or model: unchecked.

### Open question: 6.25 kHz frequencies and byte +0x0c

Setting Rx to 465.2625 or 465.2875 (Tx 465.275) also changed +0x0c from
0x35 to 0x65 (bits 4 and 6). Rx 462.5625, 462.5875 and 467.5625, and Tx on
6.25 kHz steps, did not. Until the rule is known, mrss refuses
frequencies that are only on the 6.25 kHz step.

## Code

`gm300/mode.go` decodes and sets the confirmed fields.
`MRSS_GM300_ORACLE=$PWD/archives/gm300-oracle go test ./gm300` applies each
change to RSS's base save and must match the file RSS saved, byte for byte
(key aside). `mode_unit_test.go` runs without the saves, on a synthetic
mode built as RSS stores one.

### Other screens (one change per save, CONFIRMED moves; meaning INFERRED)

| Screen, change | Bytes moved (base > saved) | Checksum byte |
|---|---|---|
| Radio Wide: TOT Rekey Off > 6.0 s | 0x67 e0>e1 (low bits: rekey step) | 0x76 |
| Radio Wide: Forced Monitor Off > On | 0x66 00>6a, 0x67 e0>e2 (bit 1) | 0x76 |
| Radio Wide: Handset N > Y | 0x64 00>80 (bit 7) | 0x76 |
| Scan: Hang Time 2.5 > next | 0x230 43>00 | 0x23b |
| Scan: Talk Back Y > N | 0x234 10>11 (bit 0) | 0x23b |
| Scan: Priority 2 Mode Off > next | 0x233 ff>00 | 0x23b |
| Call List entry 1: Strip PL N > Y | 0x23e 45>05 (bit 6) | 0x243 |
| Call List entry 1: Acknowledge Y > N | 0x23e 45>c7, 0x245 83>81 | 0x243 |
| Accessory: pin 4 debounce No > Yes | 0x25f 00>80 (bit 7), 0x260 59>19, 0x26b c0>80 | 0x260 or 0x26b: unclear |

The Radio Wide screen also shows the model's band (UHF 438.0-470.0 MHz),
power (10 W), squelch (Coded) and mode count; where they live is not known.

## Elsewhere

- 0x12-0x87: the radio-wide block (options above), checksum 0x76. It also
  holds what look like per-radio tables (0x30-0x55, alignment?): mrss must
  carry those through untouched.
