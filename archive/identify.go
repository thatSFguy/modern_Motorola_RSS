package archive

// Identify names the family of a programming file that is not a Radius
// 1225 archive, so a refusal can say what the file is. It returns "" when
// the file is not recognised. Only the size and the plain serial number at
// the start are checked: enough to name the family, not to decode it.
func Identify(b []byte) string {
	switch {
	case len(b) == gm300Size && plainSerial(b[:10]):
		// Radius GM300 RSS (DOS, 1992-1994): GM300, M10, M120, M130, GR300.
		return "a Radius GM300-family archive (GM300 RSS: GM300, M10, M120, M130, GR300)"
	}
	return ""
}

// gm300Size is the length of the archives the GM300 RSS saves.
const gm300Size = 2560

func plainSerial(b []byte) bool {
	for _, c := range b {
		if !(c >= '0' && c <= '9' || c >= 'A' && c <= 'Z') {
			return false
		}
	}
	return true
}
