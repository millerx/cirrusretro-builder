// Package music implements the native payload profiles used by cirruspack v1.
package music

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

const MaxBytes = 8 << 20

// TrackCount validates a payload against the selected v1 extension.
func TrackCount(ext string, b []byte) (int, error) {
	le := binary.LittleEndian
	switch ext {
	case ".nsf":
		if len(b) > 128 && len(b) <= 128+(1<<20) && bytes.HasPrefix(b, []byte("NESM\x1a\x01")) && b[7] > 0 && b[7] <= b[6] && b[123] == 0 {
			load := int(le.Uint16(b[8:]))
			declared := int(b[125]) | int(b[126])<<8 | int(b[127])<<16
			size := len(b) - 128
			if declared > size {
				break
			}
			if declared > 0 {
				size = declared
			}
			limit := 1<<20 - (load & 4095)
			if bytes.Equal(b[112:120], make([]byte, 8)) {
				limit = 65536 - load
			}
			if load >= 32768 && le.Uint16(b[10:]) >= 32768 && le.Uint16(b[12:]) >= 32768 && size <= limit {
				return int(b[6]), nil
			}
		}
	case ".spc":
		if len(b) <= MaxBytes && len(b) >= 0x10180 && bytes.HasPrefix(b, []byte("SNES-SPC700 Sound File Data v0.30\x1a\x1a")) && (b[35] == 26 || b[35] == 27) {
			return 1, nil
		}
	case ".vgm":
		if validVGM(b) {
			return 1, nil
		}
	}
	return 0, fmt.Errorf("invalid or unsupported %s payload", ext)
}

// The initial interchange profile accepts the finite PSG subset of raw VGM 1.00.
func validVGM(b []byte) bool {
	if len(b) > MaxBytes || len(b) <= 64 || string(b[:4]) != "Vgm " {
		return false
	}
	word := binary.LittleEndian.Uint32
	if int(word(b[4:])) != len(b)-4 || word(b[8:]) != 0x100 || word(b[12:]) < 3000000 || word(b[12:]) > 4100000 {
		return false
	}
	for i := 16; i < 64; i++ {
		if (i < 24 || i >= 28) && b[i] != 0 {
			return false
		}
	}
	timed := false
	credit := 1024
	for i := 64; i < len(b); i++ {
		if credit == 0 {
			return false
		}
		credit--
		cmd := b[i]
		wait := 0
		switch {
		case cmd == 0x50 || cmd == 0x4f:
			i++
			if i >= len(b) {
				return false
			}
		case cmd == 0x61:
			if i+2 >= len(b) {
				return false
			}
			wait = int(binary.LittleEndian.Uint16(b[i+1:]))
			i += 2
		case cmd == 0x62:
			wait = 735
		case cmd == 0x63:
			wait = 882
		case cmd >= 0x70 && cmd <= 0x7f:
			wait = int(cmd-0x70) + 1
		case cmd == 0x66:
			return timed && i == len(b)-1
		default:
			return false
		}
		if wait > 0 {
			timed = true
			credit = min(1024, credit+8*wait)
		}
	}
	return false
}
