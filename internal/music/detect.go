package music

import "bytes"

// DetectFormat identifies known source signatures without validating payloads.
func DetectFormat(b []byte) string {
	switch {
	case bytes.HasPrefix(b, []byte("NESM\x1a")):
		return "nsf"
	case bytes.HasPrefix(b, []byte("SNES-SPC700 Sound File Data")):
		return "spc"
	case bytes.HasPrefix(b, []byte("Vgm ")):
		return "vgm"
	case bytes.HasPrefix(b, []byte("NSFE")):
		return "nsfe"
	case bytes.HasPrefix(b, []byte{0x1f, 0x8b}):
		return "gzip"
	default:
		return ""
	}
}
