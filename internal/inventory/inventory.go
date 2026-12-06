// Package inventory inspects local music sources without running or modifying them.
package inventory

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"unicode/utf8"

	"github.com/millerx/cirrusretro-builder/internal/music"
)

type File struct {
	playerText           bool
	Kind                 string            `json:"kind"`
	Path                 string            `json:"path"`
	Bytes                int64             `json:"bytes"`
	Format               string            `json:"format,omitempty"`
	Status               string            `json:"status"`
	Reason               string            `json:"reason,omitempty"`
	SHA256               string            `json:"sha256,omitempty"`
	DuplicateOf          string            `json:"duplicate_of,omitempty"`
	ProgramProfileSHA256 string            `json:"program_profile_sha256,omitempty"`
	EquivalentProgramTo  string            `json:"equivalent_program_to,omitempty"`
	V1ProfileAccepted    bool              `json:"v1_payload_profile_accepted"`
	NES                  *NES              `json:"nes,omitempty"`
	Credits              map[string]string `json:"embedded_credits,omitempty"`
	Missing              []string          `json:"missing,omitempty"`
	AmbiguousText        map[string][]byte `json:"ambiguous_text_bytes,omitempty"`
	Variants             []string          `json:"unsupported_variants,omitempty"`
	Notes                []string          `json:"notes,omitempty"`
}

type FormatTotals struct {
	Files              int   `json:"files"`
	Bytes              int64 `json:"bytes"`
	UniqueFiles        int   `json:"unique_inspected_files"`
	UniqueBytes        int64 `json:"unique_inspected_bytes"`
	UniqueNativeTracks int64 `json:"unique_inspected_native_subsongs"`
}

type Summary struct {
	Kind                     string                  `json:"kind"`
	InventoryVersion         int                     `json:"inventory_version"`
	RegularFiles             int                     `json:"regular_files"`
	SourceBytes              int64                   `json:"source_bytes"`
	Formats                  map[string]FormatTotals `json:"formats"`
	Statuses                 map[string]int          `json:"statuses"`
	NativeSubsongs           int64                   `json:"reported_native_subsongs"`
	Expansions               map[string]int          `json:"expansion_files"`
	FilesMissingMetadata     int                     `json:"files_missing_metadata"`
	FilesWithAmbiguousText   int                     `json:"files_with_ambiguous_text"`
	ExactDuplicates          int                     `json:"exact_duplicate_files"`
	CrossFormatProgramGroups int                     `json:"cross_format_program_groups"`
	V1                       Capacity                `json:"v1_capacity"`
}

type programSources struct{ nsf, nsfe string }

// Walk streams a file record for each non-directory entry in lexical order.
// Filesystem and output errors stop the walk before a summary is returned.
func Walk(dir string, emit func(File) error) (Summary, error) {
	return walk(dir, false, emit)
}

// WalkPlayer checks every supplied entry against the v2 personal NES profiles.
func WalkPlayer(dir string, emit func(File) error) (Summary, error) { return walk(dir, true, emit) }
func walk(dir string, player bool, emit func(File) error) (Summary, error) {
	s := Summary{
		Kind: "summary", InventoryVersion: 1,
		Formats: make(map[string]FormatTotals), Statuses: make(map[string]int),
		Expansions: make(map[string]int), V1: newCapacity(),
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Summary{}, err
	}
	defer root.Close()
	seen := make(map[string]string)
	programs := make(map[string]programSources)
	err = fs.WalkDir(root.FS(), ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !utf8.ValidString(name) {
			return fmt.Errorf("non-UTF-8 source path %q", name)
		}
		if entry.IsDir() {
			return nil
		}
		r := File{Kind: "file", Path: name, Status: "skipped", Reason: "not a regular file"}
		if entry.Type().IsRegular() {
			if err := inspectFile(root, entry, &r, player); err != nil {
				return fmt.Errorf("%q: %w", name, err)
			}
			if r.Bytes > math.MaxInt64-s.SourceBytes {
				return fmt.Errorf("source byte count exceeds inventory range")
			}
			s.RegularFiles++
			s.SourceBytes += r.Bytes
			format := r.Format
			if format == "" {
				format = "unrecognized"
			}
			totals := s.Formats[format]
			totals.Files++
			totals.Bytes += r.Bytes
			s.Formats[format] = totals
		}
		if len(r.Missing) != 0 {
			s.FilesMissingMetadata++
		}
		if len(r.AmbiguousText) != 0 {
			s.FilesWithAmbiguousText++
		}
		if r.NES != nil {
			s.NativeSubsongs += int64(r.NES.NativeCount)
			for _, chip := range r.NES.Chips {
				s.Expansions[chip]++
			}
		}
		if r.SHA256 != "" {
			r.DuplicateOf = seen[r.SHA256]
			if r.DuplicateOf == "" {
				seen[r.SHA256] = name
			} else {
				s.ExactDuplicates++
			}
		}
		if r.DuplicateOf == "" {
			if key := r.ProgramProfileSHA256; key != "" {
				group := programs[key]
				own, other := &group.nsf, group.nsfe
				if r.Format == "nsfe" {
					own, other = &group.nsfe, group.nsf
				}
				r.EquivalentProgramTo = other
				if *own == "" {
					*own = name
					programs[key] = group
					if other != "" {
						s.CrossFormatProgramGroups++
					}
				}
			}
			if r.Status == "inspected" {
				totals := s.Formats[r.Format]
				totals.UniqueFiles++
				totals.UniqueBytes += r.Bytes
				totals.UniqueNativeTracks += int64(r.NES.NativeCount)
				s.Formats[r.Format] = totals
				if r.V1ProfileAccepted {
					s.V1.add(r.Bytes, r.NES.NativeCount)
				}
			}
		}
		s.Statuses[r.Status]++
		return emit(r)
	})
	if err != nil {
		return Summary{}, err
	}
	s.V1.finish()
	return s, nil
}

func inspectFile(root *os.Root, entry fs.DirEntry, r *File, player bool) error {
	before, err := entry.Info()
	if err != nil {
		return err
	}
	if !before.Mode().IsRegular() {
		return fmt.Errorf("source type changed during inventory")
	}
	f, err := root.OpenFile(r.Path, os.O_RDONLY|sourceOpenFlags, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() || !os.SameFile(before, st) {
		return fmt.Errorf("source changed during inventory")
	}
	r.Bytes = st.Size()
	header, err := io.ReadAll(io.LimitReader(f, 32))
	if err != nil {
		return err
	}
	r.Format = detect(header)
	switch r.Format {
	case "nsf", "nsfe":
		if r.Bytes > music.MaxBytes {
			r.Status, r.Reason = "unsupported", "source exceeds 8 MiB inventory limit"
			return nil
		}
	case "":
		r.Reason = "unrecognized signature"
		return nil
	default:
		r.Status, r.Reason = "unsupported", "outside the NES inventory profiles"
		return nil
	}
	body, err := io.ReadAll(io.LimitReader(f, int64(music.MaxBytes+1-len(header))))
	if err != nil {
		return err
	}
	b := append(header, body...)
	after, err := f.Stat()
	if err != nil {
		return err
	}
	if int64(len(b)) != r.Bytes || after.Size() != st.Size() || !after.ModTime().Equal(st.ModTime()) {
		return fmt.Errorf("source changed during inventory")
	}
	if player {
		info, err := PlayerNES(b)
		r.SHA256 = fmt.Sprintf("%x", sha256.Sum256(b))
		if err != nil {
			r.Status, r.Reason = "unsupported", err.Error()
			return nil
		}
		info.Path, info.Kind, info.SHA256, info.Status = r.Path, r.Kind, r.SHA256, "inspected"
		*r = info
	} else {
		inspectNES(r, b)
	}
	return nil
}

// InspectNES uses the inventory profile on an already opened source payload.
func InspectNES(b []byte) File {
	r := File{Format: music.DetectFormat(b), Bytes: int64(len(b))}
	if r.Format != "nsf" && r.Format != "nsfe" {
		r.Status, r.Reason = "unsupported", "outside the NES inventory profiles"
		return r
	}
	if len(b) > music.MaxBytes {
		r.Status, r.Reason = "unsupported", "source exceeds 8 MiB inventory limit"
		return r
	}
	inspectNES(&r, b)
	return r
}

func inspectNES(r *File, b []byte) {
	r.SHA256 = fmt.Sprintf("%x", sha256.Sum256(b))
	parsed := *r
	var err error
	if r.Format == "nsf" {
		_, profileErr := music.TrackCount(".nsf", b)
		parsed.V1ProfileAccepted = profileErr == nil
		err = inspectNSF(&parsed, b)
	} else {
		err = inspectNSFe(&parsed, b, false)
		if err != nil {
			// The Player can map ROM beyond the initial flat NSFe window.
			if compatible, profileErr := PlayerNES(b); profileErr == nil {
				parsed = compatible
				parsed.SHA256 = r.SHA256
				parsed.Path = r.Path
				parsed.Kind = r.Kind
				err = nil
			}
		}
	}
	if err != nil {
		r.Status, r.Reason = "malformed", err.Error()
		return
	}
	parsed.Status, parsed.Reason = "inspected", ""
	if len(parsed.Variants) != 0 {
		parsed.Status = "unsupported"
	}
	*r = parsed
}

func detect(header []byte) string {
	switch {
	case bytes.HasPrefix(header, []byte("7z\xbc\xaf\x27\x1c")):
		return "7z"
	case bytes.HasPrefix(header, []byte("Rar!\x1a\x07")):
		return "rar"
	case bytes.HasPrefix(header, []byte("PK\x03\x04")), bytes.HasPrefix(header, []byte("PK\x05\x06")):
		return "zip"
	default:
		return music.DetectFormat(header)
	}
}
