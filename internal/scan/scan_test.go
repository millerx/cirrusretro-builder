package scan

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// The ZIP examples are original CC0 fixtures. All other bytes below are synthetic.
func fixture(t *testing.T, pack, member string) []byte {
	t.Helper()
	z, err := zip.OpenReader("../../examples/" + pack + ".cirruspack")
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	b, err := fs.ReadFile(z, member)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestInventory(t *testing.T) {
	root := t.TempDir()
	nsf := fixture(t, "multi-nsf", "music/study.nsf")
	copy(nsf[14:], []byte("Demo\x00raw"))
	copy(nsf[46:], []byte{0xff})
	vgm := fixture(t, "single-vgm", "music/a.vgm")
	spc := make([]byte, 0x10180)
	copy(spc, "SNES-SPC700 Sound File Data v0.30\x1a\x1a\x1a")
	copy(spc[0x2e:], "Study")
	copy(spc[0x9e:], "01/01/2020")
	copy(spc[0xb1:0xd1], "Composer")
	spc[0xd2] = 2 // Emulator identifier, outside the artist field.
	untagged := bytes.Clone(spc)
	untagged[35] = 0x1b
	for name, b := range map[string][]byte{"a.bin": nsf, "b.spc": nsf, "c": vgm, "d": spc, "e": untagged, "f.nsf": {}, "g": nsf[:9], "h": []byte("NSFE"), "i": {0x1f, 0x8b}} {
		if err := os.WriteFile(filepath.Join(root, name), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	get := func() []Record {
		var out []Record
		err := Walk(root, func(r Record) error { out = append(out, r); return nil })
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	got := get()
	if len(got) != 9 || !reflect.DeepEqual(get(), got) {
		t.Fatal("incomplete or unstable inventory")
	}
	a := got[0]
	if a.Path != "a.bin" || a.Status != "supported" || a.Format != "nsf" || a.Tracks != 2 || a.Start != 1 || a.SHA256 != fmt.Sprintf("%x", sha256.Sum256(nsf)) || a.Tags["game"] != "Demo" || a.Tags["artist"] != "�" || !bytes.Equal(a.Raw["game"], nsf[14:46]) || !reflect.DeepEqual(a.Missing, []string{"track"}) {
		t.Fatal(a)
	}
	if got[1].DuplicateOf != a.Path || got[1].SHA256 != a.SHA256 {
		t.Fatal(got[1])
	}
	if got[2].Format != "vgm" || got[2].Tracks != 1 || got[2].PSGClock != 3579545 || got[2].DeclaredSamples == nil || *got[2].DeclaredSamples != 0 {
		t.Fatal(got[2])
	}
	if got[3].Format != "spc" || got[3].Tracks != 1 || got[3].Tags["track"] != "Study" || got[3].Tags["artist"] != "Composer" || len(got[4].Tags) != 0 {
		t.Fatal(got[3:5])
	}
	for i, want := range []string{"skipped", "rejected", "unsupported", "unsupported"} {
		if r := got[i+5]; r.Status != want || r.Tracks != 0 || r.SHA256 != "" || r.Reason == "" {
			t.Fatal(r)
		}
	}
	errOutput := errors.New("output closed")
	if err := Walk(root, func(Record) error { return errOutput }); !errors.Is(err, errOutput) {
		t.Fatal(err)
	}
}

func TestSkipLinksAndOversize(t *testing.T) {
	dir := t.TempDir()
	if err := os.Symlink(t.TempDir(), filepath.Join(dir, "a")); err != nil {
		t.Skip(err)
	}
	name := filepath.Join(dir, "b")
	if err := os.WriteFile(name, []byte("Vgm "), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(name, 8<<20+1); err != nil {
		t.Fatal(err)
	}
	var rows []Record
	if err := Walk(dir, func(r Record) error { rows = append(rows, r); return nil }); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].Status != "skipped" || rows[1].Reason != "payload exceeds 8 MiB" {
		t.Fatal(rows)
	}
}
