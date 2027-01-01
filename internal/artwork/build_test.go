package artwork

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/millerx/cirrusretro-builder/internal/pack"
)

func input(t *testing.T, body string) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "mapping")
	if err := os.WriteFile(f, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestReconcile(t *testing.T) {
	m := pack.Manifest{Console: "nes", Collection: "demo", Games: []pack.Game{
		{ID: "one", Title: "The Study", Soundtracks: []pack.Soundtrack{{Tracks: []pack.Track{{File: "music/test.nsf"}}}}},
		{ID: "two", Title: "Echo"}, {ID: "three", Title: "Echo"}, {ID: "four", Title: "Other"},
	}}
	o := Options{
		Mapping: input(t, pack.StudyBase+"\r\nmusic/test.nsf,a.jpg\n\"Study, The\",a.jpg\nEcho,e.jpg\nmissing,z.jpg\n OTHER ,d.jpg\nAlias,b.png\nOther,\n"),
		Aliases: input(t, "demo,two,Alias\n"),
	}
	var r Report
	if err := reconcile(&m, o, &r); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r.AmbiguousKeys, []string{"Echo"}) || !reflect.DeepEqual(r.Unknown, []string{"missing"}) || r.BlankRows != 1 {
		t.Fatal(r)
	}
	if *m.Games[0].Cover != "a.jpg" || *m.Games[1].Cover != "b.png" || m.Games[2].Cover != nil || *m.Games[3].Cover != "d.jpg" {
		t.Fatal(m.Games)
	}
	o.Mapping = input(t, pack.StudyBase+"\nmusic/test.nsf,a.jpg\n  the    STUDY ,b.jpg\n")
	r = Report{}
	if err := reconcile(&m, o, &r); err != nil || m.BoxArt != nil || !reflect.DeepEqual(r.Ambiguous, []string{"one"}) {
		t.Fatal(r, err)
	}
	o.Overrides = input(t, "demo,one,chosen.jpg\ndemo,two,\n")
	if err := reconcile(&m, o, &Report{}); err != nil || *m.Games[0].Cover != "chosen.jpg" || m.Games[1].Cover != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"demo,absent,x.jpg", "other,one,x.jpg", "demo,one,x.jpg\ndemo,one,y.jpg", "demo,one,../x.jpg"} {
		o.Overrides = input(t, bad)
		if err := reconcile(&m, o, &Report{}); err == nil {
			t.Error(bad)
		}
	}
}

func TestBuild(t *testing.T) {
	const old = "../../examples/nes-v2.cirruspack"
	o := Options{Resources: "../../resources/artwork", Mapping: input(t, pack.NESBase+"\nmusic/study.nsf,study.jpg\n")}
	var first []byte
	for range 2 {
		out := filepath.Join(t.TempDir(), "v3")
		r, err := Build(old, out, o)
		if err != nil || r.Matched != 1 || r.Games != 1 {
			t.Fatal(err, r)
		}
		b, err := os.ReadFile(out)
		if err != nil || first != nil && !bytes.Equal(b, first) {
			t.Fatal("nondeterministic", err)
		}
		first = b
		m, err := pack.Read(out)
		if err != nil || m.BoxArt.Access != "offline-only" || m.Revision != 3 || m.Games[0].ID != "game-study" {
			t.Fatal(err, m)
		}
	}
	for _, bad := range []string{"http://localhost/\n", pack.NESBase + "\nunknown,../img.jpg", pack.NESBase + "\nx,y,z"} {
		o.Mapping = input(t, bad)
		if _, err := Build(old, filepath.Join(t.TempDir(), "bad"), o); err == nil {
			t.Fatal("bad map")
		}
	}
}

func TestTrackOpenBuild(t *testing.T) {
	const old = "../../examples/libretro-v3.cirruspack"
	const row = "music/study.nsf,nes_cirrus_synthetic_study.jpg\n"
	const header = pack.NESBase + "\n"
	out := func() string { return filepath.Join(t.TempDir(), "new") }
	opts := Options{TrackOpen: true, Resources: "../../resources/artwork", Mapping: input(t, header+row)}
	file := out()
	r, err := Build(old, file, opts)
	if err != nil || r.Matched != 1 {
		t.Fatal(err, r)
	}
	m, err := pack.Read(file)
	if err != nil || m.BoxArt.Access != pack.TrackOpen || m.BoxArt.Index != nil || m.Revision != 5 || *m.Games[0].Cover != "nes_cirrus_synthetic_study.jpg" {
		t.Fatal(err, m)
	}
	for _, bad := range []string{"", pack.StudyBase + "\n" + row, pack.LibretroBase("nes") + "\n" + row, header + "music/missing.nsf,\n", header + "A Study,nes_test.jpg\n", header + "music/study.nsf,study.jpg\n", header + "music/study.nsf,nes_wrong.png\n"} {
		o := opts
		if bad == "" {
			o.Mapping = ""
		} else {
			o.Mapping = input(t, bad)
		}
		if _, err = Build(old, out(), o); err == nil {
			t.Fatal("accepted", bad)
		}
	}
	for _, change := range []func(*Options){
		func(o *Options) { o.Aliases = o.Mapping }, func(o *Options) { o.Overrides = o.Mapping }, func(o *Options) { o.LibretroIndex = o.Mapping },
	} {
		o := opts
		change(&o)
		if _, err = Build(old, out(), o); err == nil {
			t.Fatal("accepted incompatible options")
		}
	}
	for _, rows := range []string{"music/study.nsf,\n", row + "music/study.nsf,nes_other.jpg\n"} {
		file := out()
		opts.Mapping = input(t, header+rows)
		r, err := Build(old, file, opts)
		if err != nil || r.Matched != 0 || r.BlankRows+len(r.Ambiguous) != 1 {
			t.Fatal(err, r)
		}
		m, err := pack.Read(file)
		if err != nil || m.BoxArt != nil || m.Games[0].Cover != nil {
			t.Fatal("retained stale reference", err)
		}
	}
}
