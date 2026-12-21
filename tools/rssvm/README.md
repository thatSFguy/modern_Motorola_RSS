# rssvm: RSS 3.2 in a VM, as an oracle

mrss learns the codeplug by making RSS save it: open a base archive in RSS,
change one setting, save, diff (`mrss dump`), then check that mrss makes
the same bytes (`MRSS_RSS_ARCHIVES=... go test ./codeplug`).

Nothing of Motorola's is here. Set up once, in the gitignored archives/vm:

    V=archives/vm; mkdir -p $V/qemu && cd $V/qemu
    apt-get download qemu-system-x86 qemu-system-data qemu-system-common \
      libpmem1 libfdt1 librdmacm1t64 libibverbs1 libslirp0 libaio1t64 liburing2 \
      libndctl6 libdaxctl1 libnl-3-200 libnl-route-3-200 seabios ipxe-qemu
    for f in *.deb; do dpkg-deb -x "$f" root; done
    # win98.vhd: from the RSS download (win98.m1225.tgz), as $V/win98.vhd
    # floppy.img: a FAT12 floppy with the base archives (addfloppy.py)

Then `tools/rssvm/boot.sh &`, wait about 90 s, `python3 -I tools/rssvm/vm.py "start()"`.
Keep the saved archives in archives/rss-oracle, not /tmp: a reboot loses them.

The floppy's root folder holds 224 files at most; RSS then cannot save,
and says nothing. The batches call `floppy.make_room()` before each save,
which swaps in a pruned copy (bases and files not yet copied out) over
QMP and keeps the full image as `r1225-full-<time>.img`. A save that does
not reach the floppy stops the batch (`check()`). `make check-tools` tests
this on a made-up image, without a VM (needs python3 and 7z).

`batch_m1225.py` makes every save that `MRSS_RSS_ARCHIVES` needs beyond the
bases: about 80, 35 s each. Two VMs can share the work:

    V2=$PWD/archives/vm2; mkdir -p $V2; ln -s ../vm/qemu ../vm/win98.vhd $V2/
    cp archives/vm/floppy.img $V2/floppy.img; cp archives/vm/floppy.img $V2/m1225.img
    RSSVM=$V2 tools/rssvm/boot.sh &

## RSS against a simulated radio

RSS talks to the radio on COM2. Boot with COM2 on a socket:

    tools/rssvm/boot.sh -chardev socket,id=c2,path=archives/vm/com2.sock,server=on,wait=off \
      -serial null -serial chardev:c2 &

The VM's Windows has no COM ports under QEMU (it was installed on 86Box,
whose BIOS listed them): RSS then says "Computer Communication Port is not
active". Once per boot, run Add New Hardware (`control sysdm.cpl,Add New
Hardware` from Start > Run), answer that the device is not in the list and
let Windows search; it finds both Communications Ports. Skip every file it
asks for from the Windows 98 CD, and let it restart. The disk is a
snapshot, so this lasts until QEMU exits.

Then load a codeplug into the simulated radio and let RSS read and program
it (logs in archives/simcap):

    tools/rssvm/simradio.sh NAME ARCHIVE      # one model, by hand: Ctrl+R, Ctrl+P
    python3 -I tools/rssvm/simbatch.py NAME=ARCHIVE ...   # several, unattended
    python3 -I tools/rssvm/simsummary.py BASE.log NAME.log ...

Results: docs/PROTOCOL.md, "Other models, against a simulated radio".
Nothing reaches a real radio: COM2 is only the socket.
