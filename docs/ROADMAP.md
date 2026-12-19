# Roadmap

Decided 2026-12-18: finish this as its own tool (Go, `mrss`). A CHIRP
driver is the alternative if there is demand: CHIRP's grid covers the Mode
screen, and its Settings tab covers Radio Wide. The decoding here would port
to Python in a few hundred lines.

## Codeplug

1. Encode frequencies (the inverse of Synth: pick the step and reference
   RSS would, seg2:3010/3072), so modes can be retuned.
2. Squelch codes (bytes 7–10), bytes 11–12, and the 0x5A block.
3. Map the option buttons (A/MON = power, B = screen colour, C = local/DX).
4. The radio may check more than RSS's block sums: read CHECKCHECKSUMS
   before writing a radio without RSS.

## UI

Model the screens on RSS's; see RSS-UI.md for what each holds.

## Radio

1. Read only: follow READRADIO → READCODEPLUGBLOCK and CONFIGUREPORT to find
   the port settings, the handshake and the block format. Confirm against the
   86Box VM by logging its serial passthrough.
2. Write, only after read is proven: WRITERADIO, with a read first and an
   archive saved every time.

## Never

- Tuning and alignment (warp, deviation, power bins): keep those in RSS.
  Getting them wrong takes the radio off frequency or over-deviates.
