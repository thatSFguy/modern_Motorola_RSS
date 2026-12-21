# Radio protocol

On 2026-12-19, RSS 3.2 read an M1225 (M43DGC90J2AA) and then programmed
it (time-out timer 60 → 15 s) while its serial I/O was traced. `mrss read`
reads the same radio and matches RSS's archive byte for byte; a read after
RSS's write showed only 0x43 and its check byte 0x6B changed. `mrss write`
does the same write (timer 15 → 60 → 15 s, then identical to RSS's
result), paced a byte at a time like RSS, in about 20 s with its backup
read and read-back. Everything below is from those captures.

## Link

- A RIB-less programming cable on the radio's front mic jack (RJ45),
  behind a USB-serial adapter (a Belkin F5U257, Prolific chip, here).
- 7 data bits, even parity, 1 stop bit. DTR and RTS on.
- The cable echoes every byte sent: read the echo back before the reply.
- Sessions start at 1200 baud. Command 0x2E with data 0x19 moves both ends
  to 9600; after command 0x23 the radio is back at 1200.
- RSS sends one byte at a time and waits for its echo. Sending a whole
  frame at once works too (mrss does), and a read takes about 3 s against
  RSS's 30.

## Frames

The computer sends 0x04 and the radio 0x1C, then the frame's bytes as two
digits each, where a digit is '0'+n (so A–F are `: ; < = > ?`):

    00  cmd  n  addrH  addrL  [payload]  check

`check` makes the frame's bytes sum to zero mod 256.

| cmd | Meaning | Sent | Reply |
|---|---|---|---|
| 0x21 | Start a session | `00 21 00 0000` | ack |
| 0x79 | Read n−1 bytes at addr (n−1 ≤ 48) | `00 79 n addr` | `00 38 n addr 00 data…` |
| 0x2E | Change speed | `00 2E 02 0000 00 19` | ack, then 9600 baud |
| 0x23 | End the session | `00 23 00 0000` | ack, then a single 0x00 |
| 0x59 | Write n−1 bytes at addr (RSS: 16) | `00 59 n addr 00 data…` | ack |

ack is `00 24 00 0000`.

## A read, as RSS does it

1. At 1200: 0x21; read 1 byte at 0x2D8C (codeplug byte 0x0C: '1' mobile,
   '2' portable); read 1 byte at 0x103F (0xCB here; probably the CPU's
   CONFIG register, below).
2. 0x2E 0x19, then 9600.
3. Read 48 bytes at a time from 0x2D80 to 0x2FFF: the 640-byte codeplug
   RSS archives (codeplug offset = address − 0x2D80).
4. 0x23.

## A write ("Program"), as RSS does it

RSS reads the radio first (as above), then:

1. "Verifying radio", at 1200 without a hello: reads 10 bytes at 0x2D80
   (the serial number), then single bytes at 0x2D8B, 0x2D8C, 0x2D8D and
   0x103F. It checks they match what it is about to write: a codeplug
   from another radio is refused.
2. 0x21, the two single-byte reads again, 0x2E 0x19, 9600.
3. Writes 16 bytes at a time from 0x2DBA to 0x2FFF (codeplug 0x3A–0x27F;
   the last frame is 6 bytes), each acked. Bytes 0x00–0x39 (serial
   number, model, and what look like alignment values) are never written.
4. 0x23. The whole write took about 140 s at RSS's byte-at-a-time pace.

## The addresses, and the CPU behind them

Likely, not proven: the radio's CPU is a Motorola 68HC11, and these are its
own addresses. CONFIG, its setup register, starts out at 0x103F on that
family (Motorola's AN997). The [GM900](https://github.com/dankar/ardurib),
whose owner read its firmware, has a 68HC11 with 640 bytes of EEPROM for all
settings: the size of an M1225 codeplug.

If so: 0x103F says how the chip is set up, not which radio it is, so another
value there need not mean another model. And 0x1000–0x107F are the CPU's
registers, some of which change by being read: mrss reads only 0x103F, as
RSS does. Do not dump that range to look around.

A write starts at codeplug 0x3A because that is where the second checked
area starts (CODEPLUG.md); the serial number and the first area are not
RSS's to change.

## Not yet known

- What RSS does if a write frame is not acked; the capture has none.
- How RSS's own check of the result works, if any: it did not read the
  codeplug back after writing. Read it back yourself (`mrss read`).
- What a real P1225, R1225 or UHF M1225 answers: none has been on the
  cable. Against a simulated radio (below) RSS treats them all as the M43,
  but the simulator answers 0xCB at 0x103F for every model and accepts
  every frame; a real radio may differ. mrss refuses these models on the
  cable until one is read (MODELS.md). The archive's model number comes
  from RSS's model table, keyed by codeplug bytes 0x0A–0x0C (MODELS.md).

## Other models, against a simulated radio (2026-12-20)

RSS 3.2 in the VM, its COM2 wired to mrss's radio simulator
(tools/simbridge, tools/rssvm/README.md), read and then programmed a
simulated radio loaded with each of these codeplugs: M43DGC90J2AA (the
baseline, matching the real capture above exactly), M44DGC90J2AA,
M33DGC90J1AA, M44DGC90J5AA, M34DGC90E2AA, M44DGC90E2AA, P94ZPD90C2AA,
P93ZRC90A2AA, P94ZPC90C2AA, M44GRC90C2AA and M43GRC90C2AA: every codeplug
kind (0x0C, 0x11, 0x0D, 0x0E, 0x0F) and VHF, UHF and 490–514 MHz bands.

For every one RSS sent the M43's commands, in the same order, at the
same addresses and lengths: the read above (0x2D8C, 0x103F, then
0x2D80–0x2FFF in 48-byte reads), the "verifying radio" reads, and the
write of 0x2DBA–0x2FFF in 16-byte frames. It wrote back exactly the
codeplug it had read. RSS named the product from byte 0x2D8C (status bar
"Radius P1225" for the portables). Before writing a P1225 training
archive it warned that Phone Repertoire had no phone system; answered
No, it wrote the codeplug unchanged.
