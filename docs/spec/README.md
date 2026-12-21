# Radio specifications

One reference per radio: what identifies it, its limits, its archive file
and codeplug byte by byte, how it talks on the programming cable, what mrss
does with it, and what is still unknown.

| Radio | Spec | Files | Radio read/write |
|---|---|---|---|
| Radius M1225 mobile | [M1225.md](M1225.md) | read and edited | M43DGC90J2AA only |
| Radius P1225 portable | [P1225.md](P1225.md) | read and edited | not tried |
| Radius R1225 repeater | [R1225.md](R1225.md) | read and edited | not tried |
| Radius GM300 mobile | [GM300.md](GM300.md) | read; edited in the Go package only | protocol unknown |

[1225-common.md](1225-common.md) holds what the three 1225 radios share: the
archive file, block scheme, synthesizer words, tones and serial protocol.

These specify the radios' **data and programming**, as found from the RSS
programs and from real codeplugs. They do not cover RF performance, size or
wiring beyond the accessory pins RSS configures: see Motorola's service
manuals. Tuning and alignment data is marked where it is thought to be, and
never edited.

The specs state results. How each was established, with the saves and
tests behind it, is in ../CODEPLUG.md, ../MODELS.md, ../PROTOCOL.md and
../gm300/. Marks used here:

- no mark: **confirmed**, in files RSS saved, on its screens or on a radio
- **(DLL)** / **(EXE)**: read in Motorola's program; not seen happening
- **(inferred)**: fits everything seen, not proven
- **?**: unknown. mrss carries unknown bytes through unchanged.

Offsets are hexadecimal, from the start of the plain (unscrambled) image.
Multi-byte numbers are big-endian. "Sums to 0" is the 8-bit sum, modulo 256.
`TestSpecTables` (codeplug and gm300) checks the model, tone, DPL and
accessory tables against the code.
