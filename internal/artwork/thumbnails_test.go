package artwork

import (
	"fmt"
	"net/url"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/millerx/cirrusretro-builder/internal/pack"
	"github.com/millerx/cirrusretro-builder/internal/provider"
)

// Original synthetic labels. No provider files or cover images.
func page(system string, links ...string) string {
	heading := "Index of /" + systems[system] + "/Named_Boxarts/"
	s := "<html>\r\n<head><title>" + heading + "</title></head>\r\n<body>\r\n<h1>" + heading + "</h1><hr><pre><a href=\"../\">../</a>\r\n"
	for _, link := range links {
		s += "<a href=\"" + link + "\">truncated...</a> 1\r\n"
	}
	return s + "</pre><hr></body>\r\n</html>\r\n"
}

func TestBoxIndex(t *testing.T) {
	for _, c := range []string{"nes", "snes", "genesis"} {
		b := []byte(page(c, "Blue%20%2B%20Gold%20%28USA%29.png"))
		names, err := boxNames(b, systems[c])
		if err != nil || !names["Blue + Gold (USA).png"] {
			t.Fatal(err, names)
		}
		if _, err := boxNames(b[:len(b)-10], systems[c]); err == nil {
			t.Fatal("truncated index")
		}
	}
	if _, err := boxNames([]byte(page("nes", "a.png")), systems["snes"]); err == nil {
		t.Fatal("wrong console")
	}
	for _, link := range []string{"", "a.png", "%61.png", "%2Fetc.png", "%252Fetc.png", "%2e%2e%5cx.png", "https://host/x.png", "x.png?x.png", "bad%00.png", "%zz.png", "%ff.png", "bad.jpeg", "a.png\"><a href=\"b.png", strings.Repeat("x", 252) + ".png"} {
		if _, err := boxNames([]byte(page("nes", "a.png", link)), systems["nes"]); err == nil {
			t.Errorf("accepted %q", link)
		}
	}
}

func testDAT(originals ...string) *provider.Snapshot {
	dat := &provider.Snapshot{Provider: "no-intro", Platform: "NES", Version: 1, Source: "Original fixture", Terms: "CC0", SourceSHA: strings.Repeat("a", 64), AsOf: "2026-01-01"}
	for i, original := range originals {
		title, region, _ := provider.NoIntroName(original)
		dat.Releases = append(dat.Releases, provider.Release{Key: fmt.Sprint(i), Original: original, Title: title, Region: region, Status: "candidate"})
	}
	return dat
}

func TestMatchBoxart(t *testing.T) {
	const study = "../../examples/nes-v3.cirruspack"
	const day = "2026-12-31"
	dat := testDAT("Imaginary Game (World)", "Imaginary Game (USA, Europe)", "Imaginary Game (Japan)")
	file := input(t, page("nes", url.PathEscape("Imaginary Game (World).png"), url.PathEscape("Imaginary Game (USA, Europe).png")))
	first, err := MatchBoxart(study, file, day, "", dat)
	if err != nil || first.Matched != 1 || first.Games[0].GameID != "game-study" || first.Games[0].Release != "1" || first.Games[0].Region != "US" || first.Access != "offline-only" || first.Entries != 2 {
		t.Fatal(err, first)
	}
	second, err := MatchBoxart(study, file, day, "", dat)
	if err != nil || !reflect.DeepEqual(first, second) {
		t.Fatal("nondeterministic result", err)
	}
	if _, err = MatchBoxart(study, file, day, "", nil); err == nil {
		t.Fatal("missing NES snapshot")
	}
	if _, err = MatchBoxart(study, file, day, input(t, "other,game-study,Sample"), dat); err == nil {
		t.Fatal("stale alias")
	}
	if _, err = MatchBoxart("../../examples/multi-nsf.cirruspack", file, day, "", dat); err == nil {
		t.Fatal("v1 input")
	}
	dat = testDAT("Sky & Sea (USA)")
	file = input(t, page("nes", url.PathEscape("Sky _ Sea (USA).png")))
	alias := input(t, "multi-nsf,game-study,Sky and Sea\n")
	res, err := MatchBoxart(study, file, day, alias, dat)
	if err != nil || res.Matched != 1 || res.Games[0].Release != "0" || res.AliasesDigest == "" {
		t.Fatal(err, res)
	}
	dat = testDAT("Sky _ Sea (USA)", "Sky & Sea (USA)")
	res, err = MatchBoxart(study, file, day, alias, dat)
	if err != nil || res.Ambiguous != 1 || res.Games[0].Filename != "" {
		t.Fatal("substitution collision", err, res)
	}
}

func TestMatchPolicy(t *testing.T) {
	game := pack.Game{ID: "g", Title: "The Sketch: Dawn", ReleaseRegion: "unknown"}
	title := "Sketch, The - Dawn"
	k := titleKey(game.Title)
	if k != titleKey(title) {
		t.Fatal(k)
	}
	for _, tc := range []struct {
		tags           []string
		status, region string
	}{
		{[]string{"(USA)", "(World)"}, "matched", "US"},
		{[]string{"(World) (Rev 1)"}, "matched", "world"},
		{[]string{"(USA) (Unl)"}, "matched", "US"},
		{[]string{"(USA) (Proto) (Unl)"}, "review", ""},
		{[]string{"(USA) (Rev 1) (Virtual Console)"}, "review", ""},
		{[]string{"(USA) (Beta)"}, "review", ""},
		{[]string{"(USA)", "(USA) (Unl)"}, "ambiguous", ""},
		{[]string{"(USA)", "(USA) (Studio) (Unl)"}, "ambiguous", ""},
		{[]string{"(USA)", "(USA, Europe)"}, "ambiguous", ""},
		{[]string{"(Japan)"}, "unmatched", ""},
	} {
		names := map[string]bool{}
		for _, tag := range tc.tags {
			names[title+" "+tag+".png"] = true
		}
		got := matchGame(game, []string{k}, index{k: "g"}, evidence(nil, names), names)
		if got.Status != tc.status || got.Region != tc.region || (got.Filename != "") != (tc.status == "matched") {
			t.Error(tc, got)
		}
	}
	names := map[string]bool{title + " (USA).png": true}
	ev := evidence(testDAT(title+" (USA)", title+" (USA, Europe)"), names)
	if row := matchGame(game, []string{k}, index{k: "g"}, ev, names); row.Status != "ambiguous" {
		t.Fatal("missing image resolved conflicting release", row)
	}
	if row := matchGame(game, []string{k}, index{k: ""}, evidence(nil, names), names); row.Status != "ambiguous" {
		t.Fatal("duplicate title", row)
	}
	game.ReleaseRegion = "JP"
	if row := matchGame(game, []string{k}, index{k: "g"}, evidence(nil, names), names); row.Status != "unmatched" {
		t.Fatal("wrong release territory", row)
	}
	if _, err := pack.ResolveCover("nes", "https://thumbnails.libretro.com/", "sample.png"); err == nil {
		t.Fatal("index enabled v3 network origin")
	}
}

func TestIndexOnlySubstitutionOwnership(t *testing.T) {
	for _, console := range []string{"snes", "genesis"} {
		names, err := boxNames([]byte(page(console, "Sky%20_%20Sea%20%28USA%29.png")), systems[console])
		if err != nil {
			t.Fatal(err)
		}
		ev := evidence(nil, names)
		keys, owners := map[string][]string{}, index{}
		first := pack.Game{ID: "a", Title: "Sky & Sea", ReleaseRegion: "US"}
		second := pack.Game{ID: "b", Title: "Sky Sea", ReleaseRegion: "US"}
		registerTitle(keys, owners, first.ID, first.Title, true)
		if row := matchGame(first, keys[first.ID], owners, ev, names); row.Filename != "Sky _ Sea (USA).png" {
			t.Fatal(console, row)
		}
		literal := map[string]bool{"Sky Sea (USA).png": true}
		if row := matchGame(first, keys[first.ID], owners, evidence(nil, literal), literal); row.Status != "unmatched" {
			t.Fatal("literal name misassigned", console, row)
		}
		registerTitle(keys, owners, second.ID, second.Title, true)
		for _, g := range []pack.Game{first, second} {
			if row := matchGame(g, keys[g.ID], owners, ev, names); row.Status != "ambiguous" || row.Filename != "" {
				t.Fatal(console, row)
			}
		}
	}
}

func TestBuildLibretroRevision(t *testing.T) {
	const old = "../../examples/nes-v3.cirruspack"
	const name = "Imaginary Game's Study! + Mix (USA, Europe)"
	o := Options{Resources: "../../resources/artwork", LibretroIndex: "../../examples/synthetic-boxarts.html", AsOf: "2026-12-31", NoIntro: testDAT(name)}
	o.Aliases = input(t, "multi-nsf,game-study,Imaginary Game's Study! + Mix\n")
	out := filepath.Join(t.TempDir(), "libretro")
	r, err := Build(old, out, o)
	if err != nil || r.Matched != 1 {
		t.Fatal(err, r)
	}
	m, err := pack.Read(out)
	if err != nil || m.Revision != 4 || m.BoxArt.Access != "on-demand" || *m.Games[0].Cover != name+".png" {
		t.Fatal(err, m)
	}
	if _, err = Build(old, out, o); err == nil {
		t.Fatal("overwrote existing output")
	}
	o.Overrides = input(t, "multi-nsf,game-study,\n")
	if _, err = Build(out, out+"-omitted", o); err != nil {
		t.Fatal(err)
	}
	m, err = pack.Read(out + "-omitted")
	if err != nil || m.BoxArt != nil || m.Games[0].Cover != nil {
		t.Fatal("stale provider", err)
	}
	o.Overrides = input(t, "multi-nsf,game-study,missing.png")
	if _, err = Build(old, out+"-bad", o); err == nil {
		t.Fatal("non-indexed override")
	}
	o.Overrides = input(t, "multi-nsf,game-study,\""+name+".png\"")
	o.Aliases = ""
	if r, err = Build(old, out+"-manual", o); err != nil || r.Matched != 1 || len(r.Overridden) != 1 {
		t.Fatal(err, r)
	}
	o.Mapping = input(t, pack.StudyBase+"\n")
	if _, err = Build(old, out+"-both", o); err == nil {
		t.Fatal("accepted mixed providers")
	}
	o = Options{Resources: o.Resources, Mapping: input(t, pack.LibretroBase("nes")+"\nImaginary game,unsafe.png\n")}
	if _, err = Build(old, out+"-csv", o); err == nil {
		t.Fatal("accepted unindexed CSV")
	}
}
