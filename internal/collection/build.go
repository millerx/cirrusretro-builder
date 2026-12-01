// Package collection projects a private NES-US catalog onto the v1 contract.
package collection

import (
	"fmt"

	"github.com/millerx/cirrusretro-builder/internal/catalog"
	"github.com/millerx/cirrusretro-builder/internal/pack"
)

type Summary struct {
	Games   int            `json:"games"`
	Files   int            `json:"files"`
	Tracks  int            `json:"tracks"`
	Skipped map[string]int `json:"skipped_items"`
}

func Build(r *catalog.Report, dir, collection string, revision int, out string) (*Summary, error) {
	m := pack.Manifest{SchemaVersion: 1, Collection: collection, Revision: revision}
	games := map[int64]catalog.Game{}
	for _, g := range r.Games {
		games[g.ID] = g
	}
	group := map[int64]int{}
	sources := map[string]string{}
	result := Summary{Skipped: map[string]int{}}
	for _, item := range r.Items {
		if item.InventoryOnly || item.Format == "nsfe" {
			result.Skipped["outside-v1-profile"]++
			continue
		}
		g := games[item.GameID]
		switch item.Status {
		case "stale":
			return nil, fmt.Errorf("item %d has a retired manual release selection", item.ID)
		case "missing":
			if item.GameID != 0 && (g.ID == 0 || g.Region == "US") {
				return nil, fmt.Errorf("selected item %d is missing", item.ID)
			}
			result.Skipped[item.Status]++
			continue
		case "matched", "manual":
		default:
			result.Skipped[item.Status]++
			continue
		}
		if g.Region != "US" || item.Format != "nsf" {
			result.Skipped["outside-nes-us"]++
			continue
		}
		if len(item.Paths) == 0 || item.Tracks < 1 || item.Tracks > 255 {
			return nil, fmt.Errorf("invalid path or subsong count for item %d", item.ID)
		}
		if len(m.Files) >= 255 {
			return nil, fmt.Errorf("v1 allows 255 music files")
		}
		if item.Credit == "" || item.Rights == "" {
			return nil, fmt.Errorf("item %d needs catalog credit with source region, attribution and rights", item.ID)
		}
		pos, ok := group[g.ID]
		if !ok {
			pos = len(m.Games)
			group[g.ID] = pos
			m.Games = append(m.Games, pack.Game{ID: fmt.Sprintf("game-%d", g.ID), Title: g.Title, ReleaseRegion: g.Region})
		}
		name := fmt.Sprintf("music/item-%d.%s", item.ID, item.Format)
		sources[name] = item.Paths[0]
		m.Files = append(m.Files, pack.File{Path: name, SHA256: item.SHA, SourceRegion: item.Region, Source: item.Credit, Rights: item.Rights})
		s := pack.Soundtrack{ID: fmt.Sprintf("soundtrack-%d", item.ID), Title: g.Title}
		for i := 1; i <= item.Tracks; i++ {
			title := item.Labels[i]
			if title == "" {
				title = fmt.Sprintf("Track %d", i)
			}
			s.Tracks = append(s.Tracks, pack.Track{ID: fmt.Sprintf("track-%d-%d", item.ID, i), Title: title, File: name, Index: i})
		}
		m.Games[pos].Soundtracks = append(m.Games[pos].Soundtracks, s)
		result.Tracks += len(s.Tracks)
	}
	result.Games, result.Files = len(m.Games), len(m.Files)
	if result.Files == 0 {
		return nil, fmt.Errorf("no selected NES-US sources")
	}
	if err := pack.Generate(m, dir, out, sources); err != nil {
		return nil, err
	}
	return &result, nil
}
