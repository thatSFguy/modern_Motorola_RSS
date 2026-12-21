# Radius 1225 family: common parts

Shared by the [M1225](M1225.md), [P1225](P1225.md) and [R1225](R1225.md).
Marks: see [README.md](README.md). Programming software: Radius 1225 Series
RSS; everything here is from v3.2 (2000).

## Archive file: 700 bytes

| Offset | Size | What |
|---|---|---|
| 000 | 640 | Codeplug image, scrambled from byte 0A on, except 10 |
| 280 | 6 | `JKAS01` |
| 286 | 12 | Model number, ASCII |
| 292 | 11 | Day saved, `Mmm dd yyyy` |
| 29D | 31 | Comment, NUL-terminated; what follows the NUL is leftover memory |

RSS's file list shows only names starting with M for mobiles; a typed name
opens any file.

### Scramble

    srand(1)                            // Microsoft C: seed = seed*0x343FD + 0x269EC3
                                        //              rand = (seed >> 16) & 0x7FFF
    k = int16(b[0x10] - b[9] + b[8])
    for i = 0x0A .. 0x27F:
        if i != 0x10: cipher[i] = plain[i] ^ (k & 0xFF)
        k = int16(rand() + plain[i] + k) % 256     // signed 16-bit, truncating

Byte 10 is the key, stored plain: random and non-zero on each save; 0 means
the file is not scrambled.

## Codeplug image: 640 bytes

| Offset | What |
|---|---|
| 00–09 | Serial number, ASCII (never scrambled) |
| 0A–0C | Model: kind, model within the kind, product ('1' M1225, '2' P1225, '3' R1225). RSS goes by these bytes, not the model number in the trailer |
| 0D–0F | ? |
| 10 | Archive key |
| 11 | ? |
| 12 | Check: 00–12 sums to 0 |
| 13–39 | Per-radio data, probably alignment. RSS never writes it to a radio, and mrss never edits it |
| 3A–3D | ? (written) |
| 3E–5B | Radio-wide settings: see each radio |
| 5C–5D | End of the used part, as an image offset |
| 5F–60 | Address of the modes block, always 2DEC |
| 61–62 | Address of the signalling block, 0 if none |
| 63–64 | Address of the phone list block, 0 if none |
| 65–66 | ? 0 in every archive seen |
| 67–68 | Address of the alias block (R1225: of the CWID area) |
| 69–6A | Address of the talkaround table, 0 if none |
| 6B | Check: 13–6B sums to 0 |
| 6C– | Blocks, one after the other |
| to 26A | FF, unused |
| 26B–27F | Motorola's copyright text |

Addresses are radio addresses: image offset + 2D80. When a block grows or
shrinks, everything after it moves, and the addresses, 5C–5D and 6B follow.

### Blocks

`type, count, check, count × entry`; a block sums to 0.

| Type | Entry | What |
|---|---|---|
| 2F | 15 bytes (R1225: 16) | Modes, in channel order |
| 5A | 22 bytes | Signalling systems (DTMF/PHONE) |
| 40 | 10 bytes | Phone list |
| 5E | 8 bytes | Aliases, ASCII, space-padded |

### Mode record

| Byte | What |
|---|---|
| 0 | Name: see each radio |
| 1–3 | Receive synthesizer word |
| 4–6 | Transmit synthesizer word; FF FF FF receive only |
| 7–8 | Receive squelch code |
| 9–10 | Transmit squelch code |
| 11 | 80 power High; 40 X-Pand; 08 set with some receive tones (* below), meaning unknown; bits 0–2 the VCO code for the transmit frequency. 30: see each radio |
| 12 | Squelch types, and 80 TX Inhibit on Busy (called Busy Channel Lockout when receive is coded); 40 receive frequency close to a harmonic (below) |
| 13 | 08 12.5 kHz spacing, clear 20/25/30 kHz. Bits 0–2: see each radio |
| 14 | Phone Sys: 40 for system 1, 0 none (R1225: time-out timer) |

### Squelch

| Type | Byte 12, receive | Byte 12, transmit | Code |
|---|---|---|---|
| CSQ | 00 | 00 | 0 |
| TPL | 04 | 01 | receive round(496800 / Hz), transmit round(165600 / Hz); R1225: 525000 and 175000 |
| DPL | 28 | 02 | the octal code's value: 754 is 01EC |
| INV.DPL | 0C | 13 | as DPL |

The 42 TPL tones, Hz and Motorola code. * sets byte 11 bit 08 on receive:

    67.0 XZ*   69.3 WZ*   71.9 XA*   74.4 WA*   77.0 XB*   79.7 WB*
    82.5 YZ*   85.4 YA*   88.5 YB*   91.5 ZZ*   94.8 ZA*   97.4 ZB*
    100.0 1Z*  103.5 1A*  107.2 1B*  110.9 2Z*  114.8 2A*  118.8 2B
    123.0 3Z   127.3 3A   131.8 3B   136.5 4Z   141.3 4A   146.2 4B
    151.4 5Z   156.7 5A   162.2 5B   167.9 6Z   173.8 6A   179.9 6B*
    186.2 7Z   192.8 7A   203.5 M1*  206.5 8Z*  210.7 M2   218.1 M3
    225.7 M4*  229.1 9Z*  233.6 M5   241.8 M6   250.3 M7*  254.1 0Z*

The DPL codes:

    023 025 026 031 032 043 047 051 054 065 071 072 073 074
    114 115 116 125 131 132 134 143 152 155 156 162 165 172
    174 205 223 226 243 244 245 251 261 263 265 271 306 311
    315 331 343 346 351 364 365 371 411 412 413 423 431 432
    445 464 465 466 503 506 516 532 546 565 606 612 624 627
    631 632 645 654 662 664 703 712 723 731 732 734 743 754

### Synthesizer word, fractional-N

Transmit on all three radios, receive on the M1225 and P1225. FFFFFF: unset.

    bits 23–22 r   reference: 16.8 MHz / 7 (r=0), / 8 (r=2), / 7.5506 (r=1, 3)
    bits 21–20 s   step: 6.25, 5, 3.75, 2.5 kHz
    bit  19    m   VHF: prescaler P = 4 when set, 8 when clear. UHF: P = 12, stored clear
    bits 18–9  N
    bits 8–5   B
    bits 4–0   A

    f = ref × (N / (ref / step) + 16 − B + (33 − A) × P − 6)

- Receive holds the local oscillator: RX + 44.85 MHz on VHF, RX − 44.85
  MHz on UHF. Transmit holds the channel frequency.
- P is chosen by the synthesized frequency: 4 below 180 MHz, 8 below 321.6,
  12 below 600; 1 below 70 and 16 above 600 (DLL).
- With k = floor(f / ref), q and r = quotient and remainder of (k + 6) / P:
  B = 16 − r and A = 33 − q; when r = 0, B = 16 − P and A = 34 − q.

### Harmonic flag, byte 12 bit 40

Set when the receive frequency is within 15 kHz (12.5 kHz from 403 MHz up)
of a multiple of about 1.9874 MHz. RSS's arithmetic, in Hz, off = 15000 or
12500:

    n = floor(RX × 0.5032206119162641 / 10^6)
    clear if (n+1) × 1987001 > RX + off and n × 1987399 < RX − off; else set

### VCO codes

Ten ranges per band take the codes 0 0 1 2 3 4 5 6 7 7. The range edges:

| Band, MHz | Edges, MHz | |
|---|---|---|
| 136–160 | 131.0 133.6 137.2 140.8 144.4 148.0 151.6 155.2 158.8 162.41 170.0 | |
| 150–174 | 145.0 147.6 151.2 154.8 158.4 162.0 165.6 169.2 172.8 176.41 184.0 | |
| 450–470, 450–474 | 445.0 447.6 451.2 454.8 458.4 462.0 465.6 469.2 472.8 476.41 484.0 | |
| 470–494 | the 450 row + 20 | (DLL) |
| 490–514 | 485.0 497.6 501.2 … 526.41 524.0 | code 4 confirmed, rest (DLL) |
| R1225 146–174 | 140.0 144.0 148.0 … 172.0 176.81 180.8 | (DLL) |
| R1225 444–474 | 445.0 441.85 446.15 … 476.25 480.5 | codes 4 and 7 confirmed, rest (DLL) |

## Serial protocol

Captured on an M43DGC90J2AA. Against a simulated radio, RSS sent the same
commands to 11 models of all three products; what a real P1225, R1225 or
other M1225 answers is not known.

- 7 data bits, even parity, 1 stop bit; DTR and RTS on. The cable echoes
  every byte sent. 1200 baud at first, 9600 after command 2E.
- A frame is 04 (from the computer) or 1C (from the radio), then these
  bytes, each as two digits '0' + n (so 10–15 are `: ; < = > ?`):
  `00 cmd n addrH addrL [payload] check`. The bytes sum to 0.

| Command | Meaning | Reply |
|---|---|---|
| `21 00 0000` | Start a session | ack |
| `79 n addr` | Read n−1 bytes, at most 48 | `38 n addr 00 data…` |
| `2E 02 0000 00 19` | Go to 9600 baud | ack |
| `59 n addr 00 data…` | Write n−1 bytes; RSS writes 16 | ack |
| `23 00 0000` | End | ack, then a single 00; the radio is back at 1200 |

ack is `24 00 0000`. Address = image offset + 2D80. RSS also reads 103F
(CB on the bench radio, meaning unknown).

**Read:** 21; one byte at 2D8C and at 103F; 2E; 2D80–2FFF, 48 bytes at a
time; 23.

**Write:** first a read. Then, at 1200, the serial number (10 bytes at
2D80) and single bytes at 2D8B, 2D8C, 2D8D and 103F, which must match; 21;
2E; 2DBA–2FFF (image 3A–27F), 16 bytes a frame, each acked; 23. Image
00–39 is never written. RSS does not read back; mrss does.

What RSS does when a write is not acked is not known, nor whether the radio
checks more than the sums above.
