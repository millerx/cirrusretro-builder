package collection

import (
	"archive/zip"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/millerx/cirrusretro-builder/internal/catalog"
	"github.com/millerx/cirrusretro-builder/internal/pack"
)

func TestCatalogExport(t *testing.T) {
	src := "../../examples/multi-nsf.cirruspack"
	fixture, err := pack.Read(src)
	if err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(src)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	b, err := fs.ReadFile(z, fixture.Files[0].Path)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err = os.WriteFile(filepath.Join(dir, "private-source"), b, 0600); err != nil {
		t.Fatal(err)
	}
	r := &catalog.Report{Games: []catalog.Game{{ID: 4, Title: "Study", Region: "US"}, {ID: 5, Title: "Study", Region: "JP"}}, Items: []catalog.Item{
		{ID: 9, SHA: fixture.Files[0].SHA256, Format: "nsf", Tracks: 2, Paths: []string{"private-source"}, Labels: map[int]string{2: "Finale"}, Status: "manual", GameID: 4, Region: "JP", Credit: "Original synth", Rights: "CC0-1.0"},
		{ID: 10, Status: "ambiguous"}, {ID: 11, Status: "manual", GameID: 5},
	}}
	out := filepath.Join(t.TempDir(), "out.cirruspack")
	s, err := Build(r, dir, "personal", 1, out)
	if err != nil {
		t.Fatal(err)
	}
	if s.Games != 1 || s.Tracks != 2 || s.Skipped["ambiguous"] != 1 || s.Skipped["outside-nes-us"] != 1 {
		t.Fatal(s)
	}
	m, err := pack.Read(out)
	if err != nil {
		t.Fatal(err)
	}
	tracks := m.Games[0].Soundtracks[0].Tracks
	if tracks[1].ID != "track-9-2" || tracks[1].Title != "Finale" || tracks[0].Index != 1 || m.Files[0].SourceRegion != "JP" || m.Files[0].Path != "music/item-9.nsf" {
		t.Fatal(m)
	}
	r.Items[0].Credit = ""
	if _, err = Build(r, dir, "personal", 2, out+"2"); err == nil {
		t.Fatal("missing attribution accepted")
	}
	r.Items[0].Status = "missing"
	if _, err = Build(r, dir, "personal", 2, out+"2"); err == nil {
		t.Fatal("silently dropped missing selected input")
	}
}

func TestPersonalCatalogWithNoProviderAndLaterEnrichment(t *testing.T) {
	dir := t.TempDir()
	z, err := zip.OpenReader("../../examples/nes-v2.cirruspack")
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	b, err := fs.ReadFile(z, "music/mmc5.nsfe")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"alternate", "copy"} {
		if err = os.WriteFile(filepath.Join(dir, name), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err = os.WriteFile(filepath.Join(dir, "notes"), []byte("sidecar"), 0600); err != nil {
		t.Fatal(err)
	}
	db, err := catalog.Open(filepath.Join(t.TempDir(), "work.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = catalog.Sync(db, dir, nil); err != nil {
		t.Fatal(err)
	}
	r, err := catalog.View(db)
	if err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "one")
	report, err := PersonalNES(r, dir, "test", 1, dest, "Synthetic study", "CC0", "")
	if err != nil || len(report.Omitted) != 2 || len(report.Unresolved) != 1 || report.Files != 1 || report.Tracks != 4 {
		t.Fatal(report, err)
	}
	m, err := pack.Read(dest)
	if err != nil {
		t.Fatal(err)
	}
	id := m.Games[0].ID
	r.Items[0].GameID = 7
	r.Items[0].Status = "manual"
	r.Games = []catalog.Game{{ID: 7, Title: "Updated", Region: "JP"}}
	_, err = PersonalNES(r, dir, "test", 2, dest+"2", "Synthetic study", "CC0", dest)
	if err != nil {
		t.Fatal(err)
	}
	m, err = pack.Read(dest + "2")
	if err != nil || m.Games[0].ID != id || m.Games[0].ReleaseRegion != "JP" {
		t.Fatal(m, err)
	}
}

func TestUnresolvedGameCannotAbsorbCuratedAlternate(t *testing.T) {
	dir := t.TempDir()
	z, err := zip.OpenReader("../../examples/nes-v2.cirruspack")
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	db, err := catalog.Open(filepath.Join(t.TempDir(), "state.sqlite"), true)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	install := func(name, member string) {
		t.Helper()
		b, err := fs.ReadFile(z, member)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(dir, name), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	sync := func() *catalog.Report {
		t.Helper()
		if err := catalog.Sync(db, dir, nil); err != nil {
			t.Fatal(err)
		}
		r, err := catalog.View(db)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	install("first", "music/base.nsfe")
	dest := filepath.Join(t.TempDir(), "r1")
	if _, err := PersonalNES(sync(), dir, "personal", 1, dest, "Origin", "CC0", ""); err != nil {
		t.Fatal(err)
	}
	install("second", "music/mmc5.nsfe")
	r := sync()
	r.Games = []catalog.Game{{ID: 7, Title: "Confirmed", Region: "JP"}}
	for i := range r.Items {
		r.Items[i].GameID = 7
		r.Items[i].Status = "manual"
	}
	if _, err = PersonalNES(r, dir, "personal", 2, dest+"2", "Origin", "CC0", dest); err != nil {
		t.Fatal(err)
	}
	r.Items[0].GameID = 0
	r.Items[0].Status = "unmatched"
	if _, err = PersonalNES(r, dir, "personal", 3, dest+"3", "Origin", "CC0", dest+"2"); err == nil {
		t.Fatal("quietly grouped unresolved game with prior release")
	}
}
