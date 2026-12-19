# Roadmap

## Codeplug

1. Confirm the 12.5 kHz bit in RSS (an archive edited by `mrss narrow`).
2. Encode frequencies (the inverse of Synth: pick the step and reference
   RSS would, seg2:3010/3072), so modes can be retuned.
3. Squelch codes (bytes 7–10), bytes 11–12, and the 0x5A block.
4. Map the option buttons (A/MON = power, B = screen colour, C = local/DX).
5. The radio may check more than RSS's block sums: read CHECKCHECKSUMS
   before writing a radio without RSS.

## Radio

1. Read only: follow READRADIO → READCODEPLUGBLOCK and CONFIGUREPORT to find
   the port settings, the handshake and the block format. Confirm against the
   86Box VM by logging its serial passthrough.
2. Write, only after read is proven: WRITERADIO, with a read first and an
   archive saved every time.

## Never

- Tuning and alignment (warp, deviation, power bins): keep those in RSS.
  Getting them wrong takes the radio off frequency or over-deviates.
