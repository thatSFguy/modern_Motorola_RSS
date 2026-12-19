# Modernize Motorola RSS

A modern, cross-platform replacement for Motorola's **Radius 1225 Series
Radio Service Software** (RSS 3.2, 2000). That is the 16-bit Windows program
that programs the M1225 mobile, the P1225 portable and the R1225 repeater.
Today it only runs in a Windows 98 VM, such as 86Box with the serial port
passed through.

The goal is one Go program, standard library only, that reads a radio,
shows and edits its channels and options, writes it back, and opens and saves
RSS's own archive files, so the two stay interchangeable.

## Status

| Piece | State |
|---|---|
| RSS archive files: unscramble, rescramble, header checksum | **Done**: `archive/`. All 13 archives RSS saved on the bench decode, and re-encode byte for byte |
| Codeplug: modes, RX/TX frequencies, aliases, block checks (M43 VHF) | **Done**: `codeplug/`. Every bench mode decodes to its known frequency; see docs/CODEPLUG.md |
| Channel spacing per mode (12.5 vs 25 kHz) | Read and set (`mrss narrow`/`wide`). The bit is inferred; confirm in RSS before writing a radio |
| Squelch codes, power, buttons, the 0x5A block | Not decoded |
| Serial protocol: read and write the radio | Not started. In 1225RSS.DLL: READRADIO, READCODEPLUGBLOCK, WRITERADIO |
| Editing, then writing a radio | Not started |

## Try it

    make build
    ./mrss info  MM-RADIO
    ./mrss show  MM-RADIO
    ./mrss narrow MM-RADIO MM-NARROW 11 12 13   # by number or alias

Until this tool talks to radios, the loop is: read the radio in RSS and
save an archive; edit it with mrss; open the result in RSS, check it,
and write it to the radio from RSS.

## Where the knowledge comes from

All of it comes from reading `1225RSS.DLL`, the C part of RSS; `1225.EXE`
is Visual Basic 4 and holds only the screens. Byte layouts are checked
against archives that RSS saved from real radios. None of Motorola's files
are in this repo, and none should be added: bring your own copy of RSS to
compare against.
