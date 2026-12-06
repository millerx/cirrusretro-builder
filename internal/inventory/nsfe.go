package inventory

import (
	"bytes"
	"fmt"
)

const (
	maxChunks    = 4096
	maxTextField = 4096
	maxTrackList = 65536
)

func inspectNSFe(r *File, b []byte, player bool) error {
	chunks := make(map[string][]byte)
	var ended bool
	var uninspected []string
	comparable := true
	for rest := b[4:]; len(rest) > 0; {
		if len(chunks) >= maxChunks {
			r.Variants = append(r.Variants, "NSFe chunk count exceeds inventory limit")
			return nil
		}
		if len(rest) < 8 {
			return fmt.Errorf("truncated NSFe chunk header")
		}
		size, name := le.Uint32(rest), string(rest[4:8])
		rest = rest[8:]
		if uint64(size) > uint64(len(rest)) {
			return fmt.Errorf("truncated NSFe chunk %q", name)
		}
		if _, exists := chunks[name]; exists {
			return fmt.Errorf("duplicate NSFe chunk %q", name)
		}
		chunk := rest[:size]
		rest = rest[size:]
		chunks[name] = chunk
		if player {
			if err := checkPlayerChunk(name, chunk, rest, chunks); err != nil {
				return err
			}
		}
		switch name {
		case "DATA":
			if _, ok := chunks["INFO"]; !ok {
				return fmt.Errorf("NSFe DATA precedes INFO")
			}
		case "NEND":
			ended = true
			if size != 0 || len(rest) != 0 {
				r.Notes = append(r.Notes, "ignored nonempty NEND or trailing bytes")
			}
			rest = nil
		case "INFO", "BANK", "RATE", "auth", "tlbl", "taut", "time", "fade", "plst", "psfx":
		case "text":
			uninspected = append(uninspected, name)
		case "NSF2", "VRC7":
			comparable = false
		case "mixe", "regn":
			uninspected = append(uninspected, name)
			comparable = false
		default:
			uninspected = append(uninspected, name)
			comparable = false
			if name[0] >= 'A' && name[0] <= 'Z' {
				r.Variants = append(r.Variants, fmt.Sprintf("unknown required NSFe chunk %q", name))
			}
		}
	}
	info, program := chunks["INFO"], chunks["DATA"]
	if !ended || len(info) < 9 || program == nil {
		return fmt.Errorf("NSFe requires INFO (at least 9 bytes), DATA and NEND")
	}
	n := &NES{NativeCount: int(info[8]), Start: 1, RegionFlags: info[6], ExpansionMask: info[7], UninspectedChunks: uninspected}
	r.NES = n
	n.setAddresses(info)
	if len(info) >= 10 {
		n.Start += int(info[9])
	}
	bank, banked := chunks["BANK"]
	n.banked = banked
	copy(n.banks[:], bank)
	if rate, ok := chunks["RATE"]; ok {
		if len(rate) != 2 && len(rate) != 4 && len(rate) != 6 {
			return fmt.Errorf("invalid NSFe RATE length")
		}
		n.ntsc = le.Uint16(rate)
		if len(rate) >= 4 {
			n.pal = le.Uint16(rate[2:])
		}
		comparable = comparable && len(rate) < 6
	}
	if flags, ok := chunks["NSF2"]; ok {
		if len(flags) != 1 {
			return fmt.Errorf("invalid NSFe NSF2 length")
		}
		value := flags[0]
		n.NSF2Flags = &value
		r.Variants = append(r.Variants, "NSFe NSF2 extensions")
	}
	if err := n.validateProgram(len(program), player); err != nil {
		return err
	}
	if vrc7, ok := chunks["VRC7"]; ok {
		if len(vrc7) != 1 && len(vrc7) != 129 && len(vrc7) != 153 {
			return fmt.Errorf("invalid NSFe VRC7 length")
		}
		if vrc7[0] > 1 {
			r.Variants = append(r.Variants, fmt.Sprintf("unknown NSFe VRC7 device %d", vrc7[0]))
		}
	}
	if err := readNSFeMetadata(r, chunks); err != nil {
		return err
	}
	r.finishNES(program, comparable && len(program) > 0)
	if vrc7 := chunks["VRC7"]; len(vrc7) > 0 && vrc7[0] == 1 {
		for i, chip := range n.Chips {
			if chip == "VRC7" {
				n.Chips[i] = "YM2413"
			}
		}
	}
	return nil
}

func readNSFeMetadata(r *File, chunks map[string][]byte) error {
	n := r.NES
	n.Tracks = make([]Track, n.NativeCount)
	for i := range n.Tracks {
		n.Tracks[i].Index = i + 1
	}
	for _, name := range []string{"auth", "tlbl", "taut"} {
		chunk := chunks[name]
		fields := len(n.Tracks)
		if name == "auth" {
			fields = len(creditFields)
		}
		for i := 0; i < fields && len(chunk) > 0; i++ {
			field, rest, found := bytes.Cut(chunk, []byte{0})
			if !found {
				return fmt.Errorf("unterminated NSFe %s field", name)
			}
			chunk = rest
			if len(field) > maxTextField {
				r.Variants = append(r.Variants, "oversized NSFe "+name+" field")
				break
			}
			if name == "auth" {
				key := creditFields[i]
				if value := r.displayText(key, field); value != "" {
					r.setCredit(key, value)
				}
			} else {
				track := &n.Tracks[i]
				if name == "tlbl" {
					track.Title = r.displayText(fmt.Sprintf("track.%d.title", track.Index), field)
				} else {
					track.Author = r.displayText(fmt.Sprintf("track.%d.author", track.Index), field)
				}
			}
		}
	}
	for _, name := range []string{"time", "fade"} {
		chunk := chunks[name]
		chunk = chunk[:min(len(chunk), 4*len(n.Tracks))]
		if len(chunk)%4 != 0 {
			return fmt.Errorf("partial NSFe %s entry", name)
		}
		for i := range len(chunk) / 4 {
			ms := int32(le.Uint32(chunk[4*i:]))
			if name == "time" {
				n.Tracks[i].DurationMS = &ms
			} else {
				n.Tracks[i].FadeMS = &ms
			}
		}
	}
	for _, name := range []string{"plst", "psfx"} {
		chunk, exists := chunks[name]
		if !exists {
			continue
		}
		if len(chunk) > maxTrackList {
			r.Variants = append(r.Variants, "oversized NSFe "+name+" list")
			continue
		}
		indices := make([]int, 0, len(chunk))
		for _, index := range chunk {
			if int(index) >= n.NativeCount {
				return fmt.Errorf("out-of-range native index in NSFe %s", name)
			}
			indices = append(indices, int(index)+1)
			if name == "psfx" {
				n.Tracks[index].SoundEffect = true
			}
		}
		if name == "plst" {
			n.Playlist = &indices
		} else {
			n.SoundEffects = &indices
		}
	}
	var titles, durations, fades int
	for _, track := range n.Tracks {
		if track.Title != "" {
			titles++
		}
		if track.DurationMS != nil && *track.DurationMS >= 0 {
			durations++
		}
		if track.FadeMS != nil && *track.FadeMS >= 0 {
			fades++
		}
	}
	for i, count := range []int{titles, durations, fades} {
		if count < n.NativeCount {
			r.Missing = append(r.Missing, []string{"track_title", "duration_ms", "fade_ms"}[i])
		}
	}
	return nil
}
