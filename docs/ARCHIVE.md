# RSS archive files

The source is `1225RSS.DLL` from RSS 3.2 (2000-03-31, 170 848 bytes), a
16-bit Windows NE DLL. The export `DECRYPTARCHIVEFILE` (ordinal 10,
seg3:067e) calls the worker at seg2:0f94. The writer is in the same
segment, from seg2:102f. The header checksum is at seg2:11d8.

## Layout

An archive is 700 bytes:

| Offset | Size | What |
|---|---|---|
| 0x000 | 640 | Codeplug image; bytes 10 onwards are scrambled |
| 0x280 | 6 | `JKAS01`: the same in every archive, apparently the RSS product code |
| 0x286 | 12 | Model, e.g. `M43DGC90J2AA` |
| 0x292 | 11 | Day saved, `Mmm dd yyyy` |
| 0x29d | to NUL | Comment typed when saving; what follows the NUL is leftover memory |

Within the codeplug:

| Offset | Size | What |
|---|---|---|
| 0x00 | 10 | Serial number, ASCII, plain (e.g. `869XXX0001`) |
| 0x10 | 1 | Key byte, stored plain. 0 = not scrambled. RSS picks a random non-zero byte on every save, so two saves of the same radio differ in every byte |
| 0x12 | 1 | Checksum: `-(sum of bytes 0x00–0x11)`, mod 256, key byte included |

## The cipher

    srand(1)                                  // Microsoft C: seed = seed*0x343FD + 0x269EC3,
                                              //              rand = (seed>>16) & 0x7FFF
    k = int16(cp[0x10] - cp[9] + cp[8])
    for i = 10; i < 640; i++:
        p = plain byte i
        if i != 0x10: cipher[i] = p ^ (k & 0xFF)
        k = int16(rand() + p + k) % 256       // signed 16-bit, truncating (cwd; idiv)

The running key is fed the **plain** byte, on both encrypt and decrypt. The
division is signed: when the sum passes 0x7FFF, k goes negative, and only
its low byte is used for the XOR. `archive.scramble` copies this exactly.

## Codeplug contents

See CODEPLUG.md.
