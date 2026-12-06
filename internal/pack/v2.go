package pack

import (
	"fmt"
	"path"
	"regexp"

	"github.com/millerx/cirrusretro-builder/internal/inventory"
)

const (
	v2Archive   = 256 << 20
	v2Manifest  = 16 << 20
	v2Directory = 512 << 10
	v2Payloads  = 2048
	v2Tracks    = 65536
)

type archiveLimits struct {
	archive, manifest, directory, files int
	names                               *regexp.Regexp
}

func envelope(version int) archiveLimits {
	if version == 2 {
		return archiveLimits{v2Archive, v2Manifest, v2Directory, v2Payloads, v2member}
	}
	return archiveLimits{MaxArchiveBytes, MaxManifestBytes, 128 << 10, MaxPayloads, member}
}
func payloadConsole(name string) string {
	switch path.Ext(name) {
	case ".nsf", ".nsfe":
		return "nes"
	case ".spc":
		return "snes"
	case ".vgm":
		return "genesis"
	}
	return ""
}

func v2Field(key string) bool {
	switch key {
	case "console", "original_license", "release_type", "attribution", "composer", "duration_ms", "fade_ms", "sound_effect":
		return true
	}
	return false
}
func arrayLimit(key string) int {
	switch key {
	case "games", "soundtracks", "files":
		return v2Payloads
	case "tracks":
		return v2Tracks
	}
	return 0
}

// Each native selection has exactly one identity. A payload belongs to one
// soundtrack. Multiple single-track payloads can make up a soundtrack.
func (m *Manifest) validateV2(counts map[string]int, native map[string]*inventory.NES) error {
	owners := map[string]string{}
	hashes := map[string]bool{}
	for _, f := range m.Files {
		console := payloadConsole(f.Path)
		if m.Console != console || hashes[f.SHA256] {
			return fmt.Errorf("console mismatch or duplicate payload at %s", f.Path)
		}
		hashes[f.SHA256] = true
	}
	selected := map[string]map[int]bool{}
	playlistEntries := 0
	for _, g := range m.Games {
		if g.OriginalLicense != nil && *g.OriginalLicense != "licensed" && *g.OriginalLicense != "unlicensed" {
			return fmt.Errorf("invalid original licensing status")
		}
		if g.ReleaseType != nil && *g.ReleaseType != "commercial" && *g.ReleaseType != "noncommercial" {
			return fmt.Errorf("invalid release type")
		}
		for _, s := range g.Soundtracks {
			if s.Attribution != nil && !label(*s.Attribution) {
				return fmt.Errorf("invalid soundtrack attribution")
			}
			for _, t := range s.Tracks {
				if t.Index < 1 || t.Index > counts[t.File] {
					return fmt.Errorf("invalid native index for %q", t.ID)
				}
				if selected[t.File] == nil {
					selected[t.File] = map[int]bool{}
					owners[t.File] = s.ID
					n := native[t.File]
					if n != nil && n.Playlist != nil {
						playlistEntries += len(*n.Playlist)
					} else {
						playlistEntries += counts[t.File]
					}
				}
				if owners[t.File] != s.ID || selected[t.File][t.Index] {
					return fmt.Errorf("duplicate native identity or shared payload for %q", t.ID)
				}
				selected[t.File][t.Index] = true
				if t.Composer != nil && !label(*t.Composer) {
					return fmt.Errorf("invalid composer on %q", t.ID)
				}
				if t.SoundEffect != nil && !*t.SoundEffect {
					n := native[t.File]
					if n != nil && len(n.Tracks) > 0 && n.Tracks[t.Index-1].SoundEffect {
						return fmt.Errorf("classification contradicts native psfx on %q", t.ID)
					}
				}
				if t.DurationMS != nil || t.FadeMS != nil {
					n := native[t.File]
					if n == nil {
						return fmt.Errorf("timing override outside NES profile")
					}
					var embedded inventory.Track
					if len(n.Tracks) > 0 {
						embedded = n.Tracks[t.Index-1]
					}
					if invalidTiming(t.DurationMS, embedded.DurationMS) || invalidTiming(t.FadeMS, embedded.FadeMS) {
						return fmt.Errorf("invalid or conflicting timing on %q", t.ID)
					}
				}
			}
		}
	}
	if playlistEntries > v2Tracks {
		return fmt.Errorf("too many playlist positions")
	}
	for name, count := range counts {
		if len(selected[name]) != count {
			return fmt.Errorf("incomplete native subsongs for %s", name)
		}
	}
	return nil
}
func invalidTiming(override, embedded *int32) bool {
	return override != nil && (*override < -1 || *override > 3600000 || embedded != nil)
}

// Group payloads by first appearance in each soundtrack. An authored NSFe
// playlist can omit and repeat native tracks. Preserve both decisions.
func (m *Manifest) listeningOrder(native map[string]*inventory.NES, counts map[string]int, order map[string][]string) {
	for _, g := range m.Games {
		for _, s := range g.Soundtracks {
			var files []string
			ids := map[string][]string{}
			for _, t := range s.Tracks {
				if ids[t.File] == nil {
					files = append(files, t.File)
					ids[t.File] = make([]string, counts[t.File])
				}
				n := native[t.File]
				effect := t.SoundEffect != nil && *t.SoundEffect
				if n != nil && len(n.Tracks) > 0 {
					effect = effect || n.Tracks[t.Index-1].SoundEffect
				}
				if !effect {
					ids[t.File][t.Index-1] = t.ID
				}
			}
			positions := []string{}
			for _, f := range files {
				n := native[f]
				if n != nil && n.Playlist != nil {
					for _, i := range *n.Playlist {
						if id := ids[f][i-1]; id != "" {
							positions = append(positions, id)
						}
					}
				} else {
					for _, id := range ids[f] {
						if id != "" {
							positions = append(positions, id)
						}
					}
				}
			}
			order[s.ID] = positions
		}
	}
}
