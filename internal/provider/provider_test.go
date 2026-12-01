package provider

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Original synthetic release names and metadata only.
const dat = `<?xml version="1.0"?><!DOCTYPE datafile SYSTEM "unused.dtd"><datafile><header><name>Nintendo - Nintendo Entertainment System (Headerless)</name></header>
<game id="123" name="Garden (Japan, USA)"><rom sha1="unused"/></game>
<machine name="Airship (USA) (Proto)"/><game name="River (Japan)"/><game name="Space (World)"/></datafile>`

func input(t *testing.T, s string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "input")
	if err := os.WriteFile(p, []byte(s), 0600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestDATCache(t *testing.T) {
	s, err := Import("no-intro", input(t, dat), "2026-01-01", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Releases) != 4 || s.Releases[0] != (Release{"123", "Garden", "US", "candidate", "Garden (Japan, USA)"}) || s.Releases[1].Status != "excluded" || s.SourceSHA != fmt.Sprintf("%x", sha256.Sum256([]byte(dat))) || s.Terms == "" {
		t.Fatal(s)
	}
	dir := t.TempDir()
	p, err := Cache(dir, s)
	if err != nil {
		t.Fatal(err)
	}
	q, err := Cache(dir, s)
	if err != nil || p != q {
		t.Fatal(q, err)
	}
	b, err := os.ReadFile(p)
	if err != nil || !bytes.Contains(b, []byte(s.SourceSHA)) {
		t.Fatal(err)
	}
	if err = os.WriteFile(p, []byte("corrupt"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Cache(dir, s); err == nil {
		t.Fatal("corrupt cached copy accepted")
	}
	for _, v := range []string{strings.Replace(dat, "Nintendo Entertainment System", "Other", 1), dat + "garbage", dat + dat, dat[:100]} {
		if _, err := Import("no-intro", input(t, v), "2026-01-01", "", ""); err == nil {
			t.Fatal("invalid DAT accepted")
		}
	}
}

func TestCSV(t *testing.T) {
	const header = "key,title,region,status\n"
	s, err := Import("curator", input(t, header+"b,Bird,JP,retail\na,Airship,US,retail\n"), "2026-01-01", "A. Curator", "Original research")
	if err != nil || len(s.Releases) != 2 || s.Releases[0].Key != "a" || s.Source != "A. Curator" || s.Terms != "Original research" {
		t.Fatal(s, err)
	}
	for _, row := range []string{"", "a,A,,retail", "a,A,US,commercial", "a,A,US,retail\na,B,JP,retail", "a,A,JP", "a," + strings.Repeat("x", 257) + ",US,candidate"} {
		if _, err := Import("curator", input(t, header+row), "2026-01-01", "Curator", "Private"); err == nil {
			t.Fatal(row)
		}
	}
}

func TestByteOrderMark(t *testing.T) {
	for _, tc := range []struct{ kind, data string }{{"no-intro", dat}, {"curator", "key,title,region,status\na,A,US,retail\n"}} {
		withBOM := "\ufeff" + tc.data
		s, err := Import(tc.kind, input(t, withBOM), "2026-01-01", "Curator", "Private")
		if err != nil {
			t.Fatal(err)
		}
		if s.SourceSHA != fmt.Sprintf("%x", sha256.Sum256([]byte(withBOM))) {
			t.Fatal("digest must retain the BOM")
		}
	}
}

func TestNoIntroReleaseClasses(t *testing.T) {
	for _, tc := range []struct{ name, class, region, status string }{
		{"Study (USA) (En,Fr,Zh-Hant)", "us-listed", "US", "candidate"},
		{"Study (USA, Europe)", "us-listed", "US", "candidate"},
		{"Study (World)", "worldwide", "world", "candidate"},
		{"Study (Japan)", "regional", "JP", "candidate"},
		{"Study (Europe, Asia)", "regional", "unknown", "candidate"},
		{"Study (USA) (Beta 2)", "prerelease", "US", "excluded"},
		{"Study (USA) (Proto)", "prerelease", "US", "excluded"},
		{"Study (USA) (v1.01)", "revision", "US", "excluded"},
		{"Study (USA) (Rev A)", "revision", "US", "excluded"},
		{"Study (USA) (Unl)", "unlicensed", "US", "excluded"},
		{"Study (USA) (Unl) (Proto)", "unlicensed", "US", "excluded"},
		{"Study (USA) (Virtual Console)", "other-variant", "US", "excluded"},
		{"[BIOS] Study (USA)", "other-variant", "US", "excluded"},
		{"Study", "unknown-territory", "unknown", "excluded"},
	} {
		r := datRelease(tc.name, "")
		if class := ClassifyNoIntro(tc.name); class != tc.class || r.Region != tc.region || r.Status != tc.status || r.Original != tc.name {
			t.Errorf("%s: %s, %+v", tc.name, class, r)
		}
	}
}
