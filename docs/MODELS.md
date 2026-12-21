# Radius 1225 models

The format alone, one file per radio: [spec/](spec/README.md) (M1225, P1225,
R1225). This file records how it was found and proven.

What mrss knows about each model of the 1225 family, and how. Every fact
is marked:

- **CONFIRMED**: seen in an archive RSS 3.2 saved (byte for byte, in a
  test) or on RSS's screen.
- **FROM THE DLL**: read from 1225RSS.DLL (RSS 3.2, 2000-03-31) by static
  disassembly; RSS has not been seen doing it. Offsets are seg:offset as in
  ARCHIVE.md; DGROUP is segment 8.
- **GUESSED**: neither; said so to be checked.

No P1225, R1225 or UHF M1225 radio has been on the bench. Everything here
is about files; nothing has been read from or written to such a radio.

## What mrss does with each model

| Model | Files: show | Files: edit | Radio read/write |
|---|---|---|---|
| M1225 VHF M43DGC90J2AA | yes | yes | yes (tested on a radio) |
| M1225, other bands and the 4-channel E models (M33…, M34…, M44…) | yes | yes | refused (`read -untested` saves a read for a first test; so are model bytes mrss does not know, with `-model`) |
| P1225 (P93…, P94…) | yes | yes, except the Scan screen and the Scan/NuisDel button (not checked); no External Accessories, as in RSS | refused |
| R1225 (M43GRC…, M44GRC…, M03/M04GRC…) | yes | yes: modes, its Radio Wide and CWID; not External Accessories, Signalling or Copy (not checked); RSS greys Battery Options, Phone List and Scan | refused |

## How RSS tells the models apart (CONFIRMED)

By codeplug bytes 0x0A–0x0C, not by the model number in the archive
trailer. DEFINERADIO (seg3:176e) switches on them; the model table
(DGROUP 0x19d8, 28 bytes a row: byte 0x0C, a display index, byte 0x0B,
byte 0x0A, then far pointers to the model number, product, band label,
channel count and power range) maps them to the trailer's model number.
RSS's status bar shows "Radius P1225" or "Radius R1225" for archives
whose bytes say so, and it opened archives made by changing only these
bytes (and the trailer) of an M43 or an R1225 archive: an M44DGC90J2AA, an
M33DGC90J1AA and an M43GRC90C2AA. It then held them to the new model's
band.

| Byte | Meaning |
|---|---|
| 0x0A | Codeplug kind: 0x0C M1225 20/24 channels, 0x11 M1225 4 channels, 0x0E P1225 LED, 0x0D P1225 LCD, 0x0F R1225 |
| 0x0B | Model within the kind (the table below) |
| 0x0C | Product: '1' M1225, '2' P1225, '3' R1225 (RSS reads this byte first when it reads a radio: PROTOCOL.md) |

## The model table (FROM THE DLL)

"Band" is what RSS enforces (seg2:329c, picked by DEFINERADIO); "label"
is what RSS shows. They differ for some portables and repeaters: RSS
enforces the wider band.

| Model | 0x0A 0x0B 0x0C | Product | Label | Band enforced | Channels | Power (W) |
|---|---|---|---|---|---|---|
| M33DGC90J1AA | 0C 01 31 | M1225 | 136–160 | 136–160 | 20/24 | 10–25 |
| M43DGC90J2AA | 0C 02 31 | M1225 | 150–174 | 150–174 | 20/24 | 25–40 |
| M44DGC90J2AA | 0C 03 31 | M1225 | 450–474 | 450–474 | 20/24 | 25–40 |
| M44DGC90J4AA | 0C 04 31 | M1225 | 470–494 | 470–494 | 20/24 | 25–40 |
| M44DGC90J5AA | 0C 05 31 | M1225 | 490–514 | 490–514 | 20/24 | 25–35 |
| M33DGC90J2AA | 0C 0A 31 | M1225 | 150–174 | 150–174 | 20/24 | 10–25 |
| M34DGC90J2AA | 0C 0B 31 | M1225 | 450–474 | 450–474 | 20/24 | 10–25 |
| M43DGC90E2AA | 11 06 31 | M1225 | 150–174 | 150–174 | 4 | 25–40 |
| M33DGC90E2AA | 11 07 31 | M1225 | 150–174 | 150–174 | 4 | 10–25 |
| M44DGC90E2AA | 11 08 31 | M1225 | 450–474 | 450–474 | 4 | 25–40 |
| M34DGC90E2AA | 11 09 31 | M1225 | 450–474 | 450–474 | 4 | 10–25 |
| P94ZPC90A1AA | 0E 01 32 | P1225 LED | 136–160 | 136–160 | 2 | 1–5 |
| P93ZPC90A2AA | 0E 02 32 | P1225 LED | 150–174 | 150–174 | 2 | 1–5 |
| P94ZPC90A2AA | 0E 03 32 | P1225 LED | 450–470 | 450–470 | 2 | 1–4 |
| P94ZPC90A3AA | 0E 04 32 | P1225 LED | 470–494 | 470–494 | 2 | 1–4 |
| P94ZPC90A4AA | 0E 05 32 | P1225 LED | 490–514 | 490–514 | 2 | 1–4 |
| P93ZRC90A2AA | 0E 10 32 | P1225 LED | 150–174 | 150–174 | 2 | 1–5 |
| P94ZRC90A2AA | 0E 11 32 | P1225 LED | 450–470 | 450–470 | 2 | 1–4 |
| P94ZPC90C1AA | 0E 06 32 | P1225 LED | 136–160 | 136–160 | 16 | 1–5 |
| P93ZPC90C2AA | 0E 07 32 | P1225 LED | 150–174 | 150–174 | 16 | 1–5 |
| P94ZPC90C2AA | 0E 08 32 | P1225 LED | 450–470 | 450–470 | 16 | 1–4 |
| P94ZPC90C3AA | 0E 09 32 | P1225 LED | 470–494 | 470–494 | 16 | 1–4 |
| P94ZPC90C4AA | 0E 0A 32 | P1225 LED | 490–514 | 490–514 | 16 | 1–4 |
| P93ZRC90C2AA | 0E 12 32 | P1225 LED | 150–174 | 150–174 | 16 | 1–5 |
| P94ZRC90C2AA | 0E 13 32 | P1225 LED | 450–470 | 450–470 | 16 | 1–4 |
| P94ZPD90C1AA | 0D 0B 32 | P1225 LCD | 136–160 | 136–160 | 16 | 1–5 |
| P93ZPD90C2AA | 0D 0C 32 | P1225 LCD | 150–174 | 150–174 | 16 | 1–5 |
| P94ZPD90C2AA | 0D 0D 32 | P1225 LCD | 450–470 | 450–470 | 16 | 1–4 |
| P94ZPD90C3AA | 0D 0E 32 | P1225 LCD | 470–490 | 470–494 | 16 | 1–4 |
| P94ZPD90C4AA | 0D 0F 32 | P1225 LCD | 490–510 | 490–514 | 16 | 1–4 |
| P93ZRD90C2AA | 0D 14 32 | P1225 LCD | 150–174 | 150–174 | 16 | 1–5 |
| P94ZRD90C2AA | 0D 15 32 | P1225 LCD | 450–470 | 450–470 | 16 | 1–4 |
| M43GRC90C1AA | 0F 01 33 | R1225 | 136–162 | 136–160 | 16 | 25–50 |
| M43GRC90C2AA | 0F 02 33 | R1225 | 146–174 | 146–174 | 16 | 25–50 |
| M44GRC90C2AA | 0F 03 33 | R1225 | 444–474 | 444–474 | 16 | 25–45 |
| M44GRC90C4AA | 0F 04 33 | R1225 | 465–495 | 470–494 | 16 | 25–45 |
| M44GRC90C5AA | 0F 05 33 | R1225 | 490–520 | 490–514 | 16 | 25–45 |
| M03GRC90C2AA | 0F 06 33 | R1225 | 146–174 | 146–174 | 16 | 1–10 |
| M04GRC90C2AA | 0F 07 33 | R1225 | 444–474 | 444–474 | 16 | 1–10 |

Notes:

- The channel count is DEFINERADIO's (global 0x58): for 0x0C mobiles
  (20 or 24) from Radio Wide's maximum channels, else fixed. RSS's
  product strings call the 0x11 mobiles "4CH-M1225".
- Three 136–160 MHz portables are listed as P94… (the others' third
  character is 3 for VHF, 4 for UHF). That is the DLL's text.
- Band 7 (420–525) and band 8 (100–300, DEFINERADIO's fallback for bytes
  it does not know) belong to no model.
- Out of band: RSS refused 446.000 MHz on an M34DGC90E2AA with "not within
  this radio's frequency range" (CONFIRMED). mrss refuses outside the band
  for every model except the VHF M1225s, where it keeps taking 136–174 MHz
  (with a warning outside the band) as before.

## Synthesizer words

All models use the fractional word in CODEPLUG.md for transmit, and all
but the R1225 for receive.

- **Prescaler** (FROM THE DLL, seg2:1e2e; CONFIRMED for 4, 8 and 12): RSS
  picks P by the synthesized frequency f: P 1 below 70 MHz, 4 (bit 19 set)
  below 180, 8 below 321.6, 12 below 600, else 16. Decoding maps bit 19
  through the band's nibble pair (0x48 on VHF, 0xCC on UHF: seg2:329c,
  seg2:27fc), so on UHF P is 12 either way, and RSS stores bit 19 clear.
- **A and B** (FROM THE DLL, seg2:1ee2; CONFIRMED on UHF): with
  q, r = (k + 6) div P, (k + 6) mod P, k = floor(f / reference):
  B = 16 − r, A = 33 − q; when r = 0, B = 16 − P and A = 34 − q. For
  P = 4 and 8 this is the formula mrss used before.
- **Receive LO** (CONFIRMED): VHF LO = RX + 44.85 MHz; UHF LO = RX −
  44.85 MHz (seg2:2b5f adds or subtracts by band). CHANGEIF (seg3:16d2)
  can also set 45.1 or 45.15 MHz (FROM THE DLL); no archive seen needs it.
- **Reference and step**: chosen as for the VHF M1225 (pickRef); every
  UHF word on hand re-encodes to the same bytes (CONFIRMED, below).

### R1225 receive word: integer-N (CONFIRMED)

RSS shows 450.00000 MHz for the R1225 training archive's receive word
01 FA 70, which the fractional formula reads as 344.78 MHz. The DLL has a
second word format (decoder seg2:2904 → seg2:2b8a, encoder seg2:2278),
used for the receive word when the synthesizer's field 0x36 is 1:

    bits 23–22  step code: 6.25, 5, 3.75, 2.5 kHz
    bit  20     prescaler: 64 when set, 128 when clear
    bits 18–8   N (11 bits)
    bits 7–1    A
    bits 21, 19, 0: kept from the old word

    LO = (N × P + A) × step
    VHF: LO = RX + 44.85 MHz, P = 64; UHF: LO = RX − 44.85 MHz, P = 128

The step is the first of 6.25, 5, 3.75, 2.5 kHz that divides the LO;
A = (LO/step) mod P, N = (LO/step) div P. RSS saves of an R1225 UHF
(M44GRC90C2AA, 4 retunes) and of an archive changed to an R1225 VHF
(M43GRC90C2AA, 2 retunes) match mrss byte for byte, byte 13 included.
Where the DLL sets field 0x36 was not found; mrss sets it for every R1225.
CONFIRMED for all seven R1225 models: RSS saves of bases changed to
M43GRC90C1AA, M44GRC90C4AA/C5AA and M03/M04GRC90C2AA (2026-12-20, 24
retunes) match mrss byte for byte too.

### VCO steering codes

Byte 11 bits 0–2 (and byte 13 bits 0–2 for the talkaround entry) hold a
code from a table per band (DGROUP 0x216–0x626, chosen at seg2:2d86): ten
ranges, codes 0 0 1 2 3 4 5 6 7 7.

| Band | Ranges (MHz) | How sure |
|---|---|---|
| 136–160 | 131.0, 133.6, 137.2, 140.8, 144.4, 148.0, 151.6, 155.2, 158.8, 162.41, 170.0 | CONFIRMED (codes 3 and 7, M33DGC90J1AA) |
| 150–174 | 145.0 … 176.41, 184.0 (the M43's) | CONFIRMED |
| 450–470, 450–474 | 445.0, 447.6, 451.2, 454.8, 458.4, 462.0, 465.6, 469.2, 472.8, 476.41, 484.0 | CONFIRMED (UHF M1225 saves) |
| 470–494 | 465.0 … 496.41, 504.0 (450 table + 20) | FROM THE DLL |
| 490–514 | 485.0, 497.6 … 526.41, 524.0 (the last range is empty in the DLL) | CONFIRMED (code 4, M44DGC90J5AA) |
| R1225 146–174 | 140, 144, 148 … 172, 176.81, 180.8 | FROM THE DLL |
| R1225 444–474 | 445.0 (empty), 441.85, 446.15, 450.45 … 476.25, 480.5 | CONFIRMED (TX codes 4 and 7) |

### R1225 byte 13: receive band select

On the R1225, RSS rewrites bits 0–2 of byte 13 when the receive frequency
changes (CONFIRMED, 70 RSS saves of all seven R1225 models,
tools/rssvm/batch_rxedge.py):

| Band | 1 | 2 | 4 |
|---|---|---|---|
| 444–474 (M44GRC90C2AA, M04GRC90C2AA) | below 454.000 | 454.000 to 464.000 | above 464.000 |
| 146–174 (M43GRC90C2AA, M03GRC90C2AA) | below 154.000 | 154.000 to 164.000 | above 164.000 |
| 136–160, 470–494, 490–514 (M43GRC90C1AA, M44GRC90C4AA, M44GRC90C5AA) | never | never | always |

Each edge is bracketed 5 kHz apart (153.995/154.000, 164.000/164.005,
453.995/454.000, 464.000/464.005). The rule is not in the DLL's data; the
EXE (Visual Basic) probably computes it.

RSS refused 455.00375 MHz as an R1225 receive frequency: "must be an even
multiple of 6.25 kHz, 5 kHz, or 3.75 kHz" (CONFIRMED; its transmit took
473.9975, a 2.5 kHz multiple). mrss does not yet refuse 2.5 kHz receive
frequencies on the R1225.

## Screens that differ (CONFIRMED, RSS 3.2 screenshots)

- **M1225, every band**: the same Mode screen as the M43 (RX/TX
  frequency, squelch, signalling, Phone Sys, Local/Distance, TX inhibit,
  X-Pand, Selcall, Power).
- **P1225**: Mode adds Channel Type (Scan / Conventional; not on the
  2-channel A models), Auto Power Adjust, VOX and Battery Saver, and drops
  Local/Distance. RSS has a Battery Options screen (F3: battery type,
  battery offset, low battery, VOX side voice, per the EXE's labels).
  Saving a P1225 with a phone list but no DTMF/Phone system on a mode, RSS
  warns that the phone repertoire will not work, as it does for the M1225.
- **R1225**: Mode shows a two-character Alias text box instead of Display
  Type, a per-mode Time Out Timer, no Phone Sys and no Local/Distance; TX
  Inhibit is greyed. Its Radio Wide is its own (below). The EXE also
  names gain and knockdown settings; RSS 3.2 showed no field for them.

The mode record is 15 bytes on the M1225 and P1225 and 16 on the R1225
(below). Bytes 1–12 hold the same frequency and squelch fields on all of
them, except the R1225's receive word (integer-N, above) and its RX TPL
constant (below).

## P1225 settings (CONFIRMED, RSS 3.2 saves, 2026-12-20)

One change per save of a P94ZPD90C2AA (LCD, 16 channels) and a
P93ZRC90A2AA (LED, 2 channels), tools/rssvm/batch_p1225.py.

Mode record (15 bytes, as on the M1225 otherwise):

| Field | Where | Values |
|---|---|---|
| Battery Saver | byte 11 bits 4–5 | 0 Off, 1 Short, 2 Medium, 3 Long. The M1225's Local/Distance bit (0x10) is part of it: a portable has no Local/Distance |
| VOX | byte 13 bit 0x20 | |
| Channel Type Scan | receive word EE EE EE, transmit word FF FF FF | a Scan mode has no frequencies. RSS wants at least one Conventional mode |
| Auto Power Adjust | not found | greyed on every P1225 tried |

With Battery Saver on, RSS clears TX Inhibit on Busy (byte 12 bit 0x80) and
greys it.

Battery Options (F3), byte 0x59, and a threshold table:

| Field | Where | Values |
|---|---|---|
| Battery Status Indicator | 0x59 bit 0x80 | |
| Low Battery | 0x59 bits 0x40 (light), 0x08 (tone) | Off, Light, Tone, Lght/Tone |
| Battery Type | 0x59 bits 4–5 | 0 NiCad, 1 FM NiCad, 2 NiMH, 3 FM NiMH |
| Battery Offset | 0x59 bits 0–1 | 0.0, 0.05, 0.10, 0.15 V |

Changing the Battery Type also writes bytes 0x52, 0x53, 0x55, 0x56 and
0x58, the same on both portables:

| Type | 0x52 | 0x53 | 0x55 | 0x56 | 0x58 |
|---|---|---|---|---|---|
| NiCad | 7A | 6D | 7E | 74 | 92 |
| FM NiCad | 6D | 63 | 79 | 72 | 91 |
| NiMH | 7B | 6E | 81 | 75 | 92 |
| FM NiMH | 6E | 64 | 7C | 73 | 91 |

(Motorola's LED training archives hold 80 6D 83 6D 93 for NiCad; RSS
writes the row above when NiCad is chosen.) All in the header block: its
check byte 0x6B is fixed as for Radio Wide.

Radio Wide (F2) on a portable differs from the mobile's:

- Option buttons A, B, C (0x3F–0x41) have their own list: Null/Opt Board
  Button 0x00, Talkaround 0x09, Opt Board Disable 0x0E, Volume Set 0x04,
  Mon/VolSet 0x83, Hi/Low Power 0x12, Tight/Loose Squelch 0x11, Nuisance
  Delete 0x06, Scan/NuisDel (not found: RSS wants two Conventional modes
  first, and the save in the VM did not take; to do), Mem
  0x0D.
- VOX SideVoice: 0x42 bit 0x01, set for Beep Side, clear for Voice Side
  (on the mobile that bit is 24 channels).
- Accessories: 0x46 bits 4–5, 0 Auto Sense, 1 Speaker Mic, 2 Headset Only
  (on the mobile, 0x46 bit 0x20 is Handset).
- Mobile Options (start-up power, display colour, channels, handset) are
  greyed; the Auto Power Adjust threshold and timer too.
- Advanced Options are the mobile's.


mrss uses all of these (codeplug: Battery, SetScanChannel, ModeOptions'
VOX and BatterySaver, RadioWide's portable fields; `mrss options`,
`battery`, `scanchannel`, `radiowide`, and the UI). TestP1225MatchesRSS
replays 33 of the saves and gets RSS's codeplug byte for byte
(MRSS_RSS_MODELS). Not done on a portable: the Scan (F8) screen (RSS ties
it to the Scan/NuisDel button; its bytes are unchecked), the Scan/NuisDel
code, Auto Power Adjust. RSS greys External Accessories (F4) on a
portable, so mrss refuses it there; on the R1225 it is Battery Options
(F3) that RSS greys.

## R1225 settings (CONFIRMED, RSS 3.2 saves, 2026-12-20)

One change per save of Motorola's R1225 training archive (M44GRC90C2AA),
tools/rssvm/batch_r1225.py; TestR1225MatchesRSS replays 51 of them and
gets RSS's codeplug byte for byte (MRSS_RSS_MODELS).

**Mode record: 16 bytes.** RSS's Add moved the used end by 16, and byte
15 is 0 in every save (kept). The rest:

| Field | Where | Values |
|---|---|---|
| Alias | byte 0 | two BCD digits; RSS's box takes digits only, a missing second digit is 0 ("7" is 70), a blank one 00 |
| Time Out Timer | byte 14 | seconds, 0–255 |
| X-Pand, Power | byte 11 bits 0x40, 0x80 | as the M1225 |
| Spacing, DPL | as the M1225 | 12.5 kHz byte 13 bit 0x08; TX DPL as the M1225 |
| RX TPL | bytes 7–8 | round(525000 / tone), not 496800: a save for each of the 42 tones fits it. Byte 12 type and byte 11 bit 0x08 as the M1225 |
| TX TPL | bytes 9–10 | round(175000 / tone): a third of the RX constant, as the M1225's 165600 is of 496800 (67.0, 136.5, 254.1 Hz) |

Both lists end with 254.1 Hz (0Z); mrss's lacked it until these saves. TX
Inhibit on Busy is greyed; there is no Local/Distance, Phone Sys or
alias table. Add copies mode 1 and gives it its number as its alias (02).
Delete: the modes that move up take their new number as their alias (a
mode 2 with alias 45 became mode 1 with alias 01); what happens to the
modes before the deleted one was not tried, and mrss leaves them.

**Radio Wide (General Options).** The mobile's header bytes, other
meanings:

| Field | Where | Values |
|---|---|---|
| Power Up Mode | 0x42 bit 0x80 | Monitor |
| Courtesy Over Beep | 0x42 bit 0x40 | |
| Unmute/Mute | 0x42 bit 0x20 | AND/STD |
| Operation Mode | 0x42 bits 0–2 | 0 Base-Station, 1 Uni-Directional, 2 Bi-Directional, 3 Linked, 4 Repeater w/Ext Controller |
| Repeater Hang Time | 0x43 bits 0–2 | 0–7 s (0x43 is the mobile's time-out timer) |
| CWID Signalling | 0x43 bit 0x20 | adds the CWID area |
| Permanent On-Hook | 0x43 bit 0x10 | |
| Repeater Audio Mode | 0x46 bit 0x80 | Flat; clear is EIA |
| Handset Enable | 0x46 bit 0x20 | |
| Internal Speaker Mute | 0x46 bit 0x10 | |
| Flat Tx DPL Polarity | 0x47 bit 0x01 | |
| RPT EN Button | 0x3F | 0x00 Null/Opt Board Button, 0x05 Repeater Enable |
| Opt Board Type | 0x5A | the M1225's codes |

Base-Station also sets 0x53 (the accessory power-up delay) to 0; leaving
it sets 9 (0.15 s). The OPT Button is greyed.

**CWID Signalling** (a second tab while CWID is ticked): RSS adds 15 bytes
at the used end, address slot 0x67 points to them, and they go again when
CWID is cleared.

| Byte | Field |
|---|---|
| 0 | 0x80 interval 15 min (clear: 10); 0x40 interruptible by PTT; bits 4–5 frequency 750/1000/1250/1500 Hz; 0x08 internal speaker muted; 0x04 PL strip; bits 0–1 operation, 1 Always, 2 Only w/Rep Activity |
| 1 | 0x20 in every save (kept) |
| 2–13 | the CWID, 12 characters: text then FF; all spaces when empty. RSS cut a longer one to 12 |
| 14 | check: the 15 bytes sum to zero |

RSS's defaults: F2 20, then spaces (1500 Hz, only with repeater activity,
15 minutes, unmuted, interruptible).

## Proof

- `TestModelsMatchRSS` (MRSS_RSS_MODELS): RSS 3.2 saves, each one mode
  retuned from a base archive; mrss's SetFreq must give the same codeplug
  from 0x13 to the end (77 saves). UHF M1225 (M34DGC90E2AA, M44DGC90J2AA,
  M44DGC90J5AA), VHF M1225 (M33DGC90J1AA), P1225 (P94ZPD90C2AA, P93ZRC90A2AA), and all
  seven R1225s.
- `TestWordsRoundTrip` (MRSS_ARCHIVES, MRSS_RSS_ARCHIVES, MRSS_RSS_MODELS):
  every receive and transmit word in every archive on hand re-encodes to
  the stored bytes: the bench M43s, RSS saves of a real UHF M44DGC90E2AA,
  and Motorola's training archives shipped with RSS (M1225 UHF, three
  P1225s, an R1225). Words outside the model's band are skipped: one
  P1225 training archive holds 237.05/309.95 MHz on a VHF portable,
  which RSS shows but would not store.
- `TestR1225RxWord`, `TestR1225RxSelect` (no env var: run in `make
  check`): R1225 receive words and byte 13 values from those saves,
  copied as numbers, including both sides of every edge.
- `TestReadRefusesUntested`, `TestWriteRefusesUntested`,
  `TestUIRefusesUntested` (cmd/mrss, the radio simulator): `mrss read`,
  `mrss write` and the UI refuse a model not tried on a radio, before
  writing anything; `read -untested` saves the read. `TestReadRefusesUnknown`:
  model bytes mrss does not know are refused the same way (`read -untested
  -model M` saves them; the UI has no override).
- `TestP1225MatchesRSS`, `TestR1225MatchesRSS` (MRSS_RSS_MODELS): one
  change per RSS save of a training archive, made again through mrss,
  gives RSS's codeplug from 0x13 on (33 P1225 and 51 R1225 saves).
  `TestTonesMatchRSS`: every RX TPL tone on the R1225 and 20 on the
  M1225, and three TX tones on the R1225 (68 saves).
- `TestUIRepeater`, `TestRepeaterCLI` (cmd/mrss, a synthetic VHF R1225):
  aliases, timers, Radio Wide and CWID through the UI and CLI, Add and
  Delete, and the refusals.
- `TestUHFSynth`: a synthetic UHF M1225 with FRS/GMRS channel 1; RSS
  stored 82 64 91 for a 462.5625 MHz receive frequency.

## What a radio must show (before mrss reads or writes these models)

- Read: RSS sends every model the M43's commands (PROTOCOL.md, against a
  simulated radio, 2026-12-20). Still to see on a real radio: what it
  answers at 0x103F, and that `mrss read -untested` matches RSS's read of
  it byte for byte.
- Write: against the simulator RSS writes 0x2DBA–0x2FFF for every model,
  after the same "verifying radio" reads, as for the M43. Still to see:
  that a real radio of each kind accepts the write and reads back the
  same; mrss refuses until then.
- The P1225's and R1225's own Mode fields, by the one-change-per-save
  method.
