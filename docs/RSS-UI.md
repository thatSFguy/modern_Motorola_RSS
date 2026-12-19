# The RSS user interface, to duplicate

Notes from driving RSS 3.2 in a scratch VM on 2026-12-18. The archive
was an `mrss narrow` edit of a bench M43DGC90J2AA. Screenshots are kept
outside git, in `archives/rss-screens/`. Each field's codeplug location
is given where it is known (see CODEPLUG.md); "?" means not yet decoded.

## Main window

Title "MOTOROLA Radius 1225 Series Radio Service Software". It has a
toolbar and a status bar with three panes: version ("Version 3.2"),
radio type ("Radius M1225"), and a message ("Archive Successful").

Menus (keyboard shortcuts in brackets):

| Menu | Items |
|---|---|
| File | Read Archive… [Ctrl+A], Save Archive… [Ctrl+S], Print Setup…, Exit, recent files (4) |
| View | Tool Bar ✓, Status Bar ✓, Computer Configuration… [F9], Radio Information… [F11] |
| Radio | Read [Ctrl+R], Program [Ctrl+P], Clone [Ctrl+L]; RadioWide… [F2], Battery Options… [F3], External Accessories… [F4], Mode… [F5], Signalling… [F6], Phone List… [F7], Scan [F8] |
| Service | Read Radio for Service; Transmit Power Calibration, Coarse Transmit Power Adjustment, Audio/Deviation Level Adjustment, Transmit Deviation Adjustment, Transmit Frequency Warp, Squelch Adjustment, Transmit Deviation Calibration, Blank Board Initialization; Tuning Wizard; Print Alignment Summary |
| Window, Help | |

Everything under Radio and Service stays greyed out until a radio or an
archive is loaded. Service items need a radio, not an archive. The new
tool leaves Service out (see ROADMAP "Never").

## Read Archive dialog

Shows Model, Customer and Date for the selected file; file list,
directories and drive. The filter "Mobile Files (M*.*)" lists only
names starting with M. A typed path opens any name (`a:\mnarrow`).

## Mode (F5): one channel per page

The mode list (1…n) is down the left. Keyboard ↑/↓ moves between modes.
Buttons: Close, Add, Delete, Copy, Print, Help.

| Group | Field | Values | Codeplug |
|---|---|---|---|
| Display Type | Alias / Default; alias drop-down | the alias table | byte 0 = 0x40 + alias index; Default: ? |
| Channel Spacing | 12.5kHz / 20/25/30kHz | | byte 13 bit 0x08 (**confirmed**) |
| RX | Frequency (MHz, 5 decimals, spin buttons) | | bytes 1–3, LO = RX + 44.85 MHz |
| RX | Squelch Type | CSQ, TPL, DPL, INV.DPL | bytes 7–10 ? |
| RX | Squelch Code | greyed out for CSQ | ? |
| RX | Signalling Sys | "None, #0" … | ? |
| | Copy → | copies RX settings to TX | |
| TX | Frequency, Squelch Type, Squelch Code, Signalling Sys | as RX | bytes 4–6; ? |
| | Phone Sys | "None, #0" | ? |
| Local/Distance | Local / Distance (greyed: set by option button C) | | ? |
| | TX Inhibit on Busy, X-Pand, Selcall Opt Board | check boxes | X-Pand maybe byte 12 bit 0x80 |
| Power | High / Low (greyed: set by option button A) | | ? |

## Radio Wide Configuration (F2)

- Option Button A, B, C and Scan Button: drop-downs. Bench values:
  Hi/Low Power, LCD BackLight, Local/Distance, Null/Opt Board Button.
- Unmute/Mute Type: AND/STD, AND/OR.
- Start Up Power: Low / Hi.
- Time Out Timer (s): 180; TOT Rekey Delay Enable; TalkAround CSQ
  (greyed); Handset Enable.
- Tabs: Mobile Options (Display Color Green/Amber; Maximum Channels 20/24),
  Portable Options (greyed on a mobile), Advanced Options.

## External Accessories (F4)

Acc External (General I/O), Acc Custom (No), Power-up Delay (s) 2.5,
External Mic. (External Mic. Audio), Rx Audio Output (Muted/De-emphasis),
Tx Flat Audio Input (Pre). A pin table for accessory pins 04, 06, 08, 09,
12 and 14, each with Function, Direction (Input/Output), Debounce (Off/…)
and Active Level (High/Low).

## Signalling Systems (F6)

A list of systems; each has a Type (DTMF/PHONE, QCII, Generic, MDC-1200).
The DTMF/PHONE page has Access and Deaccess codes, Sidetone, Short Sidetone,
Auto Monitor, Do Not Override BCL, Tx Tone Duration (ms, or Continuous),
Pretime (s), Pause Duration (s) and Tx Tone Interval (ms).

## Phone List (F7)

Numbered phone entries; Close, Add, Delete, Print, Help.

## Scan (F8)

It did not open for this radio: the scan button is not assigned to scan.

## What the new UI should keep

- One page per mode with the list beside it. RX and TX side by side, and
  a Copy RX→TX button. These are the things people edit most.
- Show the controls that a radio-wide setting overrides as greyed, with
  the reason (Power, Local/Distance).
- Open any archive by name. Don't filter on the M prefix.
- Leave out: Service/alignment, and the printing set-up.
