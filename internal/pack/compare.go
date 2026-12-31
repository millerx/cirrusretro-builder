package pack

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// Entity records only the entity's own attributes. Child changes are listed
// independently, and position preserves meaningful catalog display order.
type Entity struct {
	ConsoleImage    *ConsoleImage `json:"console_image,omitempty"`
	BoxArt          *BoxArt       `json:"box_art,omitempty"`
	Cover           *string       `json:"cover,omitempty"`
	OriginalLicense *string       `json:"original_license,omitempty"`
	ReleaseType     *string       `json:"release_type,omitempty"`
	Attribution     *string       `json:"attribution,omitempty"`
	Composer        *string       `json:"composer,omitempty"`
	DurationMS      *int32        `json:"duration_ms,omitempty"`
	FadeMS          *int32        `json:"fade_ms,omitempty"`
	SoundEffect     *bool         `json:"sound_effect,omitempty"`
	Kind            string        `json:"kind"`
	Title           string        `json:"title,omitempty"`
	Region          string        `json:"region,omitempty"`
	Parent          string        `json:"parent,omitempty"`
	Position        int           `json:"position,omitempty"`
	File            string        `json:"file,omitempty"`
	Index           int           `json:"index,omitempty"`
	SHA             string        `json:"sha256,omitempty"`
	Source          string        `json:"source,omitempty"`
	Rights          string        `json:"rights,omitempty"`
}
type Change struct {
	ID     string  `json:"id"`
	Action string  `json:"action"`
	Before *Entity `json:"before,omitempty"`
	After  *Entity `json:"after,omitempty"`
}
type Comparison struct {
	OldSchema   int    `json:"old_schema_version"`
	NewSchema   int    `json:"new_schema_version"`
	OldConsole  string `json:"old_console,omitempty"`
	NewConsole  string `json:"new_console,omitempty"`
	identityErr error
	Collection  string   `json:"collection_id"`
	OldRevision int      `json:"old_revision"`
	NewRevision int      `json:"new_revision"`
	Changes     []Change `json:"changes"`
}

func entities(m *Manifest) map[string]Entity {
	result := map[string]Entity{}
	if m.ConsoleImage != nil || m.BoxArt != nil {
		result["artwork/"] = Entity{Kind: "artwork", ConsoleImage: m.ConsoleImage, BoxArt: m.BoxArt}
	}
	for i, g := range m.Games {
		result[g.ID] = Entity{Kind: "game", Cover: g.Cover, Title: g.Title, Region: g.ReleaseRegion, OriginalLicense: g.OriginalLicense, ReleaseType: g.ReleaseType, Position: i + 1}
		for j, s := range g.Soundtracks {
			result[s.ID] = Entity{Kind: "soundtrack", Attribution: s.Attribution, Title: s.Title, Parent: g.ID, Position: j + 1}
			for k, t := range s.Tracks {
				result[t.ID] = Entity{Kind: "track", Composer: t.Composer, DurationMS: t.DurationMS, FadeMS: t.FadeMS, SoundEffect: t.SoundEffect, Title: t.Title, Parent: s.ID, Position: k + 1, File: t.File, Index: t.Index}
			}
		}
	}
	for _, f := range m.Files {
		result[f.Path] = Entity{Kind: "file", Region: f.SourceRegion, SHA: f.SHA256, Source: f.Source, Rights: f.Rights}
	}
	return result
}

func Compare(oldPath, newPath string) (*Comparison, error) {
	profiles := map[string]int{}
	old, err := readPack(oldPath, profiles)
	if err != nil {
		return nil, err
	}
	next, err := readPack(newPath, profiles)
	if err != nil {
		return nil, err
	}
	if old.Collection != next.Collection {
		return nil, fmt.Errorf("different collection IDs")
	}
	result := Comparison{OldConsole: old.Console, NewConsole: next.Console, OldSchema: old.SchemaVersion, NewSchema: next.SchemaVersion, Collection: old.Collection, OldRevision: old.Revision, NewRevision: next.Revision, Changes: []Change{}}
	a, b := entities(old), entities(next)
	if next.SchemaVersion >= 2 {
		result.identityErr = compareBindings(old, next, a, b)
	}
	for id, before := range a {
		after, ok := b[id]
		delete(b, id)
		switch {
		case !ok:
			result.Changes = append(result.Changes, Change{id, "removed", &before, nil})
		case !reflect.DeepEqual(before, after):
			result.Changes = append(result.Changes, Change{id, "changed", &before, &after})
		}
	}
	for id, after := range b {
		result.Changes = append(result.Changes, Change{id, "added", nil, &after})
	}
	slices.SortFunc(result.Changes, func(a, b Change) int { return strings.Compare(a.ID, b.ID) })
	return &result, nil
}

// ValidateUpdate checks additional invariants visible between two revisions.
func (c Comparison) ValidateUpdate() error {
	if c.NewSchema < c.OldSchema {
		return fmt.Errorf("schema downgrade")
	}
	if c.identityErr != nil {
		return c.identityErr
	}
	if c.NewRevision <= c.OldRevision {
		return fmt.Errorf("update revision must increase")
	}
	for _, change := range c.Changes {
		if change.Before != nil && change.After != nil && change.Before.Kind != change.After.Kind {
			return fmt.Errorf("entity %s changed kind", change.ID)
		}
	}
	return nil
}

// Check both directions. Keeping an ID must keep its native selection, and
// keeping the same selection must keep its ID, including across migration.
func compareBindings(old, next *Manifest, before, after map[string]Entity) error {
	if old.SchemaVersion >= 2 && old.Console != next.Console {
		return fmt.Errorf("collection console changed")
	}
	if old.SchemaVersion == 1 {
		for _, f := range old.Files {
			if payloadConsole(f.Path) != next.Console {
				return fmt.Errorf("v1 payload %s is outside the successor console", f.Path)
			}
		}
	}
	type selector struct {
		hash  string
		index int
	}
	byHash := map[selector]string{}
	byPath := map[selector]string{}
	for _, g := range next.Games {
		for _, s := range g.Soundtracks {
			for _, t := range s.Tracks {
				byHash[selector{after[t.File].SHA, t.Index}] = t.ID
				byPath[selector{t.File, t.Index}] = t.ID
			}
		}
	}
	for _, g := range old.Games {
		for _, s := range g.Soundtracks {
			for _, t := range s.Tracks {
				sha := before[t.File].SHA
				if id := byHash[selector{sha, t.Index}]; id != "" && id != t.ID {
					return fmt.Errorf("native selection remapped from %s to %s", t.ID, id)
				}
				if id := byPath[selector{t.File, t.Index}]; id != "" && id != t.ID {
					return fmt.Errorf("member selection remapped from %s to %s", t.ID, id)
				}
				n, ok := after[t.ID]
				if !ok {
					continue
				}
				sameProgram := old.programs[t.File] != "" && old.programs[t.File] == next.programs[n.File]
				if t.Index != n.Index || (sha != after[n.File].SHA && !(sameProgram && t.File == n.File)) {
					return fmt.Errorf("unconfirmed native identity change on %s", t.ID)
				}
			}
		}
	}
	return nil
}
