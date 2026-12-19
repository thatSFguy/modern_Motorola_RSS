# Roadmap

Decided 2026-12-18: finish this as its own tool (Go, `mrss`). A CHIRP
driver is the alternative if there is demand: CHIRP's grid covers the Mode
screen, and its Settings tab covers Radio Wide. The decoding here would port
to Python in a few hundred lines.

## Codeplug

1. ~~Encode frequencies~~: done, and checked in RSS.
2. Squelch codes. TPL: RX word = 496800/tone in bytes 7–8, TX word =
   165600/tone in bytes 9–10, from two samples. Get more by setting tones
   in RSS and saving. RSS's tone combo boxes need Alt+Down to open before
   arrow keys work. Then work out DPL, and the byte 11 bit 0x08 / byte 12
   low bits that go with tones.
   Then squelch codes (bytes 7–10), bytes 11–12, and the 0x5A block.
3. Map the option buttons (A/MON = power, B = screen colour, C = local/DX).
4. The radio may check more than RSS's block sums: read CHECKCHECKSUMS
   before writing a radio without RSS.

## UI

Model the screens on RSS's; see RSS-UI.md for what each holds.
`mrss ui` has the Mode screen (alias, spacing, RX/TX with Copy), the
time-out timer, and Read/Write radio. Decided 2026-12-19: stay with the
browser UI (stdlib only); a native window via the OS web view could be
added later behind a build tag, reusing the same page. Next: the rest of
Radio Wide (F2) as its bytes are found (diff RSS archives, as for the
timer), squelch once decoded, open the browser on start, and run
read/write on Windows against a real COM port.

## Radio

See PROTOCOL.md for what the DLL shows so far.

1. Read only: follow READRADIO → READCODEPLUGBLOCK and CONFIGUREPORT to find
   the port settings, the handshake and the block format. Confirm against the
   86Box VM by logging its serial passthrough.
2. Write, only after read is proven: WRITERADIO, with a read first and an
   archive saved every time.

## Never

- Tuning and alignment (warp, deviation, power bins): keep those in RSS.
  Getting them wrong takes the radio off frequency or over-deviates.
