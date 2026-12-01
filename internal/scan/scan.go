// Package scan identifies user-supplied music within a local directory.
package scan

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/millerx/cirrusretro-builder/internal/inventory"
	"github.com/millerx/cirrusretro-builder/internal/music"
)

// A source track is selected by (SHA256, one-based index through Tracks).
type Record struct {
	Path            string            `json:"path"`
	Status          string            `json:"status"`
	Format          string            `json:"format,omitempty"`
	Reason          string            `json:"reason,omitempty"`
	SHA256          string            `json:"sha256,omitempty"`
	DuplicateOf     string            `json:"duplicate_of,omitempty"`
	Tracks          int               `json:"track_count,omitempty"`
	Start           int               `json:"starting_track,omitempty"`
	Tags            map[string]string `json:"tags,omitempty"`
	Raw             map[string][]byte `json:"raw_tags,omitempty"`
	Missing         []string          `json:"missing,omitempty"`
	PSGClock        uint32            `json:"psg_clock_hz,omitempty"`
	InventoryOnly   bool              `json:"inventory_only,omitempty"`
	DeclaredSamples *uint32           `json:"declared_samples,omitempty"`
}

// Walk visits each non-directory entry in lexical walk order. Read and output
// errors abort the scan, so consumers can distinguish an incomplete inventory.
func Walk(dir string, emit func(Record) error) error {
	return walk(dir, false, emit)
}

// WalkCatalog includes inspected NES candidates beyond the v1 profiles in private curation.
func WalkCatalog(dir string, emit func(Record) error) error {
	return walk(dir, true, emit)
}

func walk(dir string, includeInventoryNES bool, emit func(Record) error) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	tree := root.FS()
	seen := make(map[string]string)
	return fs.WalkDir(tree, ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !utf8.ValidString(name) {
			return fmt.Errorf("non-UTF-8 source path %q", name)
		}
		if entry.IsDir() {
			return nil
		}
		rec := Record{Path: name, Status: "skipped"}
		if !entry.Type().IsRegular() {
			rec.Reason = "not a regular file"
			return emit(rec)
		}
		if err := inspect(tree, &rec, includeInventoryNES); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if rec.SHA256 != "" {
			if first, ok := seen[rec.SHA256]; ok {
				rec.DuplicateOf = first
			} else {
				seen[rec.SHA256] = name
			}
		}
		return emit(rec)
	})
}

func inspect(tree fs.FS, rec *Record, includeInventoryNES bool) error {
	f, err := tree.Open(rec.Path)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() {
		return fmt.Errorf("file type changed during scan")
	}
	header, err := io.ReadAll(io.LimitReader(f, 32))
	if err != nil {
		return err
	}
	rec.Format = music.DetectFormat(header)
	switch rec.Format {
	case "nsfe":
		if includeInventoryNES {
			break
		}
		fallthrough
	case "gzip":
		rec.Status, rec.Reason = "unsupported", "outside the v1 raw music profiles"
		return nil
	case "":
		rec.Reason = "unrecognized signature"
		return nil
	}
	rec.Status = "rejected"
	if st.Size() > music.MaxBytes {
		rec.Reason = "payload exceeds 8 MiB"
		return nil
	}
	body, err := io.ReadAll(io.LimitReader(f, int64(music.MaxBytes+1-len(header))))
	if err != nil {
		return err
	}
	b := append(header, body...)
	n, profileErr := music.TrackCount("."+rec.Format, b)
	if profileErr != nil {
		if includeInventoryNES && (rec.Format == "nsf" || rec.Format == "nsfe") {
			r := inventory.InspectNES(b)
			if r.Status == "inspected" {
				rec.Status, rec.Tracks, rec.Start = "supported", r.NES.NativeCount, r.NES.Start
				rec.SHA256, rec.Tags, rec.InventoryOnly = r.SHA256, r.Credits, true
				return nil
			}
		}
		rec.Reason = profileErr.Error()
		return nil
	}
	rec.Status, rec.Tracks = "supported", n
	rec.SHA256 = fmt.Sprintf("%x", sha256.Sum256(b))
	switch rec.Format {
	case "nsf":
		rec.Start = int(b[7])
		rec.tag("game", b[14:46])
		rec.tag("artist", b[46:78])
		rec.tag("copyright", b[78:110])
	case "spc":
		if b[35] == 0x1a {
			rec.tag("track", b[0x2e:0x4e])
			rec.tag("game", b[0x4e:0x6e])
			rec.tag("dumper", b[0x6e:0x7e])
			rec.tag("comment", b[0x7e:0x9e])
			// ID666 has two overlapping layouts. Only select the text
			// artist offset when the date carries its textual delimiters.
			rec.Raw["id666_tail"] = bytes.Clone(b[0x9e:0xd3])
			if b[0xa0] == '/' && b[0xa3] == '/' {
				rec.tag("artist", b[0xb1:0xd1])
			}
		}
	case "vgm":
		rec.PSGClock = binary.LittleEndian.Uint32(b[12:])
		samples := binary.LittleEndian.Uint32(b[24:])
		rec.DeclaredSamples = &samples
	}
	for _, key := range []string{"game", "track", "artist"} {
		if rec.Tags[key] == "" {
			rec.Missing = append(rec.Missing, key)
		}
	}
	return nil
}

func (r *Record) tag(key string, field []byte) {
	if r.Raw == nil {
		r.Raw = make(map[string][]byte)
		r.Tags = make(map[string]string)
	}
	r.Raw[key] = bytes.Clone(field)
	value, _, _ := bytes.Cut(field, []byte{0})
	if text := strings.TrimSpace(strings.ToValidUTF8(string(value), "�")); text != "" {
		r.Tags[key] = text
	}
}
