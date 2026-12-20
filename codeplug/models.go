package codeplug

import "fmt"

// The 1225 family's models, as 1225RSS.DLL (RSS 3.2) knows them. RSS
// identifies a radio by codeplug bytes 0x0A–0x0C, not by the model text in
// the archive trailer: DEFINERADIO (seg3:176e) switches on them, and the
// model table (DGROUP 0x19d8, 28 bytes a model) maps them to the model
// number, the product, the band RSS shows and the channel count. See
// docs/MODELS.md for which facts were seen in RSS and which are only
// read from the DLL.

// Product is the kind of radio: byte 0x0C of the codeplug.
type Product byte

const (
	Mobile   Product = '1' // M1225
	Portable Product = '2' // P1225
	Repeater Product = '3' // R1225
)

func (p Product) String() string {
	switch p {
	case Mobile:
		return "M1225"
	case Portable:
		return "P1225"
	case Repeater:
		return "R1225"
	}
	return fmt.Sprintf("product %#02x", byte(p))
}

// Band is one of RSS's frequency ranges (the DLL's band index, global
// 0x1d4, set by DEFINERADIO; the limits are set at seg2:329c).
type Band struct {
	Index  int   // RSS's band number, 1–10
	Lo, Hi int64 // Hz; RSS refuses frequencies outside (seen for 450–474)
	UHF    bool  // UHF: prescaler 12 and the receive LO below the RX frequency
	vco    *[10][2]float64
}

// The VCO steering bands, MHz, per band (DGROUP 0x216–0x626, picked at
// seg2:2d86); a frequency in the i-th range gets vcoCodes[i].
var (
	vco136 = [10][2]float64{{131.0, 133.6}, {133.6, 137.2}, {137.2, 140.8}, {140.8, 144.4}, {144.4, 148.0},
		{148.0, 151.6}, {151.6, 155.2}, {155.2, 158.8}, {158.8, 162.41}, {162.41, 170.0}}
	vco150 = [10][2]float64{{145.0, 147.6}, {147.6, 151.2}, {151.2, 154.8}, {154.8, 158.4}, {158.4, 162.0},
		{162.0, 165.6}, {165.6, 169.2}, {169.2, 172.8}, {172.8, 176.41}, {176.41, 184.0}}
	vco450 = [10][2]float64{{445.0, 447.6}, {447.6, 451.2}, {451.2, 454.8}, {454.8, 458.4}, {458.4, 462.0},
		{462.0, 465.6}, {465.6, 469.2}, {469.2, 472.8}, {472.8, 476.41}, {476.41, 484.0}}
	vco470 = [10][2]float64{{465.0, 467.6}, {467.6, 471.2}, {471.2, 474.8}, {474.8, 478.4}, {478.4, 482.0},
		{482.0, 485.6}, {485.6, 489.2}, {489.2, 492.8}, {492.8, 496.41}, {496.41, 504.0}}
	vco490 = [10][2]float64{{485.0, 497.6}, {497.6, 501.2}, {501.2, 504.8}, {504.8, 508.4}, {508.4, 512.0},
		{512.0, 515.6}, {515.6, 519.2}, {519.2, 522.8}, {522.8, 526.41}, {526.41, 524.0}}
	vcoR146 = [10][2]float64{{140.0, 144.0}, {144.0, 148.0}, {148.0, 152.0}, {152.0, 156.0}, {156.0, 160.0},
		{160.0, 164.0}, {164.0, 168.0}, {168.0, 172.0}, {172.0, 176.81}, {176.8, 180.8}}
	vcoR444 = [10][2]float64{{445.0, 441.85}, {441.85, 446.15}, {446.15, 450.45}, {450.45, 454.75}, {454.75, 459.05},
		{459.05, 463.35}, {463.35, 467.65}, {467.65, 471.95}, {471.95, 476.25}, {476.25, 480.5}}
	vcoCodes = [10]byte{0, 0, 1, 2, 3, 4, 5, 6, 7, 7}
)

// Bands by RSS's band number. Bands 7 (420–525) and 8 (100–300, RSS's
// fallback for an unknown radio) belong to no model.
var bands = map[int]*Band{
	1:  {1, 136_000_000, 160_000_000, false, &vco136},
	2:  {2, 150_000_000, 174_000_000, false, &vco150},
	3:  {3, 450_000_000, 470_000_000, true, &vco450},
	4:  {4, 450_000_000, 474_000_000, true, &vco450},
	5:  {5, 470_000_000, 494_000_000, true, &vco470},
	6:  {6, 490_000_000, 514_000_000, true, &vco490},
	9:  {9, 146_000_000, 174_000_000, false, &vcoR146},
	10: {10, 444_000_000, 474_000_000, true, &vcoR444},
}

// vcoCode is the VCO steering code RSS stores for a transmit frequency
// (byte 11 bits 0–2; byte 13 bits 0–2 for the talkaround frequency).
func (b *Band) vcoCode(hz int64) byte {
	m := float64(hz) * 1e-6
	for i, r := range b.vco {
		if m >= r[0] && m < r[1] {
			return vcoCodes[i]
		}
	}
	return 0
}

// rxSelect is the R1225's receive band select, byte 13 bits 0–2, as RSS
// 3.2 stores it (docs/MODELS.md, 70 RSS saves): on the 146–174 and 444–474
// MHz repeater bands, 1 below the first edge, 2 up to and including the
// second, 4 above; on the other repeater bands always 4.
func (b *Band) rxSelect(hz int64) byte {
	e, ok := rxSelectEdges[b.Index]
	switch {
	case !ok:
		return 4
	case hz < e[0]:
		return 1
	case hz <= e[1]:
		return 2
	}
	return 4
}

// rxSelectEdges are the band select edges, Hz, by band (CONFIRMED to 5 kHz
// on each side: 153.995/154.000, 164.000/164.005, 453.995/454.000,
// 464.000/464.005 MHz).
var rxSelectEdges = map[int][2]int64{
	9:  {154_000_000, 164_000_000},
	10: {454_000_000, 464_000_000},
}

// In reports whether hz is inside the band.
func (b *Band) In(hz int64) bool { return hz >= b.Lo && hz <= b.Hi }

func (b *Band) String() string { return fmt.Sprintf("%d–%d MHz", b.Lo/1_000_000, b.Hi/1_000_000) }

// Model is one row of RSS's model table.
type Model struct {
	Code     [3]byte // codeplug bytes 0x0A, 0x0B, 0x0C
	Number   string  // the model number, as in the archive trailer
	Product  Product
	Label    string // the band RSS shows on Radio Information, e.g. "150 - 174 MHz"
	Power    string // the power range RSS shows, watts
	Band     *Band  // the band RSS enforces (may differ from Label: see MODELS.md)
	MaxModes int    // 0: Radio Wide's maximum channels (20 or 24) decides
	// IntNRX: the receive word is an integer-N word, not the fractional
	// word of the other models. Seen in RSS saves of R1225s, VHF and UHF.
	IntNRX bool
	// Missing names what mrss does not yet know for this model; empty when
	// mrss edits its files. Radio read and write need RadioTested too.
	Missing     string
	RadioTested bool
}

// Editable reports whether mrss edits this model's archives.
func (m *Model) Editable() error {
	if m.Missing != "" {
		return fmt.Errorf("model %s (%s %s): mrss can show its frequencies but does not edit it yet: %s",
			m.Number, m.Product, m.Band, m.Missing)
	}
	return nil
}

// Radio reports whether mrss may read or program this model over the cable.
func (m *Model) Radio() error {
	if !m.RadioTested {
		return fmt.Errorf("model %s (%s %s): reading and programming it over the cable has not been tried on a radio yet; use RSS",
			m.Number, m.Product, m.Band)
	}
	return nil
}

const (
	missingP = "the P1225's own Mode screen fields (Channel Type, VOX, Battery Saver, Auto Power Adjust) and its Battery Options (F3) screen are not decoded"
	missingR = "the R1225's own Mode screen fields (per-mode time-out timer, two-character alias) and its repeater settings are not decoded"
)

// models is RSS 3.2's model table (DGROUP 0x19d8), with the band
// DEFINERADIO picks for each (seg3:1833–1aa8).
var models = []*Model{
	{Code: [3]byte{0x0c, 0x01, '1'}, Number: "M33DGC90J1AA", Label: "136 - 160 MHz", Power: "10-25", Band: bands[1]},
	{Code: [3]byte{0x0c, 0x02, '1'}, Number: "M43DGC90J2AA", Label: "150 - 174 MHz", Power: "25-40", Band: bands[2], RadioTested: true},
	{Code: [3]byte{0x0c, 0x03, '1'}, Number: "M44DGC90J2AA", Label: "450 - 474 MHz", Power: "25-40", Band: bands[4]},
	{Code: [3]byte{0x0c, 0x04, '1'}, Number: "M44DGC90J4AA", Label: "470 - 494 MHz", Power: "25-40", Band: bands[5]},
	{Code: [3]byte{0x0c, 0x05, '1'}, Number: "M44DGC90J5AA", Label: "490 - 514 MHz", Power: "25-35", Band: bands[6]},
	{Code: [3]byte{0x0c, 0x0a, '1'}, Number: "M33DGC90J2AA", Label: "150 - 174 MHz", Power: "10-25", Band: bands[2]},
	{Code: [3]byte{0x0c, 0x0b, '1'}, Number: "M34DGC90J2AA", Label: "450 - 474 MHz", Power: "10-25", Band: bands[4]},
	{Code: [3]byte{0x11, 0x06, '1'}, Number: "M43DGC90E2AA", Label: "150 - 174 MHz", Power: "25-40", Band: bands[2], MaxModes: 4},
	{Code: [3]byte{0x11, 0x07, '1'}, Number: "M33DGC90E2AA", Label: "150 - 174 MHz", Power: "10-25", Band: bands[2], MaxModes: 4},
	{Code: [3]byte{0x11, 0x08, '1'}, Number: "M44DGC90E2AA", Label: "450 - 474 MHz", Power: "25-40", Band: bands[4], MaxModes: 4},
	{Code: [3]byte{0x11, 0x09, '1'}, Number: "M34DGC90E2AA", Label: "450 - 474 MHz", Power: "10-25", Band: bands[4], MaxModes: 4},

	{Code: [3]byte{0x0e, 0x01, '2'}, Number: "P94ZPC90A1AA", Label: "136 - 160 MHz", Power: "1-5", Band: bands[1], MaxModes: 2, Missing: missingP},
	{Code: [3]byte{0x0e, 0x02, '2'}, Number: "P93ZPC90A2AA", Label: "150 - 174 MHz", Power: "1-5", Band: bands[2], MaxModes: 2, Missing: missingP},
	{Code: [3]byte{0x0e, 0x03, '2'}, Number: "P94ZPC90A2AA", Label: "450 - 470 MHz", Power: "1-4", Band: bands[3], MaxModes: 2, Missing: missingP},
	{Code: [3]byte{0x0e, 0x04, '2'}, Number: "P94ZPC90A3AA", Label: "470 - 494 MHz", Power: "1-4", Band: bands[5], MaxModes: 2, Missing: missingP},
	{Code: [3]byte{0x0e, 0x05, '2'}, Number: "P94ZPC90A4AA", Label: "490 - 514 MHz", Power: "1-4", Band: bands[6], MaxModes: 2, Missing: missingP},
	{Code: [3]byte{0x0e, 0x10, '2'}, Number: "P93ZRC90A2AA", Label: "150 - 174 MHz", Power: "1-5", Band: bands[2], MaxModes: 2, Missing: missingP},
	{Code: [3]byte{0x0e, 0x11, '2'}, Number: "P94ZRC90A2AA", Label: "450 - 470 MHz", Power: "1-4", Band: bands[3], MaxModes: 2, Missing: missingP},
	{Code: [3]byte{0x0e, 0x06, '2'}, Number: "P94ZPC90C1AA", Label: "136 - 160 MHz", Power: "1-5", Band: bands[1], MaxModes: 16, Missing: missingP},
	{Code: [3]byte{0x0e, 0x07, '2'}, Number: "P93ZPC90C2AA", Label: "150 - 174 MHz", Power: "1-5", Band: bands[2], MaxModes: 16, Missing: missingP},
	{Code: [3]byte{0x0e, 0x08, '2'}, Number: "P94ZPC90C2AA", Label: "450 - 470 MHz", Power: "1-4", Band: bands[3], MaxModes: 16, Missing: missingP},
	{Code: [3]byte{0x0e, 0x09, '2'}, Number: "P94ZPC90C3AA", Label: "470 - 494 MHz", Power: "1-4", Band: bands[5], MaxModes: 16, Missing: missingP},
	{Code: [3]byte{0x0e, 0x0a, '2'}, Number: "P94ZPC90C4AA", Label: "490 - 514 MHz", Power: "1-4", Band: bands[6], MaxModes: 16, Missing: missingP},
	{Code: [3]byte{0x0e, 0x12, '2'}, Number: "P93ZRC90C2AA", Label: "150 - 174 MHz", Power: "1-5", Band: bands[2], MaxModes: 16, Missing: missingP},
	{Code: [3]byte{0x0e, 0x13, '2'}, Number: "P94ZRC90C2AA", Label: "450 - 470 MHz", Power: "1-4", Band: bands[3], MaxModes: 16, Missing: missingP},
	{Code: [3]byte{0x0d, 0x0b, '2'}, Number: "P94ZPD90C1AA", Label: "136 - 160 MHz", Power: "1-5", Band: bands[1], MaxModes: 16, Missing: missingP},
	{Code: [3]byte{0x0d, 0x0c, '2'}, Number: "P93ZPD90C2AA", Label: "150 - 174 MHz", Power: "1-5", Band: bands[2], MaxModes: 16, Missing: missingP},
	{Code: [3]byte{0x0d, 0x0d, '2'}, Number: "P94ZPD90C2AA", Label: "450 - 470 MHz", Power: "1-4", Band: bands[3], MaxModes: 16, Missing: missingP},
	{Code: [3]byte{0x0d, 0x0e, '2'}, Number: "P94ZPD90C3AA", Label: "470 - 490 MHz", Power: "1-4", Band: bands[5], MaxModes: 16, Missing: missingP},
	{Code: [3]byte{0x0d, 0x0f, '2'}, Number: "P94ZPD90C4AA", Label: "490 - 510 MHz", Power: "1-4", Band: bands[6], MaxModes: 16, Missing: missingP},
	{Code: [3]byte{0x0d, 0x14, '2'}, Number: "P93ZRD90C2AA", Label: "150 - 174 MHz", Power: "1-5", Band: bands[2], MaxModes: 16, Missing: missingP},
	{Code: [3]byte{0x0d, 0x15, '2'}, Number: "P94ZRD90C2AA", Label: "450 - 470 MHz", Power: "1-4", Band: bands[3], MaxModes: 16, Missing: missingP},

	{Code: [3]byte{0x0f, 0x01, '3'}, Number: "M43GRC90C1AA", Label: "136 - 162 MHz", Power: "25-50", Band: bands[1], MaxModes: 16, IntNRX: true, Missing: missingR},
	{Code: [3]byte{0x0f, 0x02, '3'}, Number: "M43GRC90C2AA", Label: "146 - 174 MHz", Power: "25-50", Band: bands[9], MaxModes: 16, IntNRX: true, Missing: missingR},
	{Code: [3]byte{0x0f, 0x03, '3'}, Number: "M44GRC90C2AA", Label: "444 - 474 MHz", Power: "25-45", Band: bands[10], MaxModes: 16, IntNRX: true, Missing: missingR},
	{Code: [3]byte{0x0f, 0x04, '3'}, Number: "M44GRC90C4AA", Label: "465 - 495 MHz", Power: "25-45", Band: bands[5], MaxModes: 16, IntNRX: true, Missing: missingR},
	{Code: [3]byte{0x0f, 0x05, '3'}, Number: "M44GRC90C5AA", Label: "490 - 520 MHz", Power: "25-45", Band: bands[6], MaxModes: 16, IntNRX: true, Missing: missingR},
	{Code: [3]byte{0x0f, 0x06, '3'}, Number: "M03GRC90C2AA", Label: "146 - 174 MHz", Power: "1-10", Band: bands[9], MaxModes: 16, IntNRX: true, Missing: missingR},
	{Code: [3]byte{0x0f, 0x07, '3'}, Number: "M04GRC90C2AA", Label: "444 - 474 MHz", Power: "1-10", Band: bands[10], MaxModes: 16, IntNRX: true, Missing: missingR},
}

func init() {
	for _, m := range models {
		m.Product = Product(m.Code[2])
	}
}

// Models lists RSS 3.2's models, in the DLL's order.
func Models() []*Model { return models }

// ModelOf finds the model from codeplug bytes 0x0A–0x0C, as RSS does.
func ModelOf(img []byte) (*Model, error) {
	if len(img) < 0x0d {
		return nil, fmt.Errorf("codeplug too short")
	}
	var k [3]byte
	copy(k[:], img[0x0a:0x0d])
	for _, m := range models {
		if m.Code == k {
			return m, nil
		}
	}
	return nil, fmt.Errorf("model bytes % x (codeplug 0x0a–0x0c) are not in RSS 3.2's model table", k[:])
}

// ModelByNumber finds a model by its number (e.g. "M43DGC90J2AA").
func ModelByNumber(n string) *Model {
	for _, m := range models {
		if m.Number == n {
			return m
		}
	}
	return nil
}
