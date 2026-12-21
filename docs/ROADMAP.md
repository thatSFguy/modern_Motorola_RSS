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

1. On a radio: check a new mode, a squelch tone and the scan list.
2. RSS checks each block's sum and nothing else (docs/CODEPLUG.md,
   CHECKCHECKSUMS), but the radio may check more: try a layout RSS never made
   on a spare radio before trusting it.
3. Other models and families: docs/MODELS.md (P1225, R1225, other M1225
   bands), docs/gm300/ (GM300 family: files done, needs a radio) and the
   CDM750/1250 (not started: needs its CPS to compare with).

The GM300's other signalling types (Select V, DTMF-Phone, QCII, DTMF, STAR)
can be decoded without a radio, from a codeplug that uses them opened in RSS.

## Other people's programmers for nearby Motorola radios

Read on 2026-12-21. Neither covers a radio mrss does.

- [ardurib](https://github.com/dankar/ardurib) (MIT): the GM900 VHF, by an
  Arduino on the radio's SB9600 bus. Another bus, other frames; its author
  says the GM300, M10, M120 and M130 are a different family. An mrss GM900
  would need that hardware, or a RIB with a busy line.
- [MCprog](https://github.com/dg1yfe/MCprog) (GPL-3: take facts, not code):
  the MC micro and the Radius M110 (not our M10/M120). Digits are '0'+n as
  ours, the rest differs: 1200 baud, odd parity, other commands, no check
  byte.

Worth having in mind when a GM300 or a new 1225 is first on the cable:

- Those radios answer only with RTS on and DTR **off**. The 1225 cable works
  with both on; if a GM300 stays silent, try DTR off before anything else.
- After an error some answer nothing more until switched off and on.
- An address past the end can return data from the start instead of an error:
  a read that "works" there proves nothing.
- Their EEPROM writes took up to 60 ms a byte. mrss's 16-byte frames would
  still fit its 1.5 s wait for an answer; longer frames would not.

## UI

Decided 2026-12-19: stay with the browser UI (stdlib only); a native
window via the OS web view could be added later behind a build tag,
reusing the same page. RSS-UI.md describes RSS's screens.

## Never

- Tuning and alignment (warp, deviation, power bins): keep those in RSS.
  Getting them wrong takes the radio off frequency or over-deviates.
