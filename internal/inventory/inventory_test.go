package inventory

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Original synthetic silent program. Both entry points return immediately.
func syntheticNSF() []byte {
	b := make([]byte, nsfHeaderBytes+1)
	copy(b, "NESM\x1a\x01\x03\x02")
	copy(b[8:], []byte{0, 0x80, 0, 0x80, 0, 0x80})
	copy(b[14:], "Inventory Study")
	copy(b[46:], "Example Composer")
	copy(b[78:], "CC0")
	le.PutUint16(b[110:], 16639)
	le.PutUint16(b[120:], 19997)
	b[128] = 0x60
	return b
}

func chunk(name string, data ...byte) []byte {
	b := make([]byte, 8, 8+len(data))
	le.PutUint32(b, uint32(len(data)))
	copy(b[4:], name)
	return append(b, data...)
}

func syntheticInfo() []byte {
	return chunk("INFO", 0, 0x80, 0, 0x80, 0, 0x80, 0, 0, 3, 1)
}

func syntheticNSFe(extra ...[]byte) []byte {
	b := append([]byte("NSFE"), syntheticInfo()...)
	b = append(b, chunk("DATA", 0x60)...)
	for _, c := range extra {
		b = append(b, c...)
	}
	return append(b, chunk("NEND")...)
}

func times(values ...int32) []byte {
	var b []byte
	for _, ms := range values {
		b = le.AppendUint32(b, uint32(ms))
	}
	return b
}

func TestWalkSourceInventory(t *testing.T) {
	nsf := syntheticNSF()
	rate := make([]byte, 4)
	copy(rate, nsf[110:112])
	copy(rate[2:], nsf[120:122])
	nsfe := syntheticNSFe(
		chunk("RATE", rate...),
		chunk("auth", []byte("Inventory Study (tagged)\x00Example Composer\x00CC0\x00Example Ripper\x00")...),
		chunk("tlbl", []byte("Opening\x00Blip\x00???\x00")...),
		chunk("taut", []byte("Example Composer\x00\xff\x00")...),
		chunk("time", times(3000, 0, -1)...), chunk("fade", times(120, 0)...),
		chunk("plst", 2, 0, 2), chunk("psfx", 1, 1),
	)
	expansion := bytes.Clone(nsf)
	expansion[123] = 0x45
	badNSF := nsf[:24]
	d := t.TempDir()
	sources := map[string][]byte{
		"a.nsf": nsf, "b-copy": nsf, "c-full.nsf": nsfe, "d-chip": expansion, "e-invalid": badNSF,
		"f-invalid-copy": badNSF, "g-archive": []byte("7z\xbc\xaf\x27\x1c"), "h-note": []byte("note"),
	}
	var size int64
	for name, b := range sources {
		if err := os.WriteFile(filepath.Join(d, name), b, 0600); err != nil {
			t.Fatal(err)
		}
		size += int64(len(b))
	}
	var files []File
	s, err := Walk(d, func(f File) error {
		files = append(files, f)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if s.RegularFiles != 8 || s.SourceBytes != size || s.Formats["nsf"].Files != 5 || s.Formats["nsfe"].Files != 1 ||
		s.Formats["nsf"].UniqueFiles != 2 || s.Formats["nsfe"].UniqueNativeTracks != 3 ||
		s.ExactDuplicates != 2 || s.CrossFormatProgramGroups != 1 || s.NativeSubsongs != 12 ||
		s.Statuses["inspected"] != 4 || s.Statuses["malformed"] != 2 || s.Statuses["unsupported"] != 1 ||
		s.Statuses["skipped"] != 1 || s.Expansions["VRC6"] != 1 || s.FilesWithAmbiguousText != 1 ||
		s.V1.UniquePayloads != 1 || s.V1.PayloadBytes != int64(len(nsf)) || s.V1.NativeSubsongs != 3 ||
		s.V1.EstimatedPacks != 1 || s.V1.MinimumPacks != 1 {
		t.Fatalf("summary = %+v", s)
	}
	if files[0].SHA256 != fmt.Sprintf("%x", sha256.Sum256(nsf)) || !files[0].V1ProfileAccepted ||
		files[1].DuplicateOf != "a.nsf" || files[2].EquivalentProgramTo != "a.nsf" || files[2].V1ProfileAccepted ||
		files[5].DuplicateOf != "e-invalid" {
		t.Fatalf("file identities = %+v", files)
	}
	tagged := files[2]
	n := tagged.NES
	if tagged.Credits["ripper"] != "Example Ripper" || tagged.Credits["artist"] != "Example Composer" ||
		n.NativeCount != 3 || n.Start != 2 || !slices.Equal(*n.Playlist, []int{3, 1, 3}) ||
		!slices.Equal(*n.SoundEffects, []int{2, 2}) || !n.Tracks[1].SoundEffect || n.Tracks[2].SoundEffect ||
		n.Tracks[0].Title != "Opening" || n.Tracks[0].Author != "Example Composer" || n.Tracks[0].Index != 1 ||
		*n.Tracks[1].DurationMS != 0 || *n.Tracks[1].FadeMS != 0 || *n.Tracks[2].DurationMS != -1 || n.Tracks[2].FadeMS != nil ||
		!slices.Contains(tagged.Missing, "track_title") || !bytes.Equal(tagged.AmbiguousText["track.2.author"], []byte{0xff}) {
		t.Fatalf("tagged = %+v, NES = %+v", tagged, n)
	}
	if !slices.Equal(files[3].NES.Chips, []string{"VRC6", "FDS", "VT02+"}) {
		t.Fatalf("expansions = %v", files[3].NES.Chips)
	}
	for name, b := range sources {
		got, err := os.ReadFile(filepath.Join(d, name))
		if err != nil || !bytes.Equal(got, b) {
			t.Fatalf("source %s changed: %v", name, err)
		}
	}
}

func TestMalformedSources(t *testing.T) {
	songRange := syntheticNSF()
	songRange[7] = 4
	length := syntheticNSF()
	length[125] = 2
	address := syntheticNSF()
	address[9] = 0
	truncatedChunk := chunk("auth")
	le.PutUint32(truncatedChunk, ^uint32(0))
	dataFirst := append([]byte("NSFE"), chunk("DATA", 0x60)...)
	dataFirst = append(dataFirst, syntheticInfo()...)
	dataFirst = append(dataFirst, chunk("NEND")...)
	shortInfo := append([]byte("NSFE"), chunk("INFO", 0, 0x80)...)
	shortInfo = append(shortInfo, chunk("DATA", 0x60)...)
	shortInfo = append(shortInfo, chunk("NEND")...)
	for _, tc := range []struct {
		name string
		b    []byte
	}{
		{"short NSF", []byte("NESM\x1a")}, {"out-of-range NSF start", songRange},
		{"truncated NSF program", length}, {"NSF invalid load", address},
		{"short INFO", shortInfo}, {"missing DATA", append(append([]byte("NSFE"), syntheticInfo()...), chunk("NEND")...)},
		{"missing NEND", syntheticNSFe()[:31]}, {"truncated chunk", append([]byte("NSFE"), truncatedChunk...)},
		{"DATA precedes INFO", dataFirst}, {"duplicate INFO", syntheticNSFe(syntheticInfo())},
		{"duplicate DATA", syntheticNSFe(chunk("DATA", 0x60))}, {"bad RATE", syntheticNSFe(chunk("RATE", 1, 0, 1))},
		{"playlist range", syntheticNSFe(chunk("plst", 3))}, {"SFX range", syntheticNSFe(chunk("psfx", 255))},
		{"unterminated title", syntheticNSFe(chunk("tlbl", 't'))}, {"partial timing", syntheticNSFe(chunk("time", 1))},
		{"partial fade", syntheticNSFe(chunk("fade", 1))}, {"empty NSF2 flags", syntheticNSFe(chunk("NSF2"))},
		{"invalid VRC7 length", syntheticNSFe(chunk("VRC7", 0, 0))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := inspectSynthetic(t, tc.b)
			if f.Status != "malformed" || f.Reason == "" || f.NES != nil || f.ProgramProfileSHA256 != "" {
				t.Fatalf("file = %+v", f)
			}
		})
	}
}

func TestVariantsAndOptionalChunks(t *testing.T) {
	old := syntheticNSF()
	old[5] = 9
	nsf2 := syntheticNSF()
	nsf2[5], nsf2[12], nsf2[13], nsf2[124] = 2, 0, 0, 0x40
	extended := append(syntheticNSF(), chunk("NEND")...)
	extended[125] = 1
	for _, tc := range []struct {
		b    []byte
		want string
	}{
		{old, "NSF version 9"},
		{nsf2, "NSF2 or NSF2 extensions"},
		{extended, "NSF2 or NSF2 extensions"},
		{syntheticNSFe(chunk("NEW!", 1)), "unknown required NSFe chunk"},
		{syntheticNSFe(chunk("NSF2", 0x10)), "NSFe NSF2 extensions"},
		{syntheticNSFe(chunk("plst", make([]byte, maxTrackList+1)...)), "oversized NSFe plst"},
		{syntheticNSFe(chunk("auth", append(bytes.Repeat([]byte{'x'}, maxTextField+1), 0)...)), "oversized NSFe auth"},
	} {
		f := inspectSynthetic(t, tc.b)
		if f.Status != "unsupported" || !strings.Contains(strings.Join(f.Variants, " "), tc.want) || f.ProgramProfileSHA256 != "" {
			t.Fatalf("want unsupported %q, file = %+v", tc.want, f)
		}
	}
	data := append(syntheticNSFe(chunk("plst"), chunk("psfx"), chunk("note")), []byte("ignored")...)
	f := inspectSynthetic(t, data)
	if f.Status != "inspected" || f.NES == nil || f.NES.Playlist == nil || len(*f.NES.Playlist) != 0 ||
		f.NES.SoundEffects == nil || len(*f.NES.SoundEffects) != 0 || f.ProgramProfileSHA256 != "" ||
		!slices.Equal(f.NES.UninspectedChunks, []string{"note"}) || len(f.Notes) != 1 {
		t.Fatalf("file = %+v", f)
	}
	info := syntheticInfo()[:17]
	le.PutUint32(info, 9)
	data = append([]byte("NSFE"), info...)
	data = append(data, chunk("DATA")...)
	data = append(data, chunk("NEND")...)
	f = inspectSynthetic(t, data)
	if f.Status != "inspected" || f.NES.Start != 1 || f.NES.NativeCount != 3 || f.ProgramProfileSHA256 != "" {
		t.Fatalf("9-byte INFO / empty DATA: %+v", f)
	}
}

func TestNSFeIgnoresMetadataBeyondNativeTracks(t *testing.T) {
	f := inspectSynthetic(t, syntheticNSFe(
		chunk("auth", []byte("Game\x00Composer\x00Copyright\x00Ripper\x00ignored")...),
		chunk("tlbl", []byte("one\x00two\x00three\x00ignored")...),
		chunk("taut", []byte("A\x00B\x00C\x00ignored")...),
		chunk("time", append(times(100, 200, 300), 0xff)...),
		chunk("fade", append(times(0, 50, 100, 150), 0xff)...),
	))
	if f.Status != "inspected" || f.NES.NativeCount != 3 || f.Credits["ripper"] != "Ripper" {
		t.Fatalf("inventory = %+v", f)
	}
	last := f.NES.Tracks[2]
	if last.Title != "three" || last.Author != "C" || *last.DurationMS != 300 || *last.FadeMS != 100 {
		t.Fatalf("native track = %+v", last)
	}
}

func TestProfileDistinguishesPlaybackSettings(t *testing.T) {
	base := inspectSynthetic(t, syntheticNSFe()).ProgramProfileSHA256
	for _, c := range [][]byte{chunk("BANK"), chunk("BANK", 1), chunk("RATE", 0xff, 0x40), chunk("mixe", 1, 0, 0)} {
		if f := inspectSynthetic(t, syntheticNSFe(c)); f.Status != "inspected" || f.ProgramProfileSHA256 == base {
			t.Fatalf("matched different playback settings, file = %+v", f)
		}
	}
}

func TestWalkLimitsAndOutputErrors(t *testing.T) {
	d := t.TempDir()
	if s, err := Walk(d, func(File) error { t.Fatal("unexpected record"); return nil }); err != nil || s.RegularFiles != 0 || s.V1.EstimatedPacks != 0 {
		t.Fatalf("empty summary = %+v, %v", s, err)
	}
	name := filepath.Join(d, "large")
	if err := os.WriteFile(name, []byte("NSFE"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(name, 8<<20+1); err != nil {
		t.Fatal(err)
	}
	wantErr := fmt.Errorf("output failed")
	if s, err := Walk(d, func(f File) error {
		if f.Status != "unsupported" || f.Bytes != 8<<20+1 || f.Format != "nsfe" || f.SHA256 != "" {
			t.Fatalf("large record = %+v", f)
		}
		return wantErr
	}); err != wantErr || !reflect.DeepEqual(s, Summary{}) {
		t.Fatalf("aborted summary = %+v, %v", s, err)
	}
	if err := os.Symlink(name, filepath.Join(d, "link")); err != nil {
		t.Logf("symlink unavailable: %v", err)
		return
	}
	s, err := Walk(d, func(f File) error {
		if f.Path == "link" && (f.Status != "skipped" || f.Bytes != 0 || f.Format != "") {
			t.Fatalf("followed symlink: %+v", f)
		}
		return nil
	})
	if err != nil || s.RegularFiles != 1 || s.Statuses["skipped"] != 1 {
		t.Fatalf("summary = %+v, %v", s, err)
	}
}

func TestCapacityByEntriesAndBytes(t *testing.T) {
	c := newCapacity()
	for i := 0; i <= c.PayloadsPerPackLimit; i++ {
		c.add(129, 3)
	}
	c.finish()
	if c.MinimumPacks != 2 || c.EstimatedPacks != 2 {
		t.Fatalf("entry capacity = %+v", c)
	}
	c = newCapacity()
	for range 32 {
		c.add(1<<20, 22)
	}
	c.finish()
	if c.MinimumPacks != 1 || c.EstimatedPacks != 2 || c.NativeSubsongs != 32*22 {
		t.Fatalf("byte capacity = %+v", c)
	}
}

func inspectSynthetic(t *testing.T, b []byte) File {
	t.Helper()
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "source"), b, 0600); err != nil {
		t.Fatal(err)
	}
	var f File
	if _, err := Walk(d, func(r File) error { f = r; return nil }); err != nil {
		t.Fatal(err)
	}
	return f
}

func FuzzInspectNES(f *testing.F) {
	f.Add(syntheticNSF())
	f.Add(syntheticNSFe(chunk("auth", 'a', 0), chunk("plst", 0, 2), chunk("time", times(-1, 0, 120)...)))
	f.Add([]byte("NSFE\xff\xff\xff\xffDATA"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 8<<20 {
			return
		}
		var record File
		switch detect(b) {
		case "nsf":
			_ = inspectNSF(&record, b)
		case "nsfe":
			_ = inspectNSFe(&record, b, false)
		}
	})
}
