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
power, Local/Distance), the Scan screen, External Accessories and the
Phone List. Read and write work on Linux
and Windows. The UI opens the browser on start.

## Next

1. Signalling (F6): MM-RADIO has one DTMF/PHONE system, which looks like
   the 0x5A block; DCII and Generic need an option board.
2. Address slot 0x65.
3. On the radio: check a new mode, a squelch tone and the scan list on the
   bench radio.
4. The radio may check more than RSS's block sums: read CHECKCHECKSUMS
   before trusting writes of layouts RSS never made.

## UI

Decided 2026-12-19: stay with the browser UI (stdlib only); a native
window via the OS web view could be added later behind a build tag,
reusing the same page. RSS-UI.md describes RSS's screens.

## Never

- Tuning and alignment (warp, deviation, power bins): keep those in RSS.
  Getting them wrong takes the radio off frequency or over-deviates.
