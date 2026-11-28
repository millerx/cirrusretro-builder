package catalog

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/millerx/cirrusretro-builder/internal/provider"
)

func cache(t *testing.T, rows ...provider.Release) string {
	t.Helper()
	s := provider.Snapshot{Version: 1, Provider: "curator", Platform: "NES", AsOf: "2026-01-01", Source: "Synthetic curator", Terms: "CC0-1.0", SourceSHA: fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprint(rows)))), Releases: rows}
	path, err := provider.Cache(t.TempDir(), &s)
	if err != nil {
		t.Fatal(err)
	}
	return path
}
func write(t *testing.T, path string, b []byte) {
	t.Helper()
	if err := os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
}
func TestCurationLifecycle(t *testing.T) {
	g := provider.Release{Key: "a", Title: "Study", Region: "US", Status: "retail", Original: "Study"}
	jp := g
	jp.Key = "j"
	jp.Region = "JP"
	a := cache(t, g, jp)
	g2 := g
	g2.Key = "b"
	g2.Status = "candidate"
	b := cache(t, g, jp, g2)
	dir := t.TempDir()
	dbPath := filepath.Join(t.TempDir(), "work.sqlite")
	db, err := Open(dbPath, true)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { db.Close() }()
	sync := func(path string) {
		t.Helper()
		if err := Sync(db, dir, []string{path}); err != nil {
			t.Fatal(err)
		}
	}
	view := func() *Report {
		t.Helper()
		r, err := View(db)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	z, err := zip.OpenReader("../../examples/multi-nsf.cirruspack")
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	data, err := fs.ReadFile(z, "music/study.nsf")
	if err != nil {
		t.Fatal(err)
	}
	copy(data[14:46], " STUDY ")
	old := filepath.Join(dir, "original")
	copyPath := filepath.Join(dir, "duplicate")
	write(t, old, data)
	write(t, copyPath, data)
	sync(a)
	r := view()
	if len(r.Items) != 1 || len(r.Items[0].Paths) != 2 || r.Items[0].Status != "matched" || len(r.Items[0].Candidates) != 1 {
		t.Fatal(r)
	}
	item, game := r.Items[0].ID, r.Items[0].GameID
	sync(b)
	if view().Items[0].Status != "ambiguous" {
		t.Fatal(view())
	}
	if err = Choose(db, item, game); err != nil {
		t.Fatal(err)
	}
	if err = Label(db, item, 2, "Second study"); err != nil {
		t.Fatal(err)
	}
	if err = Label(db, item, 3, "Bad"); err == nil {
		t.Fatal("invalid index accepted")
	}
	if err = Credit(db, item, "JP", "Synthetic rip", "CC0"); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(dbPath, false)
	if err != nil {
		t.Fatal(err)
	}
	g.Title = "Renamed"
	sync(cache(t, g))
	r = view()
	if r.Games[0].ID != game || r.Items[0].Status != "manual" || r.Items[0].Labels[2] != "Second study" {
		t.Fatal(r)
	}
	sync(cache(t, jp))
	if view().Items[0].Status != "stale" {
		t.Fatal(view())
	}
	sync(a)
	if err = Sync(db, dir, []string{a, a}); err == nil || view().Items[0].Status != "manual" {
		t.Fatal("partial sync replaced state")
	}
	if err = os.Remove(old); err != nil {
		t.Fatal(err)
	}
	if err = os.Remove(copyPath); err != nil {
		t.Fatal(err)
	}
	data[46] = 1
	write(t, filepath.Join(dir, "renamed"), data)
	sync(a)
	r = view()
	if len(r.Items) != 2 || r.Items[0].Status != "missing" {
		t.Fatal(r)
	}
	if err = Revise(db, item, r.Items[1].ID); err != nil {
		t.Fatal(err)
	}
	sync(a)
	r = view()
	if len(r.Items) != 1 || r.Items[0].ID != item || r.Items[0].Status != "manual" || r.Items[0].Rights != "CC0" || r.Items[0].Labels[2] != "Second study" {
		t.Fatal(r)
	}
	if err = SetOmitted(db, item, true); err != nil || view().Items[0].Status != "omitted" {
		t.Fatal(err)
	}
	if err = os.Remove(filepath.Join(dir, "renamed")); err != nil {
		t.Fatal(err)
	}
	sync(a)
	if view().Items[0].Status != "omitted" {
		t.Fatal("missing intentionally omitted item lost its omission")
	}
	write(t, filepath.Join(dir, "renamed"), data)
	sync(a)
	if err = SetOmitted(db, item, false); err != nil || view().Items[0].Status != "matched" {
		t.Fatal(err)
	}
	data[46] = 0
	write(t, old, data)
	sync(a)
	if r := view(); len(r.Items) != 1 || len(r.Items[0].Paths) != 1 {
		t.Fatal("superseded music reactivated", r)
	}
}
func TestSnapshotIntegrity(t *testing.T) {
	p := cache(t, provider.Release{Key: "a", Title: "Study", Region: "US", Status: "retail", Original: "Study"})
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	write(t, p, bytes.ReplaceAll(b, []byte("Study"), []byte("Other")))
	if _, err := readSnapshot(p); err == nil {
		t.Fatal("altered snapshot accepted")
	}
}
