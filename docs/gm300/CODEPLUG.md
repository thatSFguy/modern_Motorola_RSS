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
| 0x6a | Modes | 2f | 3 + 18 per mode | +2 |
| 0x6c | Signalling systems (MDC-1200) | 5a | 3 + 23 per system | +2 |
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

### Modes (CONFIRMED)

The layout is in the spec. It was worked out twice:

1. One change per save on the Mode screen (batch_mode1.py, batch_mode2.py),
   which gave the first mode's frequencies, tones and options, and left the
   6.25 kHz step, DPL and further modes open.
2. From GM300.EXE (2026-12-21), which answered all three. The code is Turbo
   Pascal style, with floating point through the emulator's interrupts
   (INT 34h-3Dh); replace them with the 8087 instructions before
   disassembling. Offsets below are into the program after its 0x4800-byte
   header; the constants are in the data segment, file offset 0x43e00 on.

   | At | What |
   |---|---|
   | 0x8ed7 | writes a mode's 18 bytes |
   | 0x8940 | frequency to word: step, then the base by band |
   | 0x8ccc | the spur flag |
   | 0x8e0d | DPL digits to a code word |
   | 0x12d1a | is the tone in the list for option bit 0x08 |
   | 0x9af3 | the size and order of the blocks |
   | 0xc87b, 0xcc9f, 0xcd69, 0xcdfc, 0xdfa1 | the same, reading |
   | 0x10206, 0x10297 | scan list bits, writing and reading |
   | 0x10d88 | band code to band |

   The models (number, modes, power, range) are in GM300.MDF, 21 bytes each
   from 0x45e, ranges from 0x2ac.

batch_modes.py then made saves with many modes and every squelch type to
prove it. `TestModesMatchRSS` sets what RSS's screen showed on the base and
must get RSS's file byte for byte.

The odd case that hid the rule: RSS set bit 0x40 of byte +0x09 (+0x0c from
the block's start) for 465.2625 and 465.2875 MHz but not 462.5625. The flag
means "receiving near a multiple of 1.944 MHz", and on the 6.25 kHz step RSS
takes the frequency word with its top bit still in it, so it tests a
frequency 204.8 MHz too low.

RSS ran out of DOS memory after about 40 get/save cycles in one session
("You Do Not Have Enough Memory"): restart it every 20 or so.

### Signalling system (CONFIRMED)

The fields are in the spec. batch_signal.py changed each one on the SIGNAL
SYSTEM screen; `TestSystemsMatchRSS` makes RSS's 27 files from what the
screen showed. Times are counts of 1/60 s (pretime, DOS holdoff), 1/30 s
(ACK pretime) and 0.067 s (retry wait), changed in steps of 0.1 or 0.4 s.

## Code

`gm300/mode.go` reads and writes the modes, `signal.go` the signalling
systems; `models.go` lists the models.
`MRSS_GM300_ORACLE=$PWD/archives/gm300-oracle go test ./gm300` compares with
RSS's saves; `mode_unit_test.go` runs without them, on a synthetic archive.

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
power (10 W), squelch (Coded) and mode count: they come from RSS's model
file, by the model byte.

### Signalling Radio Wide, mode operations, Priority 2 (CONFIRMED)

Layouts and rules: ../spec/GM300.md. The saves: `sr_*` and `sg_*`
(batch_signal.py, batch_signal2.py), `mm_*` (batch_modes.py), `mr_*` and
`mp_*` (batch_refs.py); `TestSigWideMatchesRSS`, `TestSystemsMatchRSS`,
`TestModeOpsMatchRSS` and `TestPriority2MatchesRSS` repeat them byte for
byte. Limits: probe_wide.py. The names of the signalling types: RSS's
screens for a real radio that has all six.

## Elsewhere

- 0x12-0x76: the radio-wide block (options above), check byte 0x76. It also
  holds what look like per-radio tables (0x30-0x55, alignment?): mrss must
  carry those through untouched.
