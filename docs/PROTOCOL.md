# Radio protocol: notes so far

Nothing here has been run against a radio. These are readings of
1225RSS.DLL (segment 2, 0x3f00–0x4e00) to start from. Confirm each one by
logging the 86Box VM's serial passthrough while RSS reads the radio,
before writing any code that talks to a radio.

## Link

- RSS goes through a RIB (Radio Interface Box). The DLL checks the RIB
  before the radio and has separate errors for each: "Error : Rib Box",
  "Radio Interface Box is not active", "Error : Radio or Mount". A plain
  USB-serial cable without a RIB is not expected to work.
- The port is opened with `BuildCommDCB` on a string from
  `"COM%d:%d,%c,%d,%d"` (seg2:45b6). Baud 1200 (0x4b0 is pushed at every
  open, seg2:4a6c). The other arguments pushed are `'e'`, 7 and 3, so
  probably even parity and 7 data bits; the stop-bit value is unconfirmed.
  There is also an "Error : Change Baud", so it may switch speed after
  the handshake.
- Every byte sent is read back and compared (seg2:4068, WriteComm then
  ReadComm): a one-wire bus where you hear your own transmission. A
  mismatch is a failure (error 0x200).

## Frames

- Built with `"%c00%02x%02x%04x"` (seg2:3f7a) or `"%c00%02x%02x%04x00"`
  then `"%02x"` for each data byte (seg2:4958): a lead character, then
  hex fields that look like command, length and address.
- A two-digit checksum follows (seg2:3f06): the hex digits after the
  first, taken in pairs as bytes, summed, and negated (two's complement).
- Hex digits A–F are then sent as `: ; < = > ?` (seg2:41ae subtracts 7
  from A–F): nibbles are sent as `'0'+n`.
- 0x1C ends a frame.
- Templates in the data segment, sent or expected as replies:
  `40021000000=?`, `40023000000==`, `x0024000000=<`, `x0031000000<?`,
  `x003800`, `x003500` (`x` is replaced by the lead character).

## Next

1. Log a real RSS read: start 86Box with COM2 on a pty, run `socat` between
   it and `/dev/ttyUSB0` with `-x` so it logs, and read the radio in RSS.
2. Match the log to the frames above, then write a read-only `mrss read`
   that saves an archive RSS can open.
3. Only then write: always read and save an archive first.
