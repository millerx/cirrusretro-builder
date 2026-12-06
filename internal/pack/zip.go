package pack

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"sort"
)

type extent struct{ start, end int64 }

// Check the classic directory before archive/zip uses it to allocate entries.
// Local offsets come from the directory, which need not be in payload order.
func checkDirectory(r io.ReaderAt, size int64) error {
	var end [22]byte
	if size < 22 {
		return fmt.Errorf("truncated ZIP")
	}
	if _, err := r.ReadAt(end[:], size-22); err != nil {
		return err
	}
	le := binary.LittleEndian
	count := int(le.Uint16(end[10:]))
	length := int64(le.Uint32(end[12:]))
	offset := int64(le.Uint32(end[16:]))
	if string(end[:4]) != "PK\x05\x06" || le.Uint32(end[4:]) != 0 || le.Uint16(end[20:]) != 0 ||
		int(le.Uint16(end[8:])) != count || count == 0 || count > v2Payloads+1 || length > v2Directory || offset+length != size-22 {
		return fmt.Errorf("invalid or oversized ZIP directory")
	}
	dir := make([]byte, length)
	if _, err := r.ReadAt(dir, offset); err != nil {
		return err
	}
	// Go also consults a ZIP64 locator for a directory size of exactly 65535.
	if length == 0xffff && string(dir[len(dir)-20:len(dir)-16]) == "PK\x06\x07" {
		return fmt.Errorf("ZIP64 directory outside classic profile")
	}
	members := make([]extent, 0, count)
	for range count {
		if len(dir) < 46 || string(dir[:4]) != "PK\x01\x02" || le.Uint16(dir[34:]) != 0 {
			return fmt.Errorf("invalid ZIP directory entry")
		}
		nameLen := int(le.Uint16(dir[28:]))
		extraLen := int(le.Uint16(dir[30:]))
		next := 46 + nameLen + extraLen + int(le.Uint16(dir[32:]))
		if next > len(dir) {
			return fmt.Errorf("truncated ZIP directory entry")
		}
		if !classicExtras(dir[46+nameLen : 46+nameLen+extraLen]) {
			return fmt.Errorf("unsupported ZIP extra fields")
		}
		entry, err := checkLocal(r, dir[:46], dir[46:46+nameLen], offset)
		if err != nil {
			return err
		}
		members = append(members, entry)
		dir = dir[next:]
	}
	if len(dir) != 0 {
		return fmt.Errorf("unexpected ZIP directory records")
	}
	sort.Slice(members, func(i, j int) bool { return members[i].start < members[j].start })
	var pos int64
	for _, m := range members {
		if m.start != pos {
			return fmt.Errorf("gap or overlap between ZIP members")
		}
		pos = m.end
	}
	if pos != offset {
		return fmt.Errorf("unexpected data before ZIP directory")
	}
	return nil
}

func classicExtras(extra []byte) bool {
	le := binary.LittleEndian
	for len(extra) > 0 {
		if len(extra) < 4 || le.Uint16(extra) == 1 {
			return false
		}
		next := 4 + int(le.Uint16(extra[2:]))
		if next > len(extra) {
			return false
		}
		extra = extra[next:]
	}
	return true
}

func checkLocal(r io.ReaderAt, central, name []byte, directory int64) (extent, error) {
	le := binary.LittleEndian
	start := int64(le.Uint32(central[42:]))
	var h [30]byte
	if _, err := r.ReadAt(h[:], start); err != nil {
		return extent{}, err
	}
	if string(h[:4]) != "PK\x03\x04" || !bytes.Equal(h[4:14], central[6:16]) || int(le.Uint16(h[26:])) != len(name) {
		return extent{}, fmt.Errorf("inconsistent local ZIP header for %q", name)
	}
	extraLen := int(le.Uint16(h[28:]))
	fields := make([]byte, len(name)+extraLen)
	if _, err := r.ReadAt(fields, start+30); err != nil {
		return extent{}, err
	}
	if !bytes.Equal(fields[:len(name)], name) || !classicExtras(fields[len(name):]) {
		return extent{}, fmt.Errorf("invalid local name or extra fields for %q", name)
	}
	end := start + 30 + int64(len(fields)) + int64(le.Uint32(central[20:]))
	descriptor := le.Uint16(h[6:])&8 != 0
	for i := 14; i < 26; i += 4 {
		if descriptor && le.Uint32(h[i:]) == 0 {
			continue
		}
		if le.Uint32(h[i:]) != le.Uint32(central[i+2:]) {
			return extent{}, fmt.Errorf("inconsistent local CRC or size for %q", name)
		}
	}
	if descriptor {
		var d [16]byte
		if _, err := r.ReadAt(d[:], end); err != nil {
			return extent{}, err
		}
		switch {
		case string(d[:4]) == "PK\x07\x08" && bytes.Equal(d[4:], central[16:28]):
			end += 16
		case bytes.Equal(d[:12], central[16:28]):
			end += 12
		default:
			return extent{}, fmt.Errorf("invalid data descriptor for %q", name)
		}
	}
	if end > directory {
		return extent{}, fmt.Errorf("ZIP member exceeds data area")
	}
	return extent{start, end}, nil
}
