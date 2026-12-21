# GM300 family radio protocol: UNVERIFIED on a radio

Worked out 2026-12-21 without a radio. **mrss does not read or write these
radios.** Two sources, marked in the text:

- **[RSS]**: GM300 RSS R05.00.00 in the DOS VM read a simulated GM300
  (tools/simbridge, loaded with a GM300 archive) and took it for an
  M04GMC29C3. So these are the bytes RSS really sends, and answers it accepts.
- **[EXE]**: read from GM300.EXE's code. Programming is known only this way:
  RSS's PROGRAM function was never run.

A real radio may answer differently, be slower, or check more.

## Link

- The protocol is the 1225's (../PROTOCOL.md): the same frames, digits,
  check byte and command codes. [RSS]
- 7 data bits, even parity, 1 stop bit. [EXE]
- Starts at **952 baud** (115200 / 121) and moves to **7680** (115200 / 15);
  the 1225 uses 1200 and 9600. [EXE]
- Every byte is echoed by the cable. RSS sends one, waits for its echo
  (128 bit times at most) and compares, then sends the next. Before a frame
  it waits for the line to be quiet. [EXE]
- RSS tries each command 3 times. [EXE]

## Frames

    computer: 04  then the digits of  00 cmd n addrH addrL [00 data...] check
    radio:    1C  then the digits of  00 cmd n addrH addrL [00 data...] check

Two characters per byte, each '0' + four bits. The bytes sum to 0.

| cmd | Meaning | Frame | Answer |
|---|---|---|---|
| 21 | Start | `00 21 00 0000` | ack |
| 79 | Read n − 1 bytes | `00 79 n addr` | `00 38 n addr 00 data` |
| 2E | Speed: 07 for 952, 04 for 7680 | `00 2E 02 0000 00 04` | ack, at the old speed |
| 23 | End | `00 23 00 0000` | ack |
| 59 | Write n − 1 bytes | `00 59 n addr 00 data` | ack [EXE] |

An answer with command 25 is a refusal. [EXE] The other commands in the EXE
(30, 31, 33, 3E, 40, 4C, 58) belong to its service and alignment screens;
they are not described here and mrss must never send them.

## Memory

| Image offset | Radio address |
|---|---|
| 000–1FF | B600–B7FF |
| 200–9FF | 7800–7FFF |

An archive is this image, with bytes 010 and 011 replaced by the file's key
and checksum (ARCHIVE.md).

B600–B7FF is where several 68HC11 chips have their 512 bytes of EEPROM, so
000–1FF is probably inside the CPU and 200–9FF in a chip beside it. Likely,
not proven.

## A read, as RSS does it [RSS]

1. At 952: 21, then 2E 04; the rest is at 7680.
2. Reads 1 byte at FF9E and one at FF9F (in the processor's ROM: probably
   its version). The simulator said 0 to both and RSS went on.
3. 21 again. Reads 1 byte each at B60B and B60C (the model) and B60E (the
   special range, 0 normally).
4. Reads B600–B7FF, then 7800–7FFF, 128 bytes at a time: 20 reads.
5. 23.

The EXE also has a path with 8-byte reads, for computers or radios where the
long ones are turned off. [EXE]

## A write, as RSS does it [EXE]

1. As steps 1–3 of a read. RSS stops if the model is blank or not one of its
   own, and compares the radio's serial number with the image's.
2. Writes the image from offset 000 on, 128 bytes at a time (32 when the long
   frames are off), 40 ms apart, up to the page that holds the end of the last
   block. Unlike the 1225's, this **includes the serial number, the model
   bytes and everything else at 000–1FF**, where the alignment values must
   be (no save has shown them). An image from another radio would replace
   that radio's tuning.
3. 23.

It does not read the radio back.

## For whoever tries it on a radio

- Read first, twice, and compare; keep the file. Then open it in RSS.
- Bytes 000–1FF probably hold the tuning. mrss should write only the blocks from 200
  on and the address table, and only to the radio the image was read from.
  Whether a radio accepts a partial write is not known.
- FF9E, FF9F and the ack to 23 are what to compare with this page first.
