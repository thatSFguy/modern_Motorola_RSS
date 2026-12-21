package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/thatSFguy/modern_Motorola_RSS/gm300"
)

// gm300Cmd runs the commands that work on GM300-family archives (info, show,
// dump, decrypt, encrypt and gm300Edits) when their first file is one. It reports false
// for anything else, which then goes to the 1225 code as before.
func gm300Cmd(cmd string, args []string) (bool, error) {
	if len(args) == 0 {
		return false, nil
	}
	if st, err := os.Stat(args[0]); err != nil || st.Size() != gm300.Size {
		return false, nil
	}
	load := gmLoad
	if f := gm300Edits[cmd]; f != nil {
		if len(args) < 2 {
			return true, fmt.Errorf("%s needs ARCHIVE and OUT", cmd)
		}
		return true, gmEdit(args[0], args[1], func(a *gm300.Archive) error { return f(a, args[2:]) })
	}
	switch cmd {
	case "info", "show", "dump", "decrypt", "encrypt":
	default:
		return false, nil
	}
	switch cmd {
	case "info":
		for _, p := range args {
			a, err := load(p)
			if err != nil {
				return true, err
			}
			fmt.Printf("%s\n  family  GM300 (GM300 RSS: GM300, M10, M120, M130, GR300)\n  serial  %s\n", p, a.Serial())
		}
		return true, nil
	case "show":
		a, err := load(args[0])
		if err != nil {
			return true, err
		}
		return true, gmShow(a)
	case "dump":
		a, err := load(args[0])
		if err != nil {
			return true, err
		}
		hexDump(a.Image[:])
		return true, nil
	case "decrypt":
		if len(args) != 2 {
			return true, fmt.Errorf("decrypt needs ARCHIVE and OUT")
		}
		a, err := load(args[0])
		if err != nil {
			return true, err
		}
		return true, os.WriteFile(args[1], a.Encode(0), 0o644)
	default: // encrypt
		if len(args) < 2 {
			return true, fmt.Errorf("encrypt needs PLAIN and OUT")
		}
		key := uint64(0x5a)
		if len(args) > 2 {
			var err error
			if key, err = strconv.ParseUint(args[2], 0, 8); err != nil || key == 0 {
				return true, fmt.Errorf("key must be 1 to 255")
			}
		}
		a, err := load(args[0])
		if err != nil {
			return true, err
		}
		return true, os.WriteFile(args[1], a.Encode(byte(key)), 0o644)
	}
}
