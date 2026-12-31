// Package pack reads and validates versioned Cirrus collections without extracting files.
package pack

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/millerx/cirrusretro-builder/internal/inventory"
	"github.com/millerx/cirrusretro-builder/internal/limits"
	"github.com/millerx/cirrusretro-builder/internal/music"
)

// These limits apply to the existing v1 archive envelope.
const (
	MaxArchiveBytes  = limits.V1Archive
	MaxManifestBytes = limits.V1Manifest
	MaxPayloads      = limits.V1Payloads
)

type Manifest struct {
	ConsoleImage  *ConsoleImage     `json:"console_image,omitempty"`
	BoxArt        *BoxArt           `json:"box_art,omitempty"`
	programs      map[string]string // Verified program signatures for comparing NES retags.
	SchemaVersion int               `json:"schema_version"`
	Collection    string            `json:"collection_id"`
	Console       string            `json:"console,omitempty"`
	Revision      int               `json:"revision"`
	Games         []Game            `json:"games"`
	Files         []File            `json:"files"`
}
type Game struct {
	Cover           *string      `json:"cover,omitempty"`
	OriginalLicense *string      `json:"original_license,omitempty"`
	ReleaseType     *string      `json:"release_type,omitempty"`
	ID              string       `json:"id"`
	Title           string       `json:"title"`
	ReleaseRegion   string       `json:"release_region"`
	Soundtracks     []Soundtrack `json:"soundtracks"`
}
type Soundtrack struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Attribution *string `json:"attribution,omitempty"`
	Tracks      []Track `json:"tracks"`
}
type Track struct {
	Composer    *string `json:"composer,omitempty"`
	DurationMS  *int32  `json:"duration_ms,omitempty"`
	FadeMS      *int32  `json:"fade_ms,omitempty"`
	SoundEffect *bool   `json:"sound_effect,omitempty"`
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	File        string  `json:"file"`
	Index       int     `json:"index"`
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
var v2member = regexp.MustCompile(`^music/[a-z][a-z0-9-]{0,63}\.(nsf|nsfe|spc|vgm)$`)
var region = regexp.MustCompile("^(?:[A-Z]{2}|unknown|world)$")

func label(s string) bool { return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= 256 }

// Read checks both the ZIP envelope and every referenced byte before returning metadata.
func Read(name string) (*Manifest, error) {
	return readPack(name, nil)
}

// A comparison can reuse native validation for bytes already authenticated in
// this invocation. Both archives still undergo envelope, CRC and SHA checks.
// ListeningOrder returns default queue positions after full archive validation.
func ListeningOrder(name string) (map[string][]string, error) {
	order := map[string][]string{}
	m, err := readWithOrder(name, nil, order)
	if err != nil {
		return nil, err
	}
	if m.SchemaVersion < 2 {
		return nil, fmt.Errorf("listening order requires schema v2 or v3")
	}
	return order, nil
}
func readPack(name string, profiles map[string]int) (*Manifest, error) {
	return readWithOrder(name, profiles, nil)
}
func readWithOrder(name string, profiles map[string]int, order map[string][]string) (*Manifest, error) {
	f, z, err := openArchive(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	entries := map[string]*zip.File{}
	var total uint64
	for _, e := range z.File {
		limit := uint64(music.MaxBytes)
		if e.Name == "manifest.json" {
			limit = v2Manifest
		} else if e.Name == pngPath || e.Name == jpegPath {
			limit = maxImage
		} else if !v2member.MatchString(e.Name) {
			return nil, fmt.Errorf("invalid member %q", e.Name)
		}
		if entries[e.Name] != nil || !e.Mode().IsRegular() || e.Flags & ^uint16(0x808) != 0 || e.Method != zip.Store || e.UncompressedSize64 > limit || e.UncompressedSize64 != e.CompressedSize64 {
			return nil, fmt.Errorf("invalid ZIP entry %q", e.Name)
		}
		total += e.UncompressedSize64
		if total > v2Archive {
			return nil, fmt.Errorf("collection exceeds 256 MiB")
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
	limits := envelope(m.SchemaVersion)
	var end [22]byte
	if _, err := f.ReadAt(end[:], st.Size()-22); err != nil {
		return nil, err
	}
	extra := 1
	if m.ConsoleImage != nil {
		extra++
	}
	if st.Size() > int64(limits.archive) || len(entries) > limits.files+extra || binary.LittleEndian.Uint32(end[12:]) > uint32(limits.directory) {
		return nil, fmt.Errorf("archive exceeds v%d limits", m.SchemaVersion)
	}
	if len(m.Files) == 0 || len(m.Files)+extra != len(entries) {
		return nil, fmt.Errorf("inventory differs from archive")
	}
	if m.SchemaVersion == 3 {
		if err := m.validateArtwork(read); err != nil {
			return nil, err
		}
	}
	counts := map[string]int{}
	m.programs = map[string]string{}
	native := map[string]*inventory.NES{}
	trackCount := 0
	for _, file := range m.Files {
		if !limits.names.MatchString(file.Path) || counts[file.Path] != 0 || !region.MatchString(file.SourceRegion) || !label(file.Source) || !label(file.Rights) {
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
		key := fmt.Sprintf("%d/%s%s", m.SchemaVersion, file.SHA256, ext)
		n := profiles[key]
		if m.SchemaVersion >= 2 && (ext == ".nsf" || ext == ".nsfe") {
			info, err := inventory.PlayerNES(b)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", file.Path, err)
			}
			if "."+info.Format != ext {
				return nil, fmt.Errorf("music format differs from extension")
			}
			n = info.NES.NativeCount
			// Only index, playlist, classification and timing presence are needed
			// after this member. Release untrusted display strings immediately.
			for i := range info.NES.Tracks {
				info.NES.Tracks[i].Title = ""
				info.NES.Tracks[i].Author = ""
			}
			info.NES.UninspectedChunks = nil
			native[file.Path] = info.NES
			m.programs[file.Path] = info.ProgramProfileSHA256
		} else if n == 0 {
			n, err = music.TrackCount(ext, b)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", file.Path, err)
			}
			if profiles != nil {
				profiles[key] = n
			}
		}
		if m.SchemaVersion == 1 && profiles != nil && ext == ".nsf" {
			if info, err := inventory.PlayerNES(b); err == nil {
				m.programs[file.Path] = info.ProgramProfileSHA256
			}
		}
		if m.SchemaVersion >= 2 {
			trackCount += n
			if trackCount > v2Tracks {
				return nil, fmt.Errorf("too many native tracks")
			}
		}
		counts[file.Path] = n
	}
	if m.SchemaVersion >= 2 {
		if err := m.validateV2(counts, native); err != nil {
			return nil, err
		}
	}
	if err := m.validate(counts); err != nil {
		return nil, err
	}
	if order != nil && m.SchemaVersion >= 2 {
		m.listeningOrder(native, counts, order)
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
	var header struct {
		Version int `json:"schema_version"`
	}
	if err := json.Unmarshal(data, &header); err != nil {
		return nil, err
	}
	if header.Version != 1 && header.Version != 2 && header.Version != 3 {
		return nil, fmt.Errorf("unsupported schema_version %d", header.Version)
	}
	if len(data) > envelope(header.Version).manifest {
		return nil, fmt.Errorf("oversized manifest")
	}
	// The standard decoder accepts duplicate keys, case aliases and null scalars.
	// Enforce the interchange grammar before decoding to Go types.
	d := json.NewDecoder(bytes.NewReader(data))
	totals := map[string]int{}
	var walk func(int, string) error
	walk = func(depth int, field string) error {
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
				if header.Version < 3 && (key == "console_image" || key == "box_art" || key == "cover") {
					return fmt.Errorf("artwork requires v3")
				}
				if header.Version == 1 && v2Field(key) {
					return fmt.Errorf("v2 field %q in v1 manifest", key)
				}
				if len(keys) >= 16 || keys[key] || strings.Trim(key, "abcdefghijklmnopqrstuvwxyz_") != "" && key != "sha256" {
					return fmt.Errorf("invalid or duplicate key %q", key)
				}
				keys[key] = true
				if err := walk(depth+1, key); err != nil {
					return err
				}
			}
			_, err = d.Token()
		case json.Delim('['):
			for d.More() {
				if header.Version >= 2 {
					totals[field]++
					if totals[field] > arrayLimit(field) {
						return fmt.Errorf("too many %s entries", field)
					}
				}
				if err := walk(depth+1, ""); err != nil {
					return err
				}
			}
			_, err = d.Token()
		}
		return err
	}
	if err := walk(0, ""); err != nil {
		return nil, err
	}
	var m Manifest
	d = json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err := d.Decode(&m); err != nil {
		return nil, err
	}

	return &m, nil
}

func openArchive(name string) (*os.File, *zip.Reader, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, nil, err
	}
	st, err := f.Stat()
	if err == nil && (!st.Mode().IsRegular() || st.Size() > v2Archive) {
		err = fmt.Errorf("expected regular archive up to 256 MiB")
	}
	if err == nil {
		err = checkDirectory(f, st.Size())
	}
	var z *zip.Reader
	if err == nil {
		z, err = zip.NewReader(f, st.Size())
	}
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	return f, z, nil
}
