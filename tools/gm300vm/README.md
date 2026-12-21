# gm300vm: the GM300 RSS in a DOS VM, as an oracle

mrss learns the GM300 codeplug by making the GM300 RSS (R05.00.00, DOS) save
it, as tools/rssvm does for the 1225 RSS. Findings: docs/gm300/CODEPLUG.md;
test: `MRSS_GM300_ORACLE=$PWD/archives/gm300-oracle go test ./gm300`.

Nothing of Motorola's is here. Set up once, in the gitignored archives/gm300vm:

- QEMU: the copy unpacked for the 1225 VM (tools/rssvm/README.md).
- `FD13LITE.img`: from freedos.org's FD13-LiteUSB.zip. It boots live; the
  disk is a snapshot, so nothing is installed or written to it.
- `rss/`: a copy of the GM300 RSS folder. It is drive D:, writable through
  QEMU's virtual FAT; do not change files there while the VM runs.

Then:

    tools/gm300vm/boot.sh &
    python3 -I tools/gm300vm/gm.py "start()" "screen()"

`start()` gets past the FreeDOS installer and starts the RSS. The QMP socket
takes one client at a time: do not read the screen while a batch runs.

A second VM can run a second batch: copy the folder, and set `GM300VM` to
the copy for both commands.

To watch RSS read a radio, wire its COM2 (its saved setup) to a simulated one:

    tools/gm300vm/boot.sh -serial null -serial chardev:s0 \
      -chardev socket,id=s0,path=$GM300VM/com2.sock,server=on,wait=off &
    go run ./tools/simbridge -sock $GM300VM/com2.sock -log OUT.log ARCHIVE

then F3, F2 (READ Radio) from the main menu. Findings: docs/gm300/PROTOCOL.md.

## Scripts

- `gm.py`: screen reading (VGA text memory), keys, and RSS steps: load an
  archive, save one into a folder of its own (`save_to`), open a screen,
  `exp()` to save one change and log it to archives/gm300-oracle/log.jsonl.
- `batch_*.py`: one change per save, per screen.
- `batch_modes.py`: many modes in one save, scan lists, and copying, moving
  and deleting modes; logs every mode's screen. `batch_signal.py`,
  `batch_signal2.py`: the signalling screens. `batch_refs.py`: what those
  operations and Priority 2 do to the settings that name a mode.
  `probe_wide.py`: the limits of the signalling timers (saves nothing). `batch_models.py`: other models and bands, opened from
  altered copies of the sample.
- `variants.py`, `probe_mode.py`, `probe_report.py`: reverse mapping (step
  4.2): change one byte of the mode record in a copy, fix its checksum,
  open each in RSS and read what its screen shows.
- `cpdiff.py`: which plain bytes differ between two saves.

## Rules

- Never press F2 SERVICE on the main menu (alignment), nor F8 (PROGRAM
  Radio) on the GET/SAVE menu. The scripts wait for each screen before a key.
- RSS saves under the radio's serial: save into a separate folder each time
  (`save_to`). Each folder RSS reads needs a copy of GM300.DBF, or RSS
  says it is empty.
- Two fields can share a row. `goto()` checks the column, and `exp()` logs
  the screen as saved: compare that text with the change you meant.
- A save needs an empty folder in rss/E, made before the VM boots.
- RSS runs out of DOS memory after about 40 loads; the batches restart it
  every 20.
- Saved archives carry the sample radio's serial: they stay in archives/.
