// Command mrss works with Motorola Radius 1225 codeplugs without RSS.
package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/thatSFguy/modernize_Motorola_RSS/archive"
)

const usage = `usage:
  mrss info ARCHIVE...           serial, model, date and comment
  mrss dump ARCHIVE              the plain codeplug as hex
  mrss decrypt ARCHIVE OUT       write the plain 700-byte archive
  mrss encrypt PLAIN OUT [KEY]   scramble a plain archive as RSS would (KEY 1-255, default 0x5a)
`

func main() {
	if len(os.Args) < 3 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	args := os.Args[2:]
	var err error
	switch os.Args[1] {
	case "info":
		err = info(args)
	case "dump":
		err = dump(args)
	case "decrypt":
		err = decrypt(args)
	case "encrypt":
		err = encrypt(args)
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "mrss:", err)
		os.Exit(1)
	}
}

func load(p string) (*archive.Archive, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	a, err := archive.Decode(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", p, err)
	}
	return a, nil
}

func info(args []string) error {
	for _, p := range args {
		a, err := load(p)
		if err != nil {
			return err
		}
		in := a.Info()
		fmt.Printf("%s\n  serial  %s\n  model   %s\n  saved   %s\n  comment %q\n", p, a.Serial(), in.Model, in.Date, in.Comment)
	}
	return nil
}

func dump(args []string) error {
	a, err := load(args[0])
	if err != nil {
		return err
	}
	b := a.Codeplug[:]
	for o := 0; o < len(b); o += 16 {
		row := b[o:min(o+16, len(b))]
		txt := make([]byte, len(row))
		for i, c := range row {
			txt[i] = '.'
			if c >= 0x20 && c < 0x7f {
				txt[i] = c
			}
		}
		fmt.Printf("%03x: % x  %s\n", o, row, txt)
	}
	return nil
}

func decrypt(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("decrypt needs ARCHIVE and OUT")
	}
	a, err := load(args[0])
	if err != nil {
		return err
	}
	return os.WriteFile(args[1], a.Encode(0), 0o644)
}

func encrypt(args []string) error {
	if len(args) < 2 {
		return fmt.Errorf("encrypt needs PLAIN and OUT")
	}
	key := uint64(0x5a)
	if len(args) > 2 {
		var err error
		if key, err = strconv.ParseUint(args[2], 0, 8); err != nil || key == 0 {
			return fmt.Errorf("key must be 1 to 255")
		}
	}
	a, err := load(args[0])
	if err != nil {
		return err
	}
	return os.WriteFile(args[1], a.Encode(byte(key)), 0o644)
}
