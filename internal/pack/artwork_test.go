package pack

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestArtworkMigration(t *testing.T) {
	const old = "../../examples/nes-v2.cirruspack"
	const next = "../../examples/nes-v3.cirruspack"
	for _, base := range []string{"nes-v3", "plain-v3"} {
		name := "../../examples/" + base + ".cirruspack"
		d, err := Compare(old, name)
		if err != nil || d.ValidateUpdate() != nil {
			t.Fatal(err, d)
		}
		if base == "nes-v3" && (len(d.Changes) != 2 || d.Changes[0].After.ConsoleImage == nil || d.Changes[1].After.Cover == nil) {
			t.Fatal(d)
		}
		original, err := ListeningOrder(old)
		if err != nil {
			t.Fatal(err)
		}
		got, err := ListeningOrder(name)
		if err != nil || !reflect.DeepEqual(got, original) {
			t.Fatal(err, got)
		}
	}
	for _, name := range []string{"invalid-url-v3", "invalid-dimensions-v3"} {
		if _, err := Read("../../examples/" + name + ".cirruspack"); err == nil {
			t.Fatal(name)
		}
	}
	dir, m := unpackFixture(t, "nes-v3")
	m.Revision++
	out := filepath.Join(t.TempDir(), "next")
	m.ConsoleImage.Credit.Author = "Another credit"
	if err := GenerateRevision(*m, dir, out, nil, next); err != nil {
		t.Fatal(err)
	}
	diff, err := Compare(next, out)
	if err != nil || len(diff.Changes) != 1 || diff.Changes[0].ID != "artwork/" {
		t.Fatal(err, diff)
	}
	m.Games[0].Soundtracks[0].Tracks[0].ID = "wrong"
	if err := GenerateRevision(*m, dir, out+"bad", nil, old); err == nil {
		t.Fatal("changed native identity")
	}
	d, err := Compare(next, old)
	if err != nil || d.ValidateUpdate() == nil {
		t.Fatal("accepted downgrade", err)
	}
}

func TestCoverURL(t *testing.T) {
	if u, err := ResolveCover("nes", NESBase, "Game_2-A.jpg"); err != nil || u != NESBase+"Game_2-A.jpg" {
		t.Fatal(u, err)
	}
	if _, err := ResolveCover("snes", NESBase, "valid.jpg"); err == nil {
		t.Fatal("cross-console origin")
	}
	for _, base := range []string{"http://fi.zophar.net/", "file:///", "https://localhost/", "https://127.0.0.1/", "https://[::1]/", "https://10.0.0.1/", "https://fi.zophar.net.evil.test/", "https://u:p@fi.zophar.net/", "https://fi.zophar.net:443/", NESBase + "../", NESBase + "?", NESBase + "#"} {
		if _, err := ResolveCover("nes", base, "name.png"); err == nil {
			t.Error(base)
		}
	}
	for _, name := range []string{"", "//host/x.jpg", "../a.jpg", "a/b.jpg", "a\\b.jpg", "a.jpg#x", "a.jpg?x", "https:x.jpg", "a%2Fb.jpg", "%252e.jpg", "a..jpg", "file.svg", "a.jpg\n", "\x00a.jpg", "á.jpg", strings.Repeat("x", 121) + ".png"} {
		if _, err := ResolveCover("nes", NESBase, name); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
}

func TestInvalidArtwork(t *testing.T) {
	for name, change := range map[string]func(*Manifest){
		"missing base":     func(m *Manifest) { m.BoxArt = nil },
		"unused base":      func(m *Manifest) { m.Games[0].Cover = nil },
		"policy":           func(m *Manifest) { m.BoxArt.BaseURL = NESBase },
		"permission":       func(m *Manifest) { m.BoxArt.Access = "online" },
		"missing provider": func(m *Manifest) { m.BoxArt.Provider = " " },
		"no author":        func(m *Manifest) { m.ConsoleImage.Credit.Author = "" },
		"no license url":   func(m *Manifest) { m.ConsoleImage.Credit.License = "CC BY-SA 3.0" },
		"digest":           func(m *Manifest) { m.ConsoleImage.SHA256 = strings.Repeat("0", 64) },
		"type":             func(m *Manifest) { m.ConsoleImage.MediaType = "image/jpeg" },
		"path":             func(m *Manifest) { m.ConsoleImage.Path = "artwork/../console.png" },
		"v2 cover":         func(m *Manifest) { m.SchemaVersion = 2; m.ConsoleImage = nil },
		"native timing":    func(m *Manifest) { m.Games[0].Soundtracks[2].Tracks[0].DurationMS = new(int32) },
	} {
		t.Run(name, func(t *testing.T) {
			dir, m := unpackFixture(t, "nes-v3")
			change(m)
			out := filepath.Join(t.TempDir(), "bad")
			if err := Generate(*m, dir, out, nil); err == nil {
				t.Fatal("accepted")
			}
			if _, err := os.Stat(out); !os.IsNotExist(err) {
				t.Fatal("published invalid revision")
			}
		})
	}
	for _, v := range []int{1, 2} {
		for _, key := range []string{"box_art", "console_image", "cover"} {
			if _, err := decode(fmt.Appendf(nil, `{"schema_version":%d,"%s":{}}`, v, key)); err == nil {
				t.Error(v, key)
			}
		}
	}
}

func TestImageProfiles(t *testing.T) {
	dir, _ := unpackFixture(t, "nes-v3")
	b, err := os.ReadFile(filepath.Join(dir, pngPath))
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{b[:len(b)-2], append(bytes.Clone(b), 0), make([]byte, maxImage+1), bytes.Replace(b, []byte("IDAT"), []byte("acTL"), 1)} {
		if checkImage("image/png", bad) == nil {
			t.Fatal("accepted malformed PNG")
		}
	}
	// Interpose a valid ancillary chunk between two IDATs.
	extra := func(kind string, payload []byte) []byte {
		part := binary.BigEndian.AppendUint32(nil, uint32(len(payload)))
		part = append(part, kind...)
		part = append(part, payload...)
		return binary.BigEndian.AppendUint32(part, crc32.ChecksumIEEE(part[4:]))
	}
	split := append(bytes.Clone(b[:len(b)-12]), extra("gAMA", []byte{0, 0, 177, 143})...)
	split = append(split, extra("IDAT", []byte{0})...)
	split = append(split, b[len(b)-12:]...)
	if checkImage("image/png", split) == nil {
		t.Fatal("nonconsecutive data chunks")
	}
	binary.BigEndian.PutUint32(b[16:], 5000)
	binary.BigEndian.PutUint32(b[20:], 5000)
	binary.BigEndian.PutUint32(b[29:], crc32.ChecksumIEEE(b[12:29]))
	if err := checkImage("image/png", b); err == nil || !strings.Contains(err.Error(), "dimensions") {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 4)), nil); err != nil {
		t.Fatal(err)
	}
	if err := checkImage("image/jpeg", buf.Bytes()); err != nil {
		t.Fatal(err)
	}
	badScan := bytes.Clone(buf.Bytes())
	start := bytes.Index(badScan, []byte{0xff, 0xda})
	if start < 0 {
		t.Fatal("no scan")
	}
	copy(badScan[start+11:], []byte{1, 2, 3})
	if checkImage("image/jpeg", badScan) == nil {
		t.Fatal("invalid baseline scan parameters")
	}
	if checkImage("image/jpeg", append(buf.Bytes(), 0)) == nil {
		t.Fatal("appended JPEG")
	}
	if checkImage("image/png", buf.Bytes()) == nil {
		t.Fatal("media mismatch")
	}
}

func TestPermanentConsoleResources(t *testing.T) {
	for _, console := range []string{"nes", "snes", "genesis"} {
		dir := "../../resources/artwork/consoles/" + console
		b, err := os.ReadFile(dir + "/image.json")
		if err != nil {
			t.Fatal(err)
		}
		var a ConsoleImage
		if err = json.Unmarshal(b, &a); err != nil {
			t.Fatal(err)
		}
		m := Manifest{ConsoleImage: &a}
		if err = m.validateArtwork(func(name string) ([]byte, error) { return os.ReadFile(filepath.Join(dir, name)) }); err != nil {
			t.Fatal(console, err)
		}
		if err = m.validateArtwork(func(name string) ([]byte, error) { return []byte{}, nil }); err == nil {
			t.Fatal("bad digest")
		}
		a.SHA256 = fmt.Sprintf("%x", sha256.Sum256(nil))
		if err = m.validateArtwork(func(name string) ([]byte, error) { return []byte{}, nil }); err == nil {
			t.Fatal("empty image")
		}
	}
}

func TestRequireFirstPNGHeader(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewNRGBA64(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	original := buf.Bytes()
	if original[24] != 16 {
		t.Fatal("expected a 16-bit study")
	}
	// A leading ancillary chunk puts plausible 8-bit profile bytes at
	// the offsets where a valid file would have its IHDR values.
	chunk := make([]byte, 28)
	binary.BigEndian.PutUint32(chunk, 16)
	copy(chunk[4:], "iCCP")
	chunk[16], chunk[17] = 8, 6
	binary.BigEndian.PutUint32(chunk[24:], crc32.ChecksumIEEE(chunk[4:24]))
	forged := append(bytes.Clone(original[:8]), chunk...)
	forged = append(forged, original[8:]...)
	if staticPNG(forged) || checkImage("image/png", forged) == nil {
		t.Fatal("accepted misplaced 16-bit header")
	}
}

func TestTrackOpenProfile(t *testing.T) {
	const next = "../../examples/track-open-v3.cirruspack"
	const old = "../../examples/libretro-v3.cirruspack"
	d, err := Compare(old, next)
	if err != nil || d.ValidateUpdate() != nil || len(d.Changes) != 2 {
		t.Fatal(err, d)
	}
	if _, err := Read("../../examples/invalid-access-v3.cirruspack"); err == nil {
		t.Fatal("accepted mixed provider and mode")
	}
	m, err := Read(next)
	if err != nil {
		t.Fatal(err)
	}
	a := *m.BoxArt
	name := *m.Games[0].Cover
	if a.Access != TrackOpen || a.Provider != ZopharProvider || a.BaseURL != NESBase || a.Index != nil || name != "nes_cirrus_synthetic_study.jpg" {
		t.Fatal(a, name)
	}
	for _, valid := range []string{name, "nes_A-1_s.jpg", "nes_" + strings.Repeat("x", 116) + ".jpg"} {
		u, err := ResolveCover("nes", a.BaseURL, valid)
		if err != nil || u != NESBase+valid || a.CheckCover("nes", valid) != nil {
			t.Fatal(valid, err)
		}
	}
	for _, bad := range []string{"nes_.jpg", "nes_-.jpg", "nes_a.JPG", "nes_a.png", "study.jpg", "nes_%2F.jpg", "nes_a/../x.jpg", "nes_a\\x.jpg", "nes_a#x.jpg", "nes_a?x.jpg", "nes_a.jpg\n", "nes_é.jpg", "nes_" + strings.Repeat("x", 117) + ".jpg"} {
		if a.CheckCover("nes", bad) == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	if a.CheckCover("snes", name) == nil {
		t.Fatal("cross-console")
	}
	for _, change := range []func(*BoxArt){
		func(b *BoxArt) { b.BaseURL = StudyBase }, func(b *BoxArt) { b.BaseURL = LibretroBase("nes") },
		func(b *BoxArt) { b.BaseURL = NESBase + "../" }, func(b *BoxArt) { b.Provider = LibretroProvider },
		func(b *BoxArt) { b.Access = "on-demand" }, func(b *BoxArt) { b.Access = "test-only" },
		func(b *BoxArt) { b.Index = &ArtworkIndex{AsOf: "2026-12-31", SHA256: strings.Repeat("a", 64)} },
	} {
		b := a
		change(&b)
		if b.CheckCover("nes", name) == nil {
			t.Errorf("accepted %+v", b)
		}
	}
}

// This CC0 mock response is shared with Player 0.5.11's checkCommentStudy.
// Player exercises the remote decoder. Builder only validates console members.
func TestConsoleRejectsRemoteJPEGComment(t *testing.T) {
	study, err := os.ReadFile("../../examples/comment-study.jpg")
	if err != nil {
		t.Fatal(err)
	}
	const digest = "660cba62dcaede5225cb1719af5e955a6a98dc36e1b04c8d68fd3e9e6c345bbd"
	if fmt.Sprintf("%x", sha256.Sum256(study)) != digest {
		t.Fatal("unexpected Player comment study")
	}
	// SOI + APP0, then a COM with 57 payload bytes including a false EOI.
	const start = 20
	if !bytes.Equal(study[start:start+4], []byte{0xff, 0xfe, 0, 59}) {
		t.Fatal("expected COM after APP0")
	}
	end := start + 2 + int(binary.BigEndian.Uint16(study[start+2:]))
	if !bytes.Contains(study[start+4:end], []byte{0xff, 0xd9, 0, 0x80}) {
		t.Fatal("missing opaque test bytes")
	}
	// Isolate the marker rule with otherwise identical, correctly hashed bytes.
	_, m := unpackFixture(t, "track-open-v3")
	m.ConsoleImage.Path, m.ConsoleImage.MediaType = jpegPath, "image/jpeg"
	validate := func(b []byte) error {
		m.ConsoleImage.SHA256 = fmt.Sprintf("%x", sha256.Sum256(b))
		return m.validateArtwork(func(path string) ([]byte, error) {
			if path != jpegPath {
				t.Fatal(path)
			}
			return b, nil
		})
	}
	plain := slices.Concat(study[:start], study[end:])
	if err := validate(plain); err != nil {
		t.Fatal("uncommented control", err)
	}
	for name, b := range map[string][]byte{
		"valid remote COM": study,
		"empty":            slices.Concat(study[:start], []byte{255, 254, 0, 2}, study[end:]),
		"underlength":      slices.Concat(study[:start], []byte{255, 254, 0, 1}, study[end:]),
		"truncated":        study[:end-1],
	} {
		if err := validate(b); err == nil {
			t.Errorf("accepted %s in console JPEG", name)
		}
	}
}
