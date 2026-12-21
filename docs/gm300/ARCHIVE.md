# GM300 RSS archive files

What is known about the files the Radius GM300 RSS (DOS, GM300.EXE,
(C) 1992-1994) keeps in its `ARCHIVE\` folder. Marks: **CONFIRMED** (seen
in GM300.EXE's code and reproduced on every RSS-saved file tried),
**FROM THE EXE** (read in the code, no file shows it yet), **SEEN** (true of
the files tried, not found in the code).

Files tried: codeplugs of real radios, and the two sample archives shipped with the RSS (2560 bytes
each). Code: `gm300/`. Test gate: `MRSS_GM300_ARCHIVES=<folder> go test
./gm300/` decodes every 2560-byte file there and re-encodes it with its own
key, byte for byte.

## Layout (plain image, 2560 bytes)

| Offset | Bytes | What | |
|---|---|---|---|
| 0x000 | 10 | Radio serial number, ASCII, never scrambled; RSS names the file from it | CONFIRMED |
| 0x008, 0x009 | | (the last two serial characters also seed the key, below) | CONFIRMED |
| 0x00a | 6 | ? | |
| 0x010 | 1 | Key byte, stored plain. 0 means the file is not scrambled | CONFIRMED |
| 0x011 | 1 | Header checksum: two's complement of the sum of bytes 0x00-0x10 | CONFIRMED |
| 0x012-0x076 | 101 | The radio-wide block; sums to 0 mod 256, check byte 0x76 | CONFIRMED |
| 0x077-0x087 | 17 | ? | |
| 0x088-0x1ff | | 0xFF in both samples | SEEN |
| 0x200-0x26c | | Modes, signalling, scan, call list and accessory blocks (CODEPLUG.md) | CONFIRMED |
| 0x26d-0x9ff | | 0xFF in both samples | SEEN |

The blocks are decoded in CODEPLUG.md. The radio-wide block also holds what looks like per-radio tables
(descending pairs of small numbers, 0x30-0x55); if those are alignment data
mrss must carry them through unchanged and never edit them.

## The scramble (CONFIRMED)

The same cipher as the 1225 RSS (`archive.Scramble`; docs/ARCHIVE.md):

- `srand(1)`; running key `k = (b[8] + b[0x10] - b[9]) mod 256`.
- For each byte `i` from 10 to the end, except 0x10: `plain = cipher XOR k`.
  After every byte (0x10 included): `k = (rand() + k + plain) mod 256`.
- `rand` is the Microsoft C runtime's (`seed = seed*214013 + 2531011`,
  return `(seed >> 16) & 0x7fff`); GM300.EXE has it at file offset 0x23232
  and `srand` at 0x23221.

Where, in GM300.EXE (MZ header 0x4800 bytes; file offsets):

- 0xb778-0xb7f8: read 0xA00 bytes of the archive into a buffer.
- 0xb816: decode. Returns at once if the key byte is 0; otherwise the loop
  above over the 0xA00-byte buffer (0xb8b4).
- 0xb94a: encode. Draws the key with `srand(time)` then `rand() % 256`,
  redrawing 0, stores it at 0x10, then stores the checksum from the routine
  at 0x507c (sum of bytes 0..0x10, negated) at 0x11, and scrambles.

## Variants seen only in the code (FROM THE EXE)

- When a flag at `[0x5b40]:0x504` is set (a model property; which one is not
  known), RSS also scrambles a second, 0x800-byte buffer with the same
  running key, before the main one on reading. No such file has been seen, so
  mrss accepts only 2560-byte files.
- When a flag at `[0x5b44]:0x50c` is set, the encoder skips the key and
  writes the file unscrambled (key byte 0), which the decoder reads back
  as plain.

## GM300.DBF

RSS also keeps a dBase III index, `ARCHIVE\GM300.DBF`, one record per
archive: SERIAL (10), MODEL (16), FILENAME (12), DATEPGM (date) and
CUSTOMER (15). mrss neither reads nor writes it yet. A file mrss writes
under a new name will not appear in RSS's archive list until it has a
record there (unconfirmed: to check in the RSS).
