# GM300 codeplug (plain archive image)

The format alone: [../spec/GM300.md](../spec/GM300.md). This file records how
it was found and proven.

Offsets are into the plain 2560-byte image (docs/gm300/ARCHIVE.md). Model
on the bench: one UHF GM300 (M04 prefix, 450-470 MHz) from the sample
archives shipped with the RSS. Marks: **CONFIRMED** (seen moving in RSS
R05.00.00 saves, one change per save: archives/gm300-oracle, log.jsonl),
**INFERRED**.

How the saves were made: tools/gm300vm (FreeDOS under QEMU, the RSS on a
virtual FAT drive, screens read as text from VGA memory). RSS saves the same
codeplug identically except for the random key byte (CONFIRMED, two saves).

## Blocks (CONFIRMED)

The same scheme as the 1225 family (docs/CODEPLUG.md). A table of
big-endian addresses at 0x6a says where each block is: address 0x7800 is
image offset 0x200, and 0 means the radio has no such block. Every block
sums to 0 mod 256, in both sample archives and every save.

| Address at | Block | Type | Length | Check byte |
|---|---|---|---|---|
| 0x6a | Modes | 2f | 3 + 18 per mode (one mode seen) | +2 |
| 0x6c | Signalling systems (MDC-1200 seen; fields not decoded) | 5a | 26 with one system | +2 |
| 0x6e | Scan options | 10 | 13 | last byte (+0x0c) |
| 0x70 | 0 in every archive seen | | | |
| 0x72 | Call list | 30 | 3 + 12 per entry | +2 |
| 0x74 | Accessory connector | 50 | 22 | +9 |

Byte +1 of the mode, signalling and call list blocks is the entry count.
0x76 is the check byte of 0x12-0x76, so a moved block changes it too.

When a block grows or shrinks, RSS moves everything after it, addresses
included. After the last block: 0xff in the samples (RSS fills part of it
with its own copyright text when it saves; meaningless, and moved with the
rest).

### Mode 1 record (A): 0x200-0x214

| Offset | What | |
|---|---|---|
| +0x00 | 0x2f: not a length; changing it is not yet tried | |
| +0x01 | 0x01: how many modes, as in the other blocks | INFERRED (only one-mode archives seen) |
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

### Radio Wide, Scan, Call List, Accessory (CONFIRMED)

`gm300/screens.go` and `accessory.go` read and write these.
`TestScreensMatchRSS` (MRSS_GM300_ORACLE) takes the settings from the text
of RSS's own screen for each of 93 saves, sets them on the base, and must
give RSS's file byte for byte; `screens_unit_test.go` runs in `make check`.

**Radio Wide** (in the block 0x12-0x76):

| Field | Where | Values |
|---|---|---|
| TOT Rekey Time | 0x67 bit 0x01 | Off, 6.0 s (the only two) |
| Forced Monitor | 0x67 bit 0x02, and 0x66 | On writes 0x6a to 0x66, Off 0 |
| Handset | 0x64 bit 0x80 | |

**Scan options** (offsets in the block):

| Field | Where | Values |
|---|---|---|
| Scan Speed | +1 | 43 Normal, 00 Slow, 84 Fast |
| Priority Sampling Rate | +2 | seconds x 60; 0.5-4.2 s |
| Scan Hang Time | +3 | seconds x 60 + 6; 0.0-4.1 s |
| Priority 2 Mode | +4 | mode - 1; ff Off |
| Flags | +5 | 0x40 1 Shot PL (clear: Continuous), 0x10 Talk Back, 0x02 Priority Channel Tone, 0x01 User PRI 2 Allowed |

**Call list entry** (12 bytes, first byte 2e):

| Field | Where | Values |
|---|---|---|
| Display Name | +1 | 1-100; RSS refuses others |
| Revert Mode | +2 | mode; 0 None |
| Signalling System | +3 | 1 (the only one in the samples) |
| Acknowledge Expected | +4 bit 0x80 and +6 bit 0x02 | Individual only: another ID type clears it |
| Strip PL | +4 bit 0x40 | |
| ID | +10, +11 | Individual: four hex digits, not 0000 nor starting E or F. All Call: ffff. Fleet: E, fleet digit, ff. Group: E, fleet digit, two group digits |

RSS takes FF as a group; it would be stored as the whole fleet, so mrss
refuses it. Add appends an entry named after its number, with ID 1111.
Delete leaves the other names alone; deleting the last entry removes the
block, and Add then makes it again before the accessory block. RSS saved a
list of 100; whether a radio holds that many is not known.

**Accessory connector**:

| Field | Where | Values |
|---|---|---|
| External Accessory | +6 | 1-18, in RSS's order (extTypes in accessory.go) |
| Power-Up Delay | +7 | seconds / 0.017 + 1; 0-4.301 s |
| Custom | +8 bit 0x80 | set by any pin change, even one changed back; not by the delay |
| Pins 6, 9, 8, 12, 14, 4 | +0x0a on, two bytes each | 0x80 output, 0x40 active high, 0x20 debounce; then the function (pinFuncs in accessory.go) |

Choosing an accessory type sets all six pins to that type's, clears Custom
and puts the delay back to 0.187 s. Pin 4 takes only outputs, 6 and 9 only
inputs, 8 and 12 either; pin 14's function comes with the type.

Earlier notes here had three of these wrong: the saves named
`scan_hang_down`, `scan_talkback_down` and `acc_pin4_debounce` changed
Scan Speed, User PRI 2 Allowed and pin 4's level. Two fields share a row
on those screens, and the script stopped on the wrong one.

The Radio Wide screen also shows the model's band (UHF 438.0-470.0 MHz),
power (10 W), squelch (Coded) and mode count; except the count, where they
live is not known.

## Elsewhere

- 0x12-0x76: the radio-wide block (options above), check byte 0x76. It also
  holds what look like per-radio tables (0x30-0x55, alignment?): mrss must
  carry those through untouched.
