# Roadmap

Decided 2026-12-18: finish this as its own tool (Go, `mrss`). A CHIRP
driver is the alternative if there is demand: CHIRP's grid covers the Mode
screen, and its Settings tab covers Radio Wide. The decoding here would port
to Python in a few hundred lines.

## Done (2026-12-19)

Everything below was decoded by saving archives in RSS 3.2 with one
setting changed, and is reproduced byte for byte by the tests
(`MRSS_RSS_ARCHIVES`): frequencies, channel spacing, aliases, the whole
Radio Wide screen with Talkaround, the Mode screen (add, delete, copy,
Display Type, squelch TPL/DPL/INV.DPL, TX inhibit / busy lockout, X-Pand,
power, Local/Distance), and the Scan screen. Read and write work on Linux
and Windows. The UI opens the browser on start.

## Next

1. External Accessories (F4): the six accessory pins and audio options
   (0x46, 0x50–0x59). In progress.
2. Signalling (F6) and Phone List (F7): need an option board; check what
   RSS offers without one.
3. The 0x5A block (only in MM-RADIO) and address slots 0x63/0x65.
4. On the radio: check a new mode, a squelch tone and the scan list on the
   bench radio.
5. The radio may check more than RSS's block sums: read CHECKCHECKSUMS
   before trusting writes of layouts RSS never made.

## UI

Decided 2026-12-19: stay with the browser UI (stdlib only); a native
window via the OS web view could be added later behind a build tag,
reusing the same page. RSS-UI.md describes RSS's screens.

## Never

- Tuning and alignment (warp, deviation, power bins): keep those in RSS.
  Getting them wrong takes the radio off frequency or over-deviates.
