package inventory

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/millerx/cirrusretro-builder/internal/music"
)

func legacyHeader(b []byte) bool {
	return len(b) >= 128 && bytes.Equal(b[112:120], make([]byte, 8)) && bytes.Equal(b[122:128], make([]byte, 6))
}

// PlayerNES validates v2 NES profiles and decodes metadata by native index.
func PlayerNES(b []byte) (File, error) {
	r := File{playerText: true, Bytes: int64(len(b)), Format: music.DetectFormat(b)}
	if len(b) > music.MaxBytes {
		return r, fmt.Errorf("music member exceeds 8 MiB")
	}
	switch r.Format {
	case "nsf":
		if len(b) <= 128 || len(b) > 128+(1<<20) || !(b[5] == 1 || b[5] == 255 && legacyHeader(b)) || b[123] != 0 {
			return r, fmt.Errorf("unsupported NSF version, size or expansion")
		}
		if err := inspectNSF(&r, b); err != nil {
			return r, err
		}
	case "nsfe":
		if err := inspectNSFe(&r, b, true); err != nil {
			return r, err
		}
	default:
		return r, fmt.Errorf("expected NSF or NSFe")
	}
	if len(r.Variants) > 0 {
		return r, fmt.Errorf("%s", strings.Join(r.Variants, ", "))
	}
	return r, nil
}

// Match the pinned Player parser before interpreting optional metadata.
func checkPlayerChunk(name string, data, rest []byte, chunks map[string][]byte) error {
	n := len(data)
	info := chunks["INFO"]
	switch name {
	case "INFO":
		if n < 9 || n > 10 || data[6] > 3 || (data[7] != 0 && data[7] != 8 && data[7] != 32) {
			return fmt.Errorf("unsupported NSFe INFO")
		}
	case "BANK":
		if n == 0 || n > 8 || chunks["DATA"] != nil || bytes.Equal(data, make([]byte, n)) {
			return fmt.Errorf("invalid NSFe bank map")
		}
	case "DATA":
		if n == 0 {
			return fmt.Errorf("empty NSFe program")
		}
	case "NEND":
		if n != 0 || !(len(rest) == 0 || string(rest) == "\x00\x00\x00\x00NEND") {
			return fmt.Errorf("invalid NSFe terminator")
		}
	case "time", "fade":
		if n == 0 || n%4 != 0 || n > 4*255 {
			return fmt.Errorf("invalid NSFe %s array", name)
		}
	case "plst", "psfx":
		if n == 0 || n > 255 {
			return fmt.Errorf("invalid NSFe %s length", name)
		}
	case "auth", "tlbl":
		if n > 65536 {
			return fmt.Errorf("oversized NSFe %s chunk", name)
		}
		count := 4
		if name == "tlbl" && len(info) >= 9 {
			count = int(info[8])
		}
		for len(data) > 0 {
			field, next, ok := bytes.Cut(data, []byte{0})
			if !ok || count > 0 && len(field) > 255 {
				return fmt.Errorf("invalid NSFe %s text", name)
			}
			count--
			data = next
		}
	case "regn", "mixe":
		return fmt.Errorf("unsupported NSFe override %q", name)
	default:
		if name[0] < 'a' || name[0] > 'z' {
			return fmt.Errorf("unsupported mandatory NSFe chunk %q", name)
		}
		return nil
	}
	if info == nil {
		return fmt.Errorf("NSFe %s precedes INFO", name)
	}
	return nil
}
