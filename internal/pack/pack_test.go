package pack

import (
	"github.com/millerx/cirrusretro-builder/internal/music"

	"archive/zip"
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReferenceArchives(t *testing.T) {
	for _, name := range []string{"multi-nsf", "single-vgm"} {
		m, err := Read("../../examples/" + name + ".cirruspack")
		if err != nil {
			t.Fatal(err)
		}
		tracks := m.Games[0].Soundtracks[0].Tracks
		if len(tracks) != 2 || (tracks[0].File == tracks[1].File) != (name == "multi-nsf") {
			t.Fatal("unexpected track layout")
		}
	}
}

func TestInvalidPackages(t *testing.T) {
	type mutation struct {
		name, member string
		change       func(*zip.FileHeader, []byte) []byte
	}
	tests := []mutation{
		{"valid-with-descriptors", "", nil},
		{"traversal", "music/study.nsf", func(h *zip.FileHeader, b []byte) []byte { h.Name = "../study.nsf"; return b }},
		{"absolute", "music/study.nsf", func(h *zip.FileHeader, b []byte) []byte { h.Name = "/tmp/study.nsf"; return b }},
		{"symlink", "music/study.nsf", func(h *zip.FileHeader, b []byte) []byte { h.SetMode(os.ModeSymlink | 0777); return b }},
		{"duplicate", "music/study.nsf", func(h *zip.FileHeader, b []byte) []byte { h.Name = "manifest.json"; return b }},
		{"compressed", "music/study.nsf", func(h *zip.FileHeader, b []byte) []byte { h.Method = zip.Deflate; return b }},
		{"checksum", "music/study.nsf", func(_ *zip.FileHeader, b []byte) []byte { b[len(b)-1]++; return b }},
		{"oversize-json", "manifest.json", func(_ *zip.FileHeader, b []byte) []byte { return append(b, make([]byte, 1<<20)...) }},
	}
	replacements := [][3]string{
		{"version", `"schema_version": 1`, `"schema_version": 2`},
		{"unknown-field", `"revision"`, `"revisions"`},
		{"case-alias", `"revision"`, `"Revision"`},
		{"duplicate-key", `"revision": 1`, `"revision": 1, "revision": 2`},
		{"out-of-range", `"index": 2`, `"index": 3`},
		{"dangling-file", `"file": "music/study.nsf"`, `"file": "music/missing.nsf"`},
		{"duplicate-id", `"track-2"`, `"track-1"`},
		{"unknown-rights", `"rights": "CC0-1.0"`, `"rights": null`},
	}
	for _, r := range replacements {
		tests = append(tests, mutation{r[0], "manifest.json", func(_ *zip.FileHeader, b []byte) []byte { return bytes.ReplaceAll(b, []byte(r[1]), []byte(r[2])) }})
	}
	source, err := zip.OpenReader("../../examples/multi-nsf.cirruspack")
	if err != nil {
		t.Fatal(err)
	}
	defer source.Close()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			w := zip.NewWriter(&buf)
			for _, entry := range source.File {
				b, err := fs.ReadFile(source, entry.Name)
				if err != nil {
					t.Fatal(err)
				}
				h := zip.FileHeader{Name: entry.Name}
				if h.Name == tc.member {
					b = tc.change(&h, b)
				}
				dest, err := w.CreateHeader(&h)
				if err != nil {
					t.Fatal(err)
				}
				if _, err = dest.Write(b); err != nil {
					t.Fatal(err)
				}
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			name := filepath.Join(t.TempDir(), "bad.cirruspack")
			if err := os.WriteFile(name, buf.Bytes(), 0600); err != nil {
				t.Fatal(err)
			}
			_, err := Read(name)
			if tc.change == nil {
				if err != nil {
					t.Fatalf("valid data descriptors rejected: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("invalid package accepted")
			}
		})
	}
}

func TestMusicProfiles(t *testing.T) {
	spc := make([]byte, 0x10180)
	copy(spc, "SNES-SPC700 Sound File Data v0.30\x1a\x1a\x1b")
	if n, err := music.TrackCount(".spc", spc); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	if _, err := music.TrackCount(".spc", spc[:40]); err == nil {
		t.Fatal("short SPC accepted")
	}
	for _, name := range []string{"multi-nsf", "single-vgm"} {
		z, err := zip.OpenReader("../../examples/" + name + ".cirruspack")
		if err != nil {
			t.Fatal(err)
		}
		defer z.Close()
		for _, f := range z.File {
			if !strings.HasPrefix(f.Name, "music/") {
				continue
			}
			b, err := fs.ReadFile(z, f.Name)
			if err != nil {
				t.Fatal(err)
			}
			ext := filepath.Ext(f.Name)
			if ext == ".nsf" {
				b[123] = 1
			} else {
				b[64] = 0x51
			}
			if _, err := music.TrackCount(ext, b); err == nil {
				t.Fatal("unsupported chip accepted")
			}
		}
	}
}

func TestInspectionRoundTrip(t *testing.T) {
	m, err := Read("../../examples/multi-nsf.cirruspack")
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decode(data); err != nil {
		t.Fatal(err)
	}
}

func TestLocalHeaderAgreement(t *testing.T) {
	original, err := os.ReadFile("../../examples/multi-nsf.cirruspack")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		offset int
	}{{"flags", 6}, {"method", 8}, {"crc", 14}, {"size", 18}, {"name", 30}} {
		t.Run(tc.name, func(t *testing.T) {
			data := bytes.Clone(original)
			data[tc.offset] ^= 1
			if err := checkDirectory(bytes.NewReader(data), int64(len(data))); err == nil {
				t.Fatal("inconsistent local header accepted")
			}
		})
	}
}

func TestZIP64DirectoryRejected(t *testing.T) {
	if classicExtras([]byte{1, 0, 0, 0}) {
		t.Fatal("ZIP64 extra field accepted")
	}
	// Exercise the standard reader's 16-bit size trigger at the classic boundary.
	data := make([]byte, 65535+22)
	end := data[65535:]
	copy(end, "PK\x05\x06")
	end[8], end[10], end[12], end[13] = 1, 1, 255, 255
	copy(data[65535-20:], "PK\x06\x07")
	err := checkDirectory(bytes.NewReader(data), int64(len(data)))
	if err == nil || !strings.Contains(err.Error(), "ZIP64") {
		t.Fatalf("expected ZIP64 rejection, got %v", err)
	}
}
