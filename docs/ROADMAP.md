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
power, Local/Distance), the Scan screen, External Accessories, the
Phone List and Signalling (DTMF/PHONE systems, Phone Sys). Every RSS
screen that works without an option board is covered. Read and write work on Linux
and Windows. The UI opens the browser on start, and starts with no
arguments (double-click). Releases: pushing a v* tag runs
.github/workflows/release.yml, which builds Windows, macOS and Linux
binaries and publishes them; macOS serial (radio/port_darwin.go) builds but
has not been tried on a Mac.

## Next

1. On the radio: check a new mode, a squelch tone and the scan list on the
   bench radio.
2. RSS checks each block's sum and nothing else (docs/CODEPLUG.md,
   CHECKCHECKSUMS), but the radio may check more: try a layout RSS never made
   on the bench radio before trusting it.
3. Other models and families: docs/MODELS.md (P1225, R1225, other M1225
   bands), docs/gm300/ (GM300 family) and the CDM750/1250 (not started).

## UI

Decided 2026-12-19: stay with the browser UI (stdlib only); a native
window via the OS web view could be added later behind a build tag,
reusing the same page. RSS-UI.md describes RSS's screens.

## Never

- Tuning and alignment (warp, deviation, power bins): keep those in RSS.
  Getting them wrong takes the radio off frequency or over-deviates.
