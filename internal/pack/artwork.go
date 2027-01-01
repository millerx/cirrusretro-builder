package pack

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"regexp"
	"strings"
	"time"
)

const (
	maxImage = 12 << 20
	pngPath  = "artwork/console.png"
	jpegPath = "artwork/console.jpg"
	// The contract recognizes these literal prefixes. Recognition never grants
	// permission to fetch. The Builder performs no network or DNS operations.
	NESBase   = "https://fi.zophar.net/soundcovers/nintendo-nes-nsf/"
	StudyBase = "https://art.example.invalid/covers/"
)

type ConsoleImage struct {
	Path      string `json:"path"`
	MediaType string `json:"media_type"`
	SHA256    string `json:"sha256"`
	Credit    Credit `json:"credit"`
}
type Credit struct {
	Title      string  `json:"title"`
	Author     string  `json:"author"`
	Source     string  `json:"source"`
	License    string  `json:"license"`
	LicenseURL *string `json:"license_url,omitempty"`
	Changes    string  `json:"changes"`
}
type ArtworkIndex struct {
	AsOf   string `json:"as_of"`
	SHA256 string `json:"sha256"`
}
type BoxArt struct {
	Index    *ArtworkIndex `json:"index,omitempty"`
	Access   string        `json:"access"`
	BaseURL  string        `json:"base_url"`
	Provider string        `json:"provider"`
	Rights   string        `json:"rights"`
}

var coverName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,119}\.(jpg|png)$`)

const (
	LibretroProvider = "Libretro Thumbnails"
	ZopharProvider   = "Zophar's Domain"
	TrackOpen        = "track-open"
)

var trackName = regexp.MustCompile(`^nes_[A-Za-z0-9][A-Za-z0-9_-]{0,115}\.jpg$`)

// LibretroBase is a closed per-console allowlist. The host and directory
// are never inferred from an archive, an index entry or a URL parser.
func LibretroBase(console string) string {
	const prefix = "https://thumbnails.libretro.com/"
	const suffix = "/Named_Boxarts/"
	switch console {
	case "nes":
		return prefix + "Nintendo%20-%20Nintendo%20Entertainment%20System" + suffix
	case "snes":
		return prefix + "Nintendo%20-%20Super%20Nintendo%20Entertainment%20System" + suffix
	case "genesis":
		return prefix + "Sega%20-%20Mega%20Drive%20-%20Genesis" + suffix
	}
	return ""
}

var libretroName = regexp.MustCompile(`^[A-Za-z0-9'!(][A-Za-z0-9 _.,!'+()$~-]{0,250}\.png$`)
var artworkDigest = regexp.MustCompile(`^[a-f0-9]{64}$`)

// ResolveCover returns a canonical URL string, never permission to fetch.
// Legacy references retain their grammar. Libretro uses a raw filename,
// encoded exactly once as an RFC 3986 segment (never as a form field).
func ResolveCover(console, base, name string) (string, error) {
	if (base == StudyBase || console == "nes" && base == NESBase) && coverName.MatchString(name) {
		return base + name, nil
	}
	if base == "" || base != LibretroBase(console) || !libretroName.MatchString(name) {
		return "", fmt.Errorf("invalid artwork origin or relative filename")
	}
	const hex = "0123456789ABCDEF"
	var u strings.Builder
	u.WriteString(base)
	for i := 0; i < len(name); i++ {
		c := name[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("-._~", c) >= 0 {
			u.WriteByte(c)
		} else {
			u.WriteByte('%')
			u.WriteByte(hex[c>>4])
			u.WriteByte(hex[c&15])
		}
	}
	return u.String(), nil
}

// Each access mode selects one closed profile. The prefix alone never
// upgrades a legacy mapping or selects a network-capable profile.
func (a *BoxArt) profile(console string) (*regexp.Regexp, error) {
	switch a.Access {
	case TrackOpen:
		if console == "nes" && a.BaseURL == NESBase && a.Provider == ZopharProvider && a.Index == nil {
			return trackName, nil
		}
	case "offline-only":
		if console == "nes" && a.BaseURL == NESBase && a.Index == nil {
			return coverName, nil
		}
	case "test-only":
		if a.BaseURL == StudyBase && a.Index == nil {
			return coverName, nil
		}
	case "on-demand":
		if a.BaseURL != "" && a.BaseURL == LibretroBase(console) && a.Provider == LibretroProvider && a.Index != nil && artworkDigest.MatchString(a.Index.SHA256) {
			if _, err := time.Parse(time.DateOnly, a.Index.AsOf); err == nil {
				return libretroName, nil
			}
		}
	}
	return nil, fmt.Errorf("invalid artwork provider, access policy or index provenance")
}

// CheckCover applies the complete manifest profile even to input rows that
// would later be dropped by reconciliation.
func (a *BoxArt) CheckCover(console, name string) error {
	grammar, err := a.profile(console)
	if err != nil {
		return err
	}
	if !grammar.MatchString(name) {
		return fmt.Errorf("invalid artwork filename for %s", a.Access)
	}
	return nil
}

func (m *Manifest) validateArtwork(read func(string) ([]byte, error)) error {
	used := false
	for _, g := range m.Games {
		if g.Cover == nil {
			continue
		}
		used = true
		if m.BoxArt == nil {
			return fmt.Errorf("missing box art source")
		}
		if err := m.BoxArt.CheckCover(m.Console, *g.Cover); err != nil {
			return fmt.Errorf("%s: %w", g.ID, err)
		}
	}
	if a := m.BoxArt; a != nil && (!used || !label(a.Provider) || !label(a.Rights)) {
		return fmt.Errorf("unused or incomplete box art source")
	}
	a := m.ConsoleImage
	if a == nil {
		return nil
	}
	c := a.Credit
	if !label(c.Title) || !label(c.Author) || !label(c.Source) || !label(c.License) || !label(c.Changes) {
		return fmt.Errorf("missing console credit")
	}
	if c.LicenseURL != nil && *c.LicenseURL != "https://creativecommons.org/licenses/by-sa/3.0/" && *c.LicenseURL != "https://creativecommons.org/publicdomain/zero/1.0/" {
		return fmt.Errorf("unsupported license URL")
	}
	if c.License == "CC BY-SA 3.0" && (c.LicenseURL == nil || *c.LicenseURL != "https://creativecommons.org/licenses/by-sa/3.0/") {
		return fmt.Errorf("missing share-alike notice")
	}
	if !(a.Path == pngPath && a.MediaType == "image/png" || a.Path == jpegPath && a.MediaType == "image/jpeg") {
		return fmt.Errorf("invalid console image path or media type")
	}
	b, err := read(a.Path)
	if err != nil {
		return err
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != a.SHA256 {
		return fmt.Errorf("console image checksum mismatch")
	}
	return checkImage(a.MediaType, b)
}

func checkImage(media string, b []byte) error {
	if len(b) > maxImage {
		return fmt.Errorf("oversized console image")
	}
	var cfg image.Config
	var err error
	switch media {
	case "image/png":
		if !staticPNG(b) {
			return fmt.Errorf("unsupported PNG profile")
		}
		cfg, err = png.DecodeConfig(bytes.NewReader(b))
	case "image/jpeg":
		if !baselineJPEG(b) {
			return fmt.Errorf("unsupported JPEG profile")
		}
		cfg, err = jpeg.DecodeConfig(bytes.NewReader(b))
	default:
		return fmt.Errorf("unsupported console image type")
	}
	if err != nil {
		return fmt.Errorf("image header: %w", err)
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 6000 || cfg.Height > 6000 || cfg.Width*cfg.Height > 17000000 {
		return fmt.Errorf("invalid console image dimensions")
	}
	r := bytes.NewReader(b)
	if media == "image/png" {
		_, err = png.Decode(r)
	} else {
		_, err = jpeg.Decode(r)
	}
	if err != nil {
		return fmt.Errorf("console image: %w", err)
	}
	if r.Len() != 0 {
		return fmt.Errorf("trailing image data")
	}
	return nil
}

// Only non-interlaced 8-bit RGB/RGBA with bounded, known chunk types.
// Auxiliary color metadata is opaque. Never inflate embedded profiles.
func staticPNG(b []byte) bool {
	// Verify the first chunk before interpreting offsets within its payload.
	// The standard decoder can skip ancillary chunks before IHDR.
	if len(b) < 33 || binary.BigEndian.Uint32(b[8:12]) != 13 || string(b[12:16]) != "IHDR" {
		return false
	}
	if b[24] != 8 || (b[25] != 2 && b[25] != 6) || b[28] != 0 {
		return false
	}
	b = b[33:]
	seen := map[string]bool{}
	data := false
	for i := 1; i < 4096 && len(b) >= 12; i++ {
		size := uint64(binary.BigEndian.Uint32(b)) + 12
		if size > uint64(len(b)) {
			return false
		}
		kind := string(b[4:8])
		switch kind {
		case "IDAT":
			data = true
		case "pHYs", "iCCP", "cHRM", "sRGB", "gAMA":
			if data || seen[kind] {
				return false
			}
			seen[kind] = true
		case "IEND":
			return data && size == 12 && len(b) == 12
		default:
			return false
		}
		b = b[size:]
	}
	return false
}

// Bound the marker walk and require one interleaved baseline scan. In
// particular, a progressive decoder could retain large coefficient buffers.
func baselineJPEG(b []byte) bool {
	if len(b) < 4 || b[0] != 0xff || b[1] != 0xd8 {
		return false
	}
	b = b[2:]
	frame := false
	for i := 0; i < 4096 && len(b) >= 4 && b[0] == 0xff; i++ {
		marker := b[1]
		size := int(binary.BigEndian.Uint16(b[2:])) + 2
		if size < 4 || size > len(b) {
			return false
		}
		switch {
		case marker == 0xc0:
			if frame || size != 19 || b[4] != 8 || b[9] != 3 {
				return false
			}
			frame = true
		case marker == 0xda:
			// Go decodes baseline scans even with invalid progression fields.
			if !frame || size != 14 || b[4] != 3 || b[11] != 0 || b[12] != 63 || b[13] != 0 {
				return false
			}
			for j := size; j < len(b)-1; j++ {
				if b[j] != 0xff {
					continue
				}
				j++
				switch {
				case b[j] == 0 || b[j] >= 0xd0 && b[j] <= 0xd7:
				case b[j] == 0xd9:
					return j == len(b)-1
				default:
					return false
				}
			}
			return false
		case marker == 0xdb || marker == 0xc4 || marker == 0xdd || marker >= 0xe0 && marker <= 0xef:
		default:
			return false
		}
		b = b[size:]
	}
	return false
}
