package codeplug_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/thatSFguy/modern_Motorola_RSS/codeplug"

	"github.com/thatSFguy/modern_Motorola_RSS/internal/testenv"
)

func TestModelTable(t *testing.T) {
	seen := map[[3]byte]bool{}
	for _, m := range codeplug.Models() {
		if seen[m.Code] {
			t.Errorf("%s: code % x twice", m.Number, m.Code)
		}
		seen[m.Code] = true
		if len(m.Number) != 12 || m.Band == nil {
			t.Errorf("%s: bad row", m.Number)
		}
		if p := m.Number[0]; (m.Product == codeplug.Portable) != (p == 'P') {
			t.Errorf("%s: product %s", m.Number, m.Product)
		}
		// The DLL lists three 136–160 MHz portables as P94…; otherwise the
		// third character is 4 for UHF.
		uhf := m.Number[2] == '4' && m.Band.Index != 1
		if m.Band.UHF != uhf {
			t.Errorf("%s: band %s, UHF %v", m.Number, m.Band, m.Band.UHF)
		}
	}
	m := codeplug.ModelByNumber("M43DGC90J2AA")
	if m == nil || m.Editable() != nil || m.Radio() != nil {
		t.Fatal("the M43 must stay editable and radio-tested")
	}
	if err := codeplug.ModelByNumber("M44GRC90C2AA").Editable(); err == nil {
		t.Error("R1225 editable, but its own fields are not decoded")
	}
	// P1225 files are edited; the radio is not, until tried on one.
	if p := codeplug.ModelByNumber("P94ZPD90C2AA"); p.Editable() != nil || p.Radio() == nil {
		t.Errorf("P1225: editable %v, radio %v", p.Editable(), p.Radio())
	}
	if err := codeplug.ModelByNumber("M44DGC90J2AA").Radio(); err == nil || !strings.Contains(err.Error(), "not been tried") {
		t.Errorf("UHF M1225 radio access: %v", err)
	}
}

// uhfImage is a synthetic UHF M1225 (M44DGC90J2AA) codeplug with one
// mode on FRS/GMRS channel 1, 462.5625 MHz.
func uhfImage() []byte {
	img := bytes.Repeat([]byte{0xff}, 0x280)
	clear(img[:0x6c])
	img[0x0a], img[0x0b], img[0x0c] = 0x0c, 0x03, '1'
	img[0x5f], img[0x60] = 0x2d, 0xec // modes block address
	rec := []byte{0x2f, 1, 0, 0x01, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0x80, 0, 0, 0, 0}
	copy(img[0x6c:], rec)
	img[0x6b] = 0
	var s byte
	for _, b := range img[0x13:0x6c] {
		s += b
	}
	img[0x6b] = -s
	return img
}

func TestUHFSynth(t *testing.T) {
	img := uhfImage()
	img[0x6e] = 0
	var s byte
	for _, b := range img[0x6c : 0x6c+3+15] {
		s += b
	}
	img[0x6e] = -s
	c, err := codeplug.Parse(img)
	if err != nil {
		t.Fatal(err)
	}
	if c.Model.Number != "M44DGC90J2AA" {
		t.Fatalf("model %s", c.Model.Number)
	}
	// FRS/GMRS 1 receive, GMRS repeater input transmit.
	if err := c.SetFreq(0, 462_562_500, 467_562_500); err != nil {
		t.Fatal(err)
	}
	m := c.Modes()[0]
	if m.RX != 462_562_500 || m.TX != 467_562_500 {
		t.Fatalf("got %d/%d", m.RX, m.TX)
	}
	// RSS 3.2 stored 82 64 91 for a 462.5625 MHz receive frequency on a
	// UHF M1225 (archive MU1): LO 417.7125 MHz, below the RX frequency.
	if got := m.Raw[1:4]; !bytes.Equal(got, []byte{0x82, 0x64, 0x91}) {
		t.Errorf("RX word % x, RSS saved 82 64 91", got)
	}
	if err := c.SetFreq(0, 446_000_000, 0); err == nil {
		t.Error("446 MHz taken; RSS refuses it outside 450–474 MHz")
	}
}

// oracle lists the archives RSS 3.2 saved for other models. MS… bases
// are an M43's or R1225's archive with only the model bytes changed; RSS
// opened them as the new model. The rest are as below.
//
// oracle lists the archives RSS 3.2 saved for other models: each has one
// mode retuned from its base. Set MRSS_RSS_MODELS to the folder holding
// them (they carry serial numbers, so they are not in the repo).
var oracle = map[string]string{
	"MU1": "MM34", "MU2": "MM34", "MU4": "MM34", "MU5": "MM34", "MU6": "MM34",
	"MRU1": "MR44", "MRU2": "MR44", "MRU4": "MR44",
	"MRA1": "MR44", "MRA2": "MR44", "MRA3": "MR44", "MRA4": "MR44", "MRA5": "MR44", "MRA6": "MR44", "MRA7": "MR44", "MRA8": "MR44",
	"MPU1": "MPD", "MPU2": "MPD", "MPV3": "MP93", "MPV4": "MP93",
	"MJ5": "MSJ44", "MJ6": "MSJ45", "MRV1": "MSR43", "MRV2": "MSR43",
	"MK3": "MSJ33", "MK4": "MSJ33",
	// R1225 band select edges (tools/rssvm/batch_rxedge.py): MR44 and MSR43,
	// and bases with only the model bytes changed to the other R1225s.
	"MEU01": "MR44", "MEU02": "MR44", "MEU03": "MR44", "MEU04": "MR44", "MEU05": "MR44", "MEU06": "MR44", "MEU07": "MR44", "MEU08": "MR44", "MEU09": "MR44", "MEU10": "MR44", "MEU11": "MR44",
	"MEV01": "MSR43", "MEV02": "MSR43", "MEV03": "MSR43", "MEV04": "MSR43", "MEV05": "MSR43", "MEV06": "MSR43", "MEV07": "MSR43", "MEV08": "MSR43", "MEV09": "MSR43",
	"MEV10": "MSR43", "MEV11": "MSR43", "MEV12": "MSR43", "MEV13": "MSR43", "MEV14": "MSR43", "MEV15": "MSR43", "MEV16": "MSR43",
	"MEL01": "MSRC1", "MEL02": "MSRC1", "MEL03": "MSRC1", "MEL04": "MSRC1", "MEL05": "MSRC1", "MEL06": "MSRC1",
	"MEH01": "MSRC4", "MEH02": "MSRC4", "MEH03": "MSRC4", "MEH04": "MSRC4", "MEH05": "MSRC4", "MEH06": "MSRC4",
	"MEK01": "MSRC5", "MEK02": "MSRC5", "MEK03": "MSRC5", "MEK04": "MSRC5", "MEK05": "MSRC5", "MEK06": "MSRC5",
	"MEW01": "MSR03", "MEW02": "MSR03", "MEW03": "MSR03",
	"MEX01": "MSR04", "MEX02": "MSR04", "MEX03": "MSR04",
}

// TestModelsMatchRSS retunes each base as RSS did, to the frequencies RSS
// saved, and checks mrss writes the same codeplug.
func TestModelsMatchRSS(t *testing.T) {
	dir := testenv.Dir(t, "MRSS_RSS_MODELS")
	n := 0
	for name, base := range oracle {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			continue
		}
		b := load(t, filepath.Join(dir, base))
		w := load(t, filepath.Join(dir, name))
		c, err := codeplug.Parse(b.Codeplug[:])
		if err != nil {
			t.Fatalf("%s: %v", base, err)
		}
		cw, err := codeplug.Parse(w.Codeplug[:])
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		m := cw.Modes()[0]
		if err := c.SetFreq(0, m.RX, m.TX); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		// RSS stores the squelch codes it shows on every save: a training
		// archive's TPL code made by an older RSS is rounded anew.
		if err := c.SetSquelch(0, m.RXSq, m.TXSq); err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		for i := 0x13; i < 0x280; i++ {
			if b.Codeplug[i] != w.Codeplug[i] {
				t.Errorf("%s (%s, RX %d TX %d): codeplug %#03x is %02x, RSS saved %02x", name, c.Model.Number, m.RX, m.TX, i, b.Codeplug[i], w.Codeplug[i])
			}
		}
		n++
	}
	if n == 0 {
		t.Fatalf("none of the saves listed in oracle are in %s", dir)
	}
	t.Logf("%d archives compared", n)
}
