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
