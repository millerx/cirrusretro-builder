package pack

import (
	"fmt"
	"slices"
	"strings"
)

// Entity records only the entity's own attributes. Child changes are listed
// independently, and position preserves meaningful catalog display order.
type Entity struct {
	Kind     string `json:"kind"`
	Title    string `json:"title,omitempty"`
	Region   string `json:"region,omitempty"`
	Parent   string `json:"parent,omitempty"`
	Position int    `json:"position,omitempty"`
	File     string `json:"file,omitempty"`
	Index    int    `json:"index,omitempty"`
	SHA      string `json:"sha256,omitempty"`
	Source   string `json:"source,omitempty"`
	Rights   string `json:"rights,omitempty"`
}
type Change struct {
	ID     string  `json:"id"`
	Action string  `json:"action"`
	Before *Entity `json:"before,omitempty"`
	After  *Entity `json:"after,omitempty"`
}
type Comparison struct {
	Collection  string   `json:"collection_id"`
	OldRevision int      `json:"old_revision"`
	NewRevision int      `json:"new_revision"`
	Changes     []Change `json:"changes"`
}

func entities(m *Manifest) map[string]Entity {
	result := map[string]Entity{}
	for i, g := range m.Games {
		result[g.ID] = Entity{Kind: "game", Title: g.Title, Region: g.ReleaseRegion, Position: i + 1}
		for j, s := range g.Soundtracks {
			result[s.ID] = Entity{Kind: "soundtrack", Title: s.Title, Parent: g.ID, Position: j + 1}
			for k, t := range s.Tracks {
				result[t.ID] = Entity{Kind: "track", Title: t.Title, Parent: s.ID, Position: k + 1, File: t.File, Index: t.Index}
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
	result := Comparison{old.Collection, old.Revision, next.Revision, []Change{}}
	a, b := entities(old), entities(next)
	for id, before := range a {
		after, ok := b[id]
		delete(b, id)
		switch {
		case !ok:
			result.Changes = append(result.Changes, Change{id, "removed", &before, nil})
		case before != after:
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
