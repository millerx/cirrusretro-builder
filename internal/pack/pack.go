// Package pack reads and validates version 1 Cirrus collections without extracting files.
package pack

import (
	"github.com/millerx/cirrusretro-builder/internal/music"

	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"
)

// These limits apply to the existing v1 archive envelope.
const (
	MaxArchiveBytes  = 32 << 20
	MaxManifestBytes = 1 << 20
	MaxPayloads      = 255
	maxMembers       = MaxPayloads + 1
)

type Manifest struct {
	SchemaVersion int    `json:"schema_version"`
	Collection    string `json:"collection_id"`
	Revision      int    `json:"revision"`
	Games         []Game `json:"games"`
	Files         []File `json:"files"`
}
type Game struct {
	ID            string       `json:"id"`
	Title         string       `json:"title"`
	ReleaseRegion string       `json:"release_region"`
	Soundtracks   []Soundtrack `json:"soundtracks"`
}
type Soundtrack struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Tracks []Track `json:"tracks"`
}
type Track struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	File  string `json:"file"`
	Index int    `json:"index"`
}
type File struct {
	Path         string `json:"path"`
	SHA256       string `json:"sha256"`
	SourceRegion string `json:"source_region"`
	Source       string `json:"source"`
	Rights       string `json:"rights"`
}

var id = regexp.MustCompile("^[a-z][a-z0-9-]{0,63}$")
var member = regexp.MustCompile(`^music/[a-z][a-z0-9-]{0,63}\.(nsf|spc|vgm)$`)
var region = regexp.MustCompile("^(?:[A-Z]{2}|unknown|world)$")

func label(s string) bool { return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= 256 }

// Read checks both the ZIP envelope and every referenced byte before returning metadata.
func Read(name string) (*Manifest, error) {
	return readPack(name, nil)
}

// A comparison can reuse native validation for bytes already authenticated in
// this invocation. Both archives still undergo envelope, CRC and SHA checks.
func readPack(name string, profiles map[string]int) (*Manifest, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() > MaxArchiveBytes {
		return nil, fmt.Errorf("expected regular archive up to 32 MiB")
	}
	if err := checkDirectory(f, st.Size()); err != nil {
		return nil, err
	}
	z, err := zip.NewReader(f, st.Size())
	if err != nil {
		return nil, err
	}
	if len(z.File) > maxMembers {
		return nil, fmt.Errorf("too many entries")
	}
	entries := map[string]*zip.File{}
	var total uint64
	for _, e := range z.File {
		limit := uint64(music.MaxBytes)
		if e.Name == "manifest.json" {
			limit = MaxManifestBytes
		} else if !member.MatchString(e.Name) {
			return nil, fmt.Errorf("invalid member %q", e.Name)
		}
		if entries[e.Name] != nil || !e.Mode().IsRegular() || e.Flags & ^uint16(0x808) != 0 || e.Method != zip.Store || e.UncompressedSize64 > limit || e.UncompressedSize64 != e.CompressedSize64 {
			return nil, fmt.Errorf("invalid ZIP entry %q", e.Name)
		}
		total += e.UncompressedSize64
		if total > MaxArchiveBytes {
			return nil, fmt.Errorf("collection exceeds 32 MiB")
		}
		entries[e.Name] = e
	}
	read := func(name string) ([]byte, error) {
		e := entries[name]
		if e == nil {
			return nil, fmt.Errorf("missing %q", name)
		}
		r, err := e.Open()
		if err != nil {
			return nil, err
		}
		defer r.Close()
		b, err := io.ReadAll(io.LimitReader(r, int64(e.UncompressedSize64)+1))
		if err == nil && (uint64(len(b)) != e.UncompressedSize64 || crc32.ChecksumIEEE(b) != e.CRC32) {
			return nil, fmt.Errorf("size or CRC mismatch for %q", name)
		}
		return b, err
	}
	data, err := read("manifest.json")
	if err != nil {
		return nil, err
	}
	m, err := decode(data)
	if err != nil {
		return nil, err
	}
	if len(m.Files) == 0 || len(m.Files)+1 != len(entries) {
		return nil, fmt.Errorf("inventory differs from archive")
	}
	counts := map[string]int{}
	for _, file := range m.Files {
		if !member.MatchString(file.Path) || counts[file.Path] != 0 || !region.MatchString(file.SourceRegion) || !label(file.Source) || !label(file.Rights) {
			return nil, fmt.Errorf("invalid file record %q", file.Path)
		}
		b, err := read(file.Path)
		if err != nil {
			return nil, err
		}
		if fmt.Sprintf("%x", sha256.Sum256(b)) != file.SHA256 {
			return nil, fmt.Errorf("checksum mismatch for %q", file.Path)
		}
		ext := path.Ext(file.Path)
		key := file.SHA256 + ext
		n := profiles[key]
		if n == 0 {
			n, err = music.TrackCount(ext, b)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", file.Path, err)
			}
			if profiles != nil {
				profiles[key] = n
			}
		}
		counts[file.Path] = n
	}
	if err := m.validate(counts); err != nil {
		return nil, err
	}
	return m, nil
}

func (m *Manifest) validate(counts map[string]int) error {
	if !id.MatchString(m.Collection) || m.Revision < 1 || m.Revision > 2147483647 || len(m.Games) == 0 {
		return fmt.Errorf("invalid collection metadata")
	}
	ids := map[string]bool{}
	record := func(key, title string) bool {
		if ids[key] || !id.MatchString(key) || !label(title) {
			return false
		}
		ids[key] = true
		return true
	}
	used := map[string]bool{}
	for _, g := range m.Games {
		if !record(g.ID, g.Title) || !region.MatchString(g.ReleaseRegion) || len(g.Soundtracks) == 0 {
			return fmt.Errorf("invalid game %q", g.ID)
		}
		for _, s := range g.Soundtracks {
			if !record(s.ID, s.Title) || len(s.Tracks) == 0 {
				return fmt.Errorf("invalid soundtrack %q", s.ID)
			}
			for _, t := range s.Tracks {
				if !record(t.ID, t.Title) || t.Index < 1 || t.Index > counts[t.File] {
					return fmt.Errorf("invalid track %q", t.ID)
				}
				used[t.File] = true
			}
		}
	}
	if len(used) != len(counts) {
		return fmt.Errorf("unreferenced payload")
	}
	return nil
}

func decode(data []byte) (*Manifest, error) {
	if !utf8.Valid(data) || !json.Valid(data) {
		return nil, fmt.Errorf("invalid UTF-8 JSON")
	}
	// The standard decoder accepts duplicate keys, case aliases and null scalars.
	// Enforce the interchange grammar before decoding to Go types.
	d := json.NewDecoder(bytes.NewReader(data))
	var walk func(int) error
	walk = func(depth int) error {
		if depth > 12 {
			return fmt.Errorf("metadata nested too deeply")
		}
		tok, err := d.Token()
		if err != nil {
			return err
		}
		if tok == nil {
			return fmt.Errorf("null metadata value")
		}
		switch tok {
		case json.Delim('{'):
			keys := map[string]bool{}
			for d.More() {
				k, err := d.Token()
				if err != nil {
					return err
				}
				key := k.(string)
				if keys[key] || strings.Trim(key, "abcdefghijklmnopqrstuvwxyz_") != "" && key != "sha256" {
					return fmt.Errorf("invalid or duplicate key %q", key)
				}
				keys[key] = true
				if err := walk(depth + 1); err != nil {
					return err
				}
			}
			_, err = d.Token()
		case json.Delim('['):
			for d.More() {
				if err := walk(depth + 1); err != nil {
					return err
				}
			}
			_, err = d.Token()
		}
		return err
	}
	if err := walk(0); err != nil {
		return nil, err
	}
	var m Manifest
	d = json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&m); err != nil {
		return nil, err
	}
	if m.SchemaVersion != 1 {
		return nil, fmt.Errorf("unsupported schema_version %d", m.SchemaVersion)
	}
	return &m, nil
}
