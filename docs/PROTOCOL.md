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
   '2' portable); read 1 byte at 0x103F (0xCB here, meaning unknown).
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

## Not yet known

- What RSS does if a write frame is not acked; the capture has none.
- How RSS's own check of the result works, if any: it did not read the
  codeplug back after writing. Read it back yourself (`mrss read`).
- Whether other models (UHF M1225, P1225, R1225) read and write the
  same way: untried. mrss refuses them on the cable until a capture of RSS
  shows it (MODELS.md). The archive's model number now comes from RSS's
  model table, keyed by codeplug bytes 0x0A–0x0C (MODELS.md).
