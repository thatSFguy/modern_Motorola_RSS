# Radio protocol

Reading is confirmed: on 2026-12-19, RSS 3.2 read an M1225 (M43DGC90J2AA)
while its serial I/O was traced, and then `mrss read` read the same radio
and matched RSS's archive byte for byte. Writing has not been captured
yet. Everything below is from that capture unless marked otherwise.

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

ack is `00 24 00 0000`.

## A read, as RSS does it

1. At 1200: 0x21; read 1 byte at 0x2D8C (codeplug byte 0x0C: '1' mobile,
   '2' portable); read 1 byte at 0x103F (0xCB here, meaning unknown).
2. 0x2E 0x19, then 9600.
3. Read 48 bytes at a time from 0x2D80 to 0x2FFF: the 640-byte codeplug
   RSS archives (codeplug offset = address − 0x2D80).
4. 0x23.

## Not yet known

- Writing: capture RSS programming the radio the same way (Linux 86Box
  under `strace -f -P /dev/ttyUSB0`). Until then mrss writes nothing to a
  radio.
- The archive's model number: RSS writes it in the trailer, but how it is
  derived from the codeplug is not decoded. mrss knows the bytes 0x0A–0x0C
  seen with three models, and otherwise asks for `-model`.
