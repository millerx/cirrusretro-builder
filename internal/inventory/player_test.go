package inventory

import (
	"bytes"
	"slices"
	"testing"
)

func TestPlayerProfile(t *testing.T) {
	base := syntheticNSF()
	for _, version := range []byte{1, 255} {
		b := bytes.Clone(base)
		b[5] = version
		if _, err := PlayerNES(b); err != nil {
			t.Fatal(err)
		}
	}
	for _, offset := range []int{112, 122, 123, 124, 125} {
		b := bytes.Clone(base)
		b[5] = 255
		b[offset] = 1
		if _, err := PlayerNES(b); err == nil {
			t.Fatalf("accepted legacy header offset %d", offset)
		}
	}
	b := syntheticNSFe(chunk("tlbl", 0xe9, 0), chunk("plst", 1, 0, 1), chunk("psfx", 2), chunk("time", times(0, -1)...))
	f, err := PlayerNES(append(b, chunk("NEND")...))
	if err != nil {
		t.Fatal(err)
	}
	n := f.NES
	if !slices.Equal(*n.Playlist, []int{2, 1, 2}) || !n.Tracks[2].SoundEffect || n.Tracks[0].Title != "é" || *n.Tracks[0].DurationMS != 0 || *n.Tracks[1].DurationMS != -1 || n.Tracks[2].DurationMS != nil {
		t.Fatal(n)
	}
	for _, bad := range [][]byte{chunk("RATE", 1, 2), chunk("regn", 0), chunk("mixe", 0), chunk("BANK", 1), chunk("time", 0), chunk("plst"), chunk("psfx", 3), chunk("tlbl", bytes.Repeat([]byte{'x'}, 256)...), chunk("plst", make([]byte, 256)...), chunk("auth", 0, 0, 0, 0, 'x')} {
		if _, err := PlayerNES(syntheticNSFe(bad)); err == nil {
			t.Fatalf("accepted %q", bad[4:8])
		}
	}
	for _, mask := range []byte{0, 8, 32, 1, 40, 0xff} {
		b := syntheticNSFe()
		b[19] = mask
		_, err := PlayerNES(b)
		if (err == nil) != (mask == 0 || mask == 8 || mask == 32) {
			t.Fatalf("mask %d: %v", mask, err)
		}
	}
	for _, bank := range [][]byte{{}, {0}, {0, 0}, {0, 1}, make([]byte, 9)} {
		b := append([]byte("NSFE"), syntheticInfo()...)
		b = append(b, chunk("BANK", bank...)...)
		b = append(b, chunk("DATA", 0x60)...)
		b = append(b, chunk("NEND")...)
		_, err := PlayerNES(b)
		if (err == nil) != bytes.Equal(bank, []byte{0, 1}) {
			t.Fatalf("bank %v: %v", bank, err)
		}
	}
}
