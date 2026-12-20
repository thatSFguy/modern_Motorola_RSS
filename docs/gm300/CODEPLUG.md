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

From 0x200 the codeplug looks like a chain of records, each starting with
its length. Only the first is confirmed so far.

### Mode 1 record: 0x200-0x22e (47 bytes)

| Offset | What | |
|---|---|---|
| +0x00 | Record length, 0x2f | INFERRED (it also checks out as the checksum span) |
| +0x01 | 0x01: the mode number? | INFERRED |
| +0x02 | Checksum: the record's 47 bytes sum to 0 mod 256 | CONFIRMED (every save) |
| +0x04-05 | Rx frequency word, big-endian (below) | CONFIRMED, 16 frequencies |
| +0x06-07 | Tx frequency word, same encoding | CONFIRMED, 6 frequencies |
| +0x08-09 | Rx squelch code word, big-endian; TPL: round(486000 / Hz); 0 for CSQ and for a DPL with no code | CONFIRMED, 7 tones (97.4-192.8 Hz); formula INFERRED |
| +0x0a-0b | Tx squelch code word; TPL: round(243000 / Hz) | CONFIRMED, same tones |
| +0x0c | Squelch flags: bit 0 Tx coded, bit 2 Rx coded (0x35 TPL/TPL, 0x34 Tx CSQ, 0x30 both CSQ) | CONFIRMED |
| +0x0d | Options: 0x04 Busy Channel Lockout on, 0x01 Local (vs DX). Bit 0x08 set by RSS for Rx TPL 179.9 and 97.4 Hz but not 192.8, 186.2, 173.8, 162.2, 136.5: meaning unknown | CONFIRMED |
| +0x0f | Time-out timer, seconds (0 = off?) | CONFIRMED (60, 30, 0) |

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

`gm300/mode.go` decodes and sets the confirmed fields. `MRSS_GM300_ORACLE=
archives/gm300-oracle go test ./gm300` applies each change to RSS's base
save and must match the file RSS saved, byte for byte (key aside).

## Elsewhere

- 0x12-0x87: a block whose bytes sum to 0 in every file; holds what look
  like per-radio tables. Untouched by every Mode-screen change.
