package pack

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/millerx/cirrusretro-builder/internal/inventory"
)

func TestV2MigrationAndBindings(t *testing.T) {
	prev := "../../examples/multi-nsf.cirruspack"
	next := "../../examples/nes-v2.cirruspack"
	d, err := Compare(prev, next)
	if err != nil || d.ValidateUpdate() != nil {
		t.Fatal(d, err)
	}
	if _, err = Read("../../examples/invalid-required-v2.cirruspack"); err == nil {
		t.Fatal("accepted required chunk")
	}
	dir, m := unpackFixture(t, "nes-v2")
	m.Revision++
	out := filepath.Join(t.TempDir(), "updated")
	tracks := m.Games[0].Soundtracks[2].Tracks
	tracks[0].Title = "New first title"
	tracks[0], tracks[1] = tracks[1], tracks[0]
	if err = GenerateRevision(*m, dir, out, nil, next); err != nil {
		t.Fatal(err)
	}
	tracks[0].Index, tracks[1].Index = tracks[1].Index, tracks[0].Index
	if err = GenerateRevision(*m, dir, out+"-bad", nil, out); err == nil {
		t.Fatal("accepted native remap or stale revision")
	}
	m.Revision++
	if err = GenerateRevision(*m, dir, out+"-bad", nil, out); err == nil {
		t.Fatal("accepted native remap")
	}
	if _, err = os.Stat(out + "-bad"); !os.IsNotExist(err) {
		t.Fatal("failed update published")
	}
}
func TestV2InvalidMetadata(t *testing.T) {
	zero := int32(0)
	no := false
	changes := map[string]func(*Manifest){
		"native timing collision": func(m *Manifest) { m.Games[0].Soundtracks[2].Tracks[0].DurationMS = &zero },
		"native sfx collision":    func(m *Manifest) { m.Games[0].Soundtracks[2].Tracks[3].SoundEffect = &no },
		"omitted native":          func(m *Manifest) { s := &m.Games[0].Soundtracks[2]; s.Tracks = s.Tracks[:3] },
		"duplicate native":        func(m *Manifest) { m.Games[0].Soundtracks[0].Tracks[1].Index = 1 },
		"console mismatch":        func(m *Manifest) { m.Console = "snes" },
		"v1 field isolation":      func(m *Manifest) { m.SchemaVersion = 1 },
	}
	for name, mutate := range changes {
		t.Run(name, func(t *testing.T) {
			dir, m := unpackFixture(t, "nes-v2")
			mutate(m)
			if err := Generate(*m, dir, filepath.Join(t.TempDir(), "invalid"), nil); err == nil {
				t.Fatal("accepted invalid metadata")
			}
		})
	}
	if _, err := decode([]byte(`{"schema_version":1,"composer":""}`)); err == nil {
		t.Fatal("accepted v2 field in v1")
	}
	data := append([]byte(`{"schema_version":2,"games":[`), bytes.Repeat([]byte("{}, "), v2Payloads)...)
	if _, err := decode(append(data, []byte("{}]}")...)); err == nil {
		t.Fatal("unbounded games")
	}
}
func TestFullSizeV2(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "music"), 0700); err != nil {
		t.Fatal(err)
	}
	m := Manifest{SchemaVersion: 2, Console: "nes", Collection: "synthetic-full", Revision: 1}
	for i := range 716 {
		count := 29
		if i < 70 {
			count++
		} // 716 x 29 + 70 = 20,834.
		b := make([]byte, 20128)
		copy(b, "NESM\x1a\x01")
		b[6] = byte(count)
		b[7] = 1
		for _, offset := range []int{8, 10, 12} {
			binary.LittleEndian.PutUint16(b[offset:], 0x8000)
		}
		b[128] = 0x60
		binary.LittleEndian.PutUint16(b[129:], uint16(i))
		name := fmt.Sprintf("music/study-%d.nsf", i)
		if err := os.WriteFile(filepath.Join(dir, name), b, 0600); err != nil {
			t.Fatal(err)
		}
		m.Files = append(m.Files, File{Path: name, SHA256: fmt.Sprintf("%x", sha256.Sum256(b)), SourceRegion: "unknown", Source: "Synthetic", Rights: "CC0"})
		s := Soundtrack{ID: fmt.Sprintf("soundtrack-%d", i), Title: "Study"}
		for j := 1; j <= count; j++ {
			s.Tracks = append(s.Tracks, Track{ID: fmt.Sprintf("track-%d-%d", i, j), Title: "Native study", File: name, Index: j})
		}
		m.Games = append(m.Games, Game{ID: fmt.Sprintf("game-%d", i), Title: "Game", ReleaseRegion: "unknown", Soundtracks: []Soundtrack{s}})
	}
	if err := Generate(m, dir, filepath.Join(t.TempDir(), "full"), nil); err != nil {
		t.Fatal(err)
	}
}

func TestListeningPositions(t *testing.T) {
	order, err := ListeningOrder("../../examples/nes-v2.cirruspack")
	if err != nil {
		t.Fatal(err)
	}
	for _, stem := range []string{"base", "mmc5", "sunsoft"} {
		if fmt.Sprint(order["disc-"+stem]) != fmt.Sprintf("[%s-2 %s-1 %s-2]", stem, stem, stem) {
			t.Fatal(order)
		}
	}
	if fmt.Sprint(order["disc-legacy"]) != "[legacy-1]" {
		t.Fatal(order)
	}
}

func TestV2ResourceBounds(t *testing.T) {
	// Repeat one authored selection 255 times on each of 258 distinct payloads.
	// The playlist ceiling is independent of the much smaller native track count.
	native := map[string]*inventory.NES{}
	counts := map[string]int{}
	m := Manifest{Console: "nes"}
	s := Soundtrack{ID: "disc"}
	list := make([]int, 255)
	for i := range list {
		list[i] = 1
	}
	for i := range 258 {
		f := fmt.Sprintf("music/test-%d.nsfe", i)
		native[f] = &inventory.NES{NativeCount: 1, Playlist: &list}
		counts[f] = 1
		m.Files = append(m.Files, File{Path: f, SHA256: fmt.Sprintf("%064x", i)})
		s.Tracks = append(s.Tracks, Track{ID: fmt.Sprintf("track-%d", i), File: f, Index: 1})
	}
	m.Games = []Game{{Soundtracks: []Soundtrack{s}}}
	if err := m.validateV2(counts, native); err == nil {
		t.Fatal("accepted too many authored positions")
	}
	for _, schema := range []int{1, 2} {
		max := envelope(schema).manifest
		header := []byte(fmt.Sprintf(`{"schema_version":%d}`, schema))
		if _, err := decode(append(header, bytes.Repeat([]byte{' '}, max+1-len(header))...)); err == nil {
			t.Fatal("accepted oversized JSON", schema)
		}
	}
}

func TestMigrationRequiresConsistentConsole(t *testing.T) {
	next := &Manifest{SchemaVersion: 2, Console: "nes"}
	for _, names := range [][]string{{"music/genesis.vgm"}, {"music/nes.nsf", "music/snes.spc"}} {
		old := &Manifest{SchemaVersion: 1}
		for _, name := range names {
			old.Files = append(old.Files, File{Path: name})
		}
		if err := compareBindings(old, next, entities(old), entities(next)); err == nil {
			t.Fatalf("accepted migration of %v", names)
		}
	}
}
