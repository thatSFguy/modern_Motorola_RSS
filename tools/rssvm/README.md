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
