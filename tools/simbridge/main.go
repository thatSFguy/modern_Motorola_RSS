// Command simbridge answers a VM's serial port as a simulated radio
// (radio.Sim), and logs every command, so Motorola's RSS can be watched
// reading and programming a model nobody has on the bench. The VM's COM
// port is a QEMU socket chardev (tools/rssvm/README.md).
//
//	go run ./tools/simbridge -sock archives/vm/com2.sock -log OUT.log ARCHIVE
//
// ARCHIVE is an RSS archive (or a plain 640-byte codeplug) loaded into the
// simulated radio; a GM300-family archive makes it a GM300. After each session (command 0x23) the radio's codeplug
// is saved as OUT.log.N.bin, so a write can be compared with its archive.
package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"github.com/thatSFguy/modern_Motorola_RSS/archive"
	"github.com/thatSFguy/modern_Motorola_RSS/gm300"
	"github.com/thatSFguy/modern_Motorola_RSS/radio"
)

var names = map[byte]string{0x21: "hello", 0x79: "read", 0x2e: "speed", 0x23: "bye", 0x59: "write"}

// image is the simulated radio's codeplug as it is now.
func image(sim *radio.Sim, gm bool) []byte {
	if gm {
		return append(sim.Peek(0xb600, 0x200), sim.Peek(0x7800, gm300.Size-0x200)...)
	}
	return sim.Peek(radio.CodeplugAddr, radio.CodeplugSize)
}

func main() {
	sock := flag.String("sock", "", "the VM's serial socket (QEMU chardev socket, server)")
	logPath := flag.String("log", "", "log file (default: stderr only)")
	raw := flag.Bool("raw", false, "also log every byte received, as hex")
	flag.Parse()
	if *sock == "" || flag.NArg() != 1 {
		log.Fatal("usage: simbridge -sock SOCKET [-log FILE] ARCHIVE")
	}
	b, err := os.ReadFile(flag.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	var cp [radio.CodeplugSize]byte
	var gm *gm300.Archive
	switch len(b) {
	case radio.CodeplugSize:
		copy(cp[:], b)
	case gm300.Size:
		if gm, err = gm300.Decode(b); err != nil {
			log.Fatal(err)
		}
	default:
		a, err := archive.Decode(b)
		if err != nil {
			log.Fatal(err)
		}
		cp = a.Codeplug
	}
	out := os.Stderr
	if *logPath != "" {
		if out, err = os.Create(*logPath); err != nil {
			log.Fatal(err)
		}
	}
	sim := radio.NewSim(cp)
	sim.AnySpeed = true
	if gm != nil { // where a GM300 keeps its image (docs/gm300/PROTOCOL.md)
		sim.Poke(0xb600, gm.Image[:0x200])
		sim.Poke(0x7800, gm.Image[0x200:])
	}
	session := 0
	start := time.Now()
	sim.Trace = func(cmd byte, addr uint16, data []byte) {
		name := names[cmd]
		if name == "" {
			name = fmt.Sprintf("unknown %#02x", cmd)
		}
		fmt.Fprintf(out, "%8.3f %-7s %04x %3d %s\n", time.Since(start).Seconds(), name, addr, len(data), hex.EncodeToString(data))
		if cmd == 0x23 && *logPath != "" {
			session++
			os.WriteFile(fmt.Sprintf("%s.%d.bin", *logPath, session), image(sim, gm != nil), 0o644)
		}
	}
	var c net.Conn
	for c == nil {
		if c, err = net.Dial("unix", *sock); err != nil {
			time.Sleep(time.Second)
		}
	}
	log.Printf("connected to %s; radio loaded from %s", *sock, flag.Arg(0))
	buf := make([]byte, 256)
	reply := make([]byte, 256)
	for {
		n, err := c.Read(buf)
		if err != nil {
			log.Fatal(err)
		}
		if *raw {
			fmt.Fprintf(out, "%8.3f raw     %s\n", time.Since(start).Seconds(), hex.EncodeToString(buf[:n]))
		}
		for _, x := range buf[:n] {
			sim.Write([]byte{x}) // one byte at a time, as RSS sends them
			for {
				m, _ := sim.Read(reply)
				if m == 0 {
					break
				}
				if _, err := c.Write(reply[:m]); err != nil {
					log.Fatal(err)
				}
			}
		}
	}
}
