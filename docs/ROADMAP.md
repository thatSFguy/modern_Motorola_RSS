# Roadmap

## Codeplug

1. Decode a channel record: receive and transmit frequency, then squelch
   (PL/DPL), power and bandwidth. Use freqlist.txt from the bench as the
   known answer (146.52, 144.39 … 154.60; wide and narrow). Find the
   synthesizer encoding in the DLL's GETFREQSTR.
2. Find what places the alias table (pointers or lengths in the header).
3. Map the option buttons (A/MON = power, B = screen colour, C = local/DX).
4. Find the codeplug checksums in CHECKCHECKSUMS, so edits leave a codeplug
   the radio accepts.

## Radio

1. Read only: follow READRADIO → READCODEPLUGBLOCK and CONFIGUREPORT to find
   the port settings, the handshake and the block format. Confirm against the
   86Box VM by logging its serial passthrough.
2. Write, only after read is proven: WRITERADIO, with a read first and an
   archive saved every time.

## Never

- Tuning and alignment (warp, deviation, power bins): keep those in RSS.
  Getting them wrong takes the radio off frequency or over-deviates.
