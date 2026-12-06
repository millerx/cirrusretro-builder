package inventory

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

const nsfHeaderBytes = 128

var le = binary.LittleEndian

type NES struct {
	NSFVersion        *byte    `json:"nsf_version,omitempty"`
	NativeCount       int      `json:"native_subsong_count,omitempty"`
	Start             int      `json:"starting_native_index,omitempty"`
	RegionFlags       byte     `json:"region_flags"`
	ExpansionMask     byte     `json:"expansion_mask"`
	Chips             []string `json:"expansion_chips,omitempty"`
	NSF2Flags         *byte    `json:"nsf2_flags,omitempty"`
	Tracks            []Track  `json:"tracks,omitempty"`
	Playlist          *[]int   `json:"playlist_native_indices,omitempty"`
	SoundEffects      *[]int   `json:"sound_effect_native_indices,omitempty"`
	UninspectedChunks []string `json:"uninspected_chunks,omitempty"`

	load, init, play uint16
	banks            [8]byte
	banked           bool
	ntsc, pal        uint16
}

type Track struct {
	Index       int    `json:"native_index"`
	Title       string `json:"title,omitempty"`
	Author      string `json:"author,omitempty"`
	DurationMS  *int32 `json:"duration_ms,omitempty"`
	FadeMS      *int32 `json:"fade_ms,omitempty"`
	SoundEffect bool   `json:"sound_effect,omitempty"`
}

func inspectNSF(r *File, b []byte) error {
	if len(b) < nsfHeaderBytes {
		return fmt.Errorf("truncated NSF header")
	}
	version := b[5]
	n := &NES{NSFVersion: &version}
	r.NES = n
	if version != 1 && version != 2 && !(version == 255 && legacyHeader(b)) {
		r.Variants = append(r.Variants, fmt.Sprintf("NSF version %d", version))
		return nil
	}
	n.NativeCount, n.Start = int(b[6]), int(b[7])
	n.setAddresses(b[8:14])
	n.RegionFlags, n.ExpansionMask = b[122], b[123]
	n.ntsc, n.pal = le.Uint16(b[110:]), le.Uint16(b[120:])
	copy(n.banks[:], b[112:120])
	n.banked = n.banks != [8]byte{}
	program := b[nsfHeaderBytes:]
	declared := int(b[125]) | int(b[126])<<8 | int(b[127])<<16
	if declared > len(program) {
		return fmt.Errorf("declared NSF program length exceeds file")
	}
	if version == 2 || b[124] != 0 || (declared > 0 && declared < len(program)) {
		flags := b[124]
		n.NSF2Flags = &flags
		r.Variants = append(r.Variants, "NSF2 or NSF2 extensions")
	}
	if declared > 0 {
		program = program[:declared]
	}
	if len(program) == 0 {
		return fmt.Errorf("empty NSF program")
	}
	if err := n.validateProgram(len(program), false); err != nil {
		return err
	}
	for i, field := range creditFields[:3] {
		if value := r.displayText(field, b[14+32*i:46+32*i]); value != "" {
			r.setCredit(field, value)
		}
	}
	r.Missing = append(r.Missing, "track_title", "duration_ms", "fade_ms")
	r.finishNES(program, true)
	return nil
}

func (n *NES) setAddresses(b []byte) {
	n.load, n.init, n.play = le.Uint16(b), le.Uint16(b[2:]), le.Uint16(b[4:])
}

func (n *NES) validateProgram(size int, extraROM bool) error {
	if n.NativeCount == 0 || n.Start < 1 || n.Start > n.NativeCount {
		return fmt.Errorf("invalid native subsong count or starting subsong")
	}
	const fds = 0x04
	floor := uint16(0x8000)
	if n.ExpansionMask&fds != 0 {
		floor = 0x6000
	}
	// A suppressed PLAY routine does not need an address.
	suppressed := n.NSF2Flags != nil && *n.NSF2Flags&0x40 != 0 && (n.NSFVersion == nil || *n.NSFVersion == 2)
	if n.load < floor || n.init < floor || (!suppressed && n.play < floor) {
		return fmt.Errorf("invalid NES program addresses")
	}
	limit := 0x10000 - int(n.load)
	if n.banked || extraROM {
		limit = 1<<20 - int(n.load&0xfff)
	}
	if size > limit {
		return fmt.Errorf("NES program exceeds addressable storage")
	}
	return nil
}

var creditFields = [...]string{"game", "artist", "copyright", "ripper"}

func (r *File) setCredit(field, value string) {
	if r.Credits == nil {
		r.Credits = make(map[string]string)
	}
	r.Credits[field] = value
}

func (r *File) displayText(field string, b []byte) string {
	value, _, _ := bytes.Cut(b, []byte{0})
	s := strings.TrimSpace(strings.ToValidUTF8(string(value), "\uFFFD"))
	if r.playerText && !utf8.Valid(value) {
		chars := make([]rune, len(value))
		for i, c := range value {
			chars[i] = rune(c)
		}
		s = strings.TrimSpace(string(chars))
	}
	if !utf8.Valid(value) || strings.ContainsFunc(s, unicode.IsControl) {
		if r.AmbiguousText == nil {
			r.AmbiguousText = make(map[string][]byte)
		}
		r.AmbiguousText[field] = bytes.Clone(value)
	}
	switch strings.ToLower(s) {
	case "?", "??", "???", "<?>", "unknown", "n/a", "-":
		if r.AmbiguousText == nil {
			r.AmbiguousText = make(map[string][]byte)
		}
		r.AmbiguousText[field] = bytes.Clone(value)
		return ""
	}
	return s
}

func (r *File) finishNES(program []byte, comparable bool) {
	n := r.NES
	for i, chip := range []string{"VRC6", "VRC7", "FDS", "MMC5", "Namco 163", "Sunsoft 5B", "VT02+", "unknown bit 7"} {
		if n.ExpansionMask&(1<<i) != 0 {
			n.Chips = append(n.Chips, chip)
		}
	}
	if n.ExpansionMask&0x80 != 0 {
		r.Variants = append(r.Variants, "reserved expansion audio bit")
	}
	if n.RegionFlags&0xfc != 0 {
		r.Variants = append(r.Variants, "reserved NES region bits")
	}
	for _, field := range creditFields {
		if r.Credits[field] == "" {
			r.Missing = append(r.Missing, field)
		}
	}
	if comparable && len(r.Variants) == 0 {
		r.ProgramProfileSHA256 = n.programProfile(program)
	}
}

// Match program bytes and native layout under the same declared playback
// settings. The starting selection, title, and playlist are presentation.
func (n *NES) programProfile(program []byte) string {
	var settings [22]byte
	le.PutUint16(settings[0:], n.load)
	le.PutUint16(settings[2:], n.init)
	le.PutUint16(settings[4:], n.play)
	le.PutUint16(settings[6:], n.ntsc)
	le.PutUint16(settings[8:], n.pal)
	copy(settings[10:18], n.banks[:])
	settings[18], settings[19], settings[20] = n.RegionFlags, n.ExpansionMask, byte(n.NativeCount)
	if n.banked {
		settings[21] = 1
	}
	h := sha256.New()
	h.Write([]byte("cirrus-nes-program-v1\x00"))
	h.Write(settings[:])
	h.Write(program)
	return fmt.Sprintf("%x", h.Sum(nil))
}
