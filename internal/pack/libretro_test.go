package pack

import (
	"crypto/sha256"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestLibretroURL(t *testing.T) {
	const raw = "Imaginary Game's Study! + Mix (USA, Europe).png"
	const escaped = "Imaginary%20Game%27s%20Study%21%20%2B%20Mix%20%28USA%2C%20Europe%29.png"
	for _, console := range []string{"nes", "snes", "genesis"} {
		base := LibretroBase(console)
		got, err := ResolveCover(console, base, raw)
		if err != nil || got != base+escaped {
			t.Fatal(console, got, err)
		}
		parsed, err := url.Parse(got)
		if err != nil || parsed.Host != "thumbnails.libretro.com" || !strings.HasSuffix(parsed.Path, "/Named_Boxarts/"+raw) || parsed.String() != got {
			t.Fatal(got, err)
		}
		if _, err := ResolveCover(console, base, "First...Last (USA).png"); err != nil {
			t.Error(err)
		}
		if _, err := ResolveCover(console, base, strings.Repeat("a", 251)+".png"); err != nil {
			t.Error(err)
		}
		for _, bad := range []string{"", escaped, ".png", "..png", "../a.png", "/a.png", "x/y.png", "x\\y.png", "x?y.png", "x#y.png", "//other/x.png", "https:bad.png", "a%2Fb.png", "a%252Fb.png", "a\x00.png", "a\n.png", "a.png\n", "a＼b.png", "x.jpg", strings.Repeat("a", 252) + ".png"} {
			if _, err := ResolveCover(console, base, bad); err == nil {
				t.Errorf("accepted %q", bad)
			}
		}
	}
	base := LibretroBase("nes")
	for _, bad := range []string{"", LibretroBase("snes"), LibretroBase("genesis"), base + "../", base + "?", base + "#x", strings.Replace(base, "%20", " ", 1), strings.Replace(base, "https", "http", 1), strings.Replace(base, ".com/", ".com:443/", 1), strings.Replace(base, ".com/", ".com.evil.test/", 1), strings.Replace(base, "//", "//u:p@", 1), strings.Replace(base, "thumbnails.libretro.com", "127.0.0.1", 1)} {
		if _, err := ResolveCover("nes", bad, raw); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	if _, err := ResolveCover("unknown", "", "legit.png"); err == nil {
		t.Fatal("no console")
	}
}

func TestLibretroFixture(t *testing.T) {
	const next = "../../examples/libretro-v3.cirruspack"
	const old = "../../examples/nes-v3.cirruspack"
	d, err := Compare(old, next)
	if err != nil || d.ValidateUpdate() != nil || len(d.Changes) != 2 {
		t.Fatal(err, d)
	}
	if _, err = Read("../../examples/invalid-escape-v3.cirruspack"); err == nil {
		t.Fatal("escaped traversal")
	}
	m, err := Read(next)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("../../examples/synthetic-boxarts.html")
	if err != nil || m.BoxArt.Index.SHA256 != fmt.Sprintf("%x", sha256.Sum256(b)) {
		t.Fatal("wrong index", err)
	}
	for name, mutate := range map[string]func(*BoxArt){
		"missing index":     func(a *BoxArt) { a.Index = nil },
		"wrong index hash":  func(a *BoxArt) { a.Index.SHA256 = "not a digest" },
		"wrong date":        func(a *BoxArt) { a.Index.AsOf = "2026-02-30" },
		"wrong credit":      func(a *BoxArt) { a.Provider = "Other" },
		"wrong mode":        func(a *BoxArt) { a.Access = "test-only" },
		"wrong console":     func(a *BoxArt) { a.BaseURL = LibretroBase("snes") },
		"Zophar":            func(a *BoxArt) { a.BaseURL = NESBase; a.Index = nil },
		"study":             func(a *BoxArt) { a.BaseURL = StudyBase; a.Index = nil },
		"legacy with index": func(a *BoxArt) { a.BaseURL = NESBase; a.Access = "offline-only" },
	} {
		t.Run(name, func(t *testing.T) {
			a := *m.BoxArt
			idx := *a.Index
			a.Index = &idx
			mutate(&a)
			if err := a.validateSource("nes"); err == nil {
				t.Fatal("unsafe source accepted")
			}
		})
	}
}
