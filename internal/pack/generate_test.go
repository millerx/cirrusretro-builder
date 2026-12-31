package pack

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func unpackFixture(t *testing.T, name string) (string, *Manifest) {
	t.Helper()
	src := "../../examples/" + name + ".cirruspack"
	m, err := Read(src)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(src)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	dir := t.TempDir()
	if err = os.Mkdir(filepath.Join(dir, "music"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, f := range z.File {
		b, err := fs.ReadFile(z, f.Name)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.MkdirAll(filepath.Dir(filepath.Join(dir, f.Name)), 0700); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, f.Name), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir, m
}
func TestGenerateAndCompare(t *testing.T) {
	dir, m := unpackFixture(t, "single-vgm")
	output := t.TempDir()
	first := filepath.Join(output, "first")
	second := filepath.Join(output, "second")
	fromJSON, err := ReadManifest(filepath.Join(dir, "manifest.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = Generate(*fromJSON, dir, first, nil); err != nil {
		t.Fatal(err)
	}
	m.Files[0], m.Files[1] = m.Files[1], m.Files[0]
	if err = Generate(*m, dir, second, nil); err != nil {
		t.Fatal(err)
	}
	a, err := os.ReadFile(first)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(second)
	if err != nil || !bytes.Equal(a, b) {
		t.Fatal("non-reproducible output", err)
	}
	same, err := Compare(first, second)
	if err != nil || len(same.Changes) != 0 || same.ValidateUpdate() == nil {
		t.Fatal(same, err)
	}
	m.Revision++
	tracks := m.Games[0].Soundtracks[0].Tracks
	tracks[0].Title = "Correction"
	tracks[1].ID = "new-study"
	m.Files[0].Rights = "Updated usage basis"
	next := filepath.Join(output, "new")
	if err = Generate(*m, dir, next, nil); err != nil {
		t.Fatal(err)
	}
	diff, err := Compare(first, next)
	if err != nil || diff.ValidateUpdate() != nil || len(diff.Changes) != 4 {
		t.Fatal(diff, err)
	}
	want := []string{"changed", "added", "changed", "removed"}
	for i, c := range diff.Changes {
		if c.Action != want[i] {
			t.Fatal(diff.Changes)
		}
	}
	if err = Generate(*m, dir, first, nil); err == nil {
		t.Fatal("overwrote existing archive")
	}
	b, err = os.ReadFile(first)
	if err != nil || !bytes.Equal(a, b) {
		t.Fatal("existing destination changed", err)
	}
	m.Files[0].SHA256 = fmt.Sprintf("%064x", 0)
	bad := filepath.Join(output, "bad")
	if err = Generate(*m, dir, bad, nil); err == nil {
		t.Fatal("checksum mismatch accepted")
	}
	if _, err = os.Stat(bad); !os.IsNotExist(err) {
		t.Fatal("published partial archive", err)
	}
}

func TestGenerateSPCAndRejectEscape(t *testing.T) {
	dir, m := unpackFixture(t, "multi-nsf")
	data := make([]byte, 0x10180)
	copy(data, "SNES-SPC700 Sound File Data v0.30\x1a\x1a\x1b")
	name := "music/study.spc"
	m.Files[0].Path = name
	m.Files[0].SHA256 = fmt.Sprintf("%x", sha256.Sum256(data))
	s := &m.Games[0].Soundtracks[0]
	s.Tracks = s.Tracks[:1]
	s.Tracks[0].File = name
	if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "study")
	if err := Generate(*m, dir, out, nil); err != nil {
		t.Fatal(err)
	}
	out += "2"
	if err := Generate(*m, dir, out, map[string]string{name: "../outside"}); err == nil {
		t.Fatal("escaping input accepted")
	}
	s.Tracks[0].Index = 2
	if err := Generate(*m, dir, out, nil); err == nil {
		t.Fatal("invalid mapping accepted")
	}
}

func TestIncrementalValidationRejectsChangedBytes(t *testing.T) {
	dir, m := unpackFixture(t, "multi-nsf")
	out := filepath.Join(t.TempDir(), "input")
	if err := Generate(*m, dir, out, nil); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	at := bytes.Index(b, []byte("NESM\x1a"))
	if at < 0 {
		t.Fatal("missing fixture")
	}
	b[at+128] ^= 1
	bad := out + "-bad"
	if err = os.WriteFile(bad, b, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Compare(out, bad); err == nil {
		t.Fatal("reused a profile for corrupted input")
	}
}
