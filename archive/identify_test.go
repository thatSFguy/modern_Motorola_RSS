package archive

import (
	"bytes"
	"strings"
	"testing"
)

func TestIdentify(t *testing.T) {
	gm := append([]byte("123ABC4567"), bytes.Repeat([]byte{0x5a}, gm300Size-10)...)
	if got := Identify(gm); !strings.Contains(got, "GM300") {
		t.Errorf("GM300 archive: %q", got)
	}
	for _, b := range [][]byte{
		gm[:gm300Size-1],                         // wrong size
		append([]byte("lower case"), gm[10:]...), // not a serial
		make([]byte, Size),                       // a 1225 archive's size
	} {
		if got := Identify(b); got != "" {
			t.Errorf("%d bytes: %q, want unrecognised", len(b), got)
		}
	}
}
