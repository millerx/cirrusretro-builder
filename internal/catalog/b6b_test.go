package catalog

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/millerx/cirrusretro-builder/internal/provider"
)

func TestInventoryNESAndSchemaOneMigration(t *testing.T) {
	dir := t.TempDir()
	z, err := zip.OpenReader("../../examples/multi-nsf.cirruspack")
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	base, err := fs.ReadFile(z, "music/study.nsf")
	if err != nil {
		t.Fatal(err)
	}
	copy(base[14:46], "Study")
	write(t, filepath.Join(dir, "base.nsf"), base)
	dbPath := filepath.Join(t.TempDir(), "work.sqlite")
	db, err := Open(dbPath, true)
	if err != nil {
		t.Fatal(err)
	}
	us := cache(t, provider.Release{Key: "study", Title: "Study", Region: "US", Status: "retail", Original: "Study"})
	if err := Sync(db, dir, []string{us}); err != nil {
		t.Fatal(err)
	}
	if err := Label(db, 1, 1, "Retain this title"); err != nil {
		t.Fatal(err)
	}
	// Restore the original historical schema shape before reopening.
	if _, err := db.Exec("ALTER TABLE versions DROP COLUMN inventory_only; PRAGMA user_version=1"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(dbPath, false)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	expansion := bytes.Clone(base)
	expansion[123] = 1 // VRC6
	write(t, filepath.Join(dir, "expansion.nsf"), expansion)

	nsfe := bytes.NewBufferString("NSFE")
	chunk := func(name string, b []byte) {
		nsfe.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(b))))
		nsfe.WriteString(name)
		nsfe.Write(b)
	}
	info := append(bytes.Clone(base[8:14]), 0, 0, 2, 0)
	chunk("INFO", info)
	chunk("DATA", base[128:])
	chunk("auth", []byte("Study\x00"))
	chunk("NEND", nil)
	write(t, filepath.Join(dir, "study.nsfe"), nsfe.Bytes())
	if err := Sync(db, dir, []string{us}); err != nil {
		t.Fatal(err)
	}
	report, err := View(db)
	if err != nil || len(report.Items) != 3 {
		t.Fatal(report, err)
	}
	first := report.Items[0]
	if first.ID != 1 || first.InventoryOnly || first.Labels[1] != "Retain this title" {
		t.Fatalf("historical state changed: %+v", first)
	}
	for _, i := range report.Items[1:] {
		if !i.InventoryOnly || i.Status != "matched" || i.GameID != first.GameID {
			t.Fatalf("unexpected inventory candidate: %+v", i)
		}
	}
	nsfeID := report.Items[2].ID
	if err := Choose(db, nsfeID, first.GameID); err != nil {
		t.Fatal(err)
	}
	if err := Label(db, nsfeID, 2, "The second subsong"); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dir, "study.nsfe"), filepath.Join(dir, "renamed")); err != nil {
		t.Fatal(err)
	}
	if err := Sync(db, dir, []string{us}); err != nil {
		t.Fatal(err)
	}
	report, err = View(db)
	last := report.Items[2]
	if err != nil || last.ID != nsfeID || last.Status != "manual" || last.Labels[2] != "The second subsong" {
		t.Fatalf("NSFe curation did not persist: %+v, %v", last, err)
	}
}

func TestNoIntroVariantsAndIndependentUSClaims(t *testing.T) {
	dir := t.TempDir()
	z, err := zip.OpenReader("../../examples/multi-nsf.cirruspack")
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	source, err := fs.ReadFile(z, "music/study.nsf")
	if err != nil {
		t.Fatal(err)
	}
	clear(source[14:46])
	copy(source[14:46], "Study")
	write(t, filepath.Join(dir, "study.nsf"), source)
	db, err := Open(filepath.Join(t.TempDir(), "evidence.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	us := cache(t, provider.Release{Key: "study", Title: "Study", Region: "US", Status: "retail", Original: "Study"})
	for _, tc := range []struct {
		listings       string
		confirmed      bool
		wantStatus     string
		wantCandidates int
	}{
		{"", false, "needs-review", 0},
		{"", true, "matched", 1},
		{`<game name="Study (World)"/>`, false, "needs-review", 1},
		{`<game name="Study (World)"/>`, true, "matched", 1},
		{`<game name="Study (USA)"/>`, true, "ambiguous", 2},
	} {
		xml := fmt.Sprintf(`<datafile><header><name>Nintendo - Nintendo Entertainment System</name></header>
<game name="Study (USA) (Proto)"/>%s</datafile>`, tc.listings)
		path := filepath.Join(t.TempDir(), "synthetic.dat")
		write(t, path, []byte(xml))
		snapshot, err := provider.Import("no-intro", path, "2026-01-01", "", "")
		if err != nil {
			t.Fatal(err)
		}
		dat, err := provider.Cache(t.TempDir(), snapshot)
		if err != nil {
			t.Fatal(err)
		}
		caches := []string{dat}
		if tc.confirmed {
			caches = append(caches, us)
		}
		if err := Sync(db, dir, caches); err != nil {
			t.Fatal(err)
		}
		report, err := View(db)
		if err != nil {
			t.Fatal(err)
		}
		i := report.Items[0]
		if i.Status != tc.wantStatus || len(i.Candidates) != tc.wantCandidates || len(i.ExcludedVariants) != 1 {
			t.Fatalf("%+v: %+v", tc, i)
		}
	}
}
