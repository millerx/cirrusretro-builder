package collection

import (
	"fmt"
	"path"
	"strings"

	"github.com/millerx/cirrusretro-builder/internal/catalog"
	"github.com/millerx/cirrusretro-builder/internal/inventory"
	"github.com/millerx/cirrusretro-builder/internal/pack"
)

type SourceIssue struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}
type PersonalReport struct {
	Files      int           `json:"payloads"`
	Tracks     int           `json:"native_tracks"`
	Omitted    []SourceIssue `json:"omitted"`
	Unresolved []SourceIssue `json:"unresolved_releases"`
}

// PersonalNES joins the live source tree to persistent identities by path and
// digest. A release match enriches a game. An unresolved item has its own game.
func PersonalNES(r *catalog.Report, dir, collection string, revision int, out, source, rights, previous string) (PersonalReport, error) {
	report := PersonalReport{Omitted: []SourceIssue{}, Unresolved: []SourceIssue{}}
	m := pack.Manifest{SchemaVersion: 2, Console: "nes", Collection: collection, Revision: revision}
	items := map[string]*catalog.Item{}
	for i := range r.Items {
		item := &r.Items[i]
		if item.Status == "missing" && (item.Format == "nsf" || item.Format == "nsfe") {
			return report, fmt.Errorf("missing catalog item %d; resolve or explicitly omit before publication", item.ID)
		}
		for _, p := range item.Paths {
			items[p] = item
		}
	}
	releases := map[int64]catalog.Game{}
	for _, g := range r.Games {
		releases[g.ID] = g
	}
	priorGame := map[string]string{}
	if previous != "" {
		old, err := pack.Read(previous)
		if err != nil {
			return report, err
		}
		if old.Collection != collection || old.Revision >= revision {
			return report, fmt.Errorf("invalid predecessor namespace or revision")
		}
		for _, g := range old.Games {
			for _, s := range g.Soundtracks {
				priorGame[s.ID] = g.ID
			}
		}
	}
	// Enrichment can resolve a provisional game without changing its ID.
	releaseIDs := map[int64]string{}
	priorReleases := map[string]int64{}
	for _, item := range r.Items {
		prior := priorGame[fmt.Sprintf("soundtrack-%d", item.ID)]
		if prior == "" || item.GameID == 0 {
			continue
		}
		assigned := fmt.Sprintf("game-%d", item.GameID)
		if (strings.HasPrefix(prior, "game-") && prior != assigned) || (releaseIDs[item.GameID] != "" && releaseIDs[item.GameID] != prior) {
			return report, fmt.Errorf("conflicting prior game identity for item %d", item.ID)
		}
		if other := priorReleases[prior]; other != 0 && other != item.GameID {
			return report, fmt.Errorf("previous game %s maps to conflicting releases", prior)
		}
		priorReleases[prior] = item.GameID
		releaseIDs[item.GameID] = prior
	}
	group := map[string]int{}
	sources := map[string]string{}
	_, err := inventory.WalkPlayer(dir, func(f inventory.File) error {
		item := items[f.Path]
		delete(items, f.Path)
		if item != nil && item.SHA != f.SHA256 && (item.Format == "nsf" || item.Format == "nsfe") {
			return fmt.Errorf("catalog bytes changed at %q; refresh and reconcile", f.Path)
		}
		if f.Status != "inspected" {
			report.Omitted = append(report.Omitted, SourceIssue{f.Path, f.Reason})
			return nil
		}
		if item == nil || item.Tracks != f.NES.NativeCount || item.Format != f.Format {
			return fmt.Errorf("unreconciled source %q; sync catalog", f.Path)
		}
		if item.Status == "omitted" || f.DuplicateOf != "" {
			reason := "explicit catalog omission"
			if f.DuplicateOf != "" {
				reason = "exact duplicate of " + f.DuplicateOf
			}
			report.Omitted = append(report.Omitted, SourceIssue{f.Path, reason})
			return nil
		}
		if item.Status == "stale" {
			return fmt.Errorf("retired release choice for %q", f.Path)
		}
		release := releases[item.GameID]
		sid := fmt.Sprintf("soundtrack-%d", item.ID)
		id := fmt.Sprintf("game-%d", release.ID)
		if existing := releaseIDs[release.ID]; existing != "" {
			id = existing
		}
		title := f.Credits["game"]
		if title == "" {
			title = strings.TrimSuffix(path.Base(f.Path), path.Ext(f.Path))
		}
		if release.ID == 0 {
			id = fmt.Sprintf("local-game-%d", item.ID)
			if old := priorGame[sid]; (old != "" && old != id) || priorReleases[id] != 0 {
				return fmt.Errorf("previously associated release for %q needs reconciliation", f.Path)
			}
			release.Title, release.Region = title, "unknown"
			report.Unresolved = append(report.Unresolved, SourceIssue{f.Path, item.Status})
		}
		pos, ok := group[id]
		if !ok {
			pos = len(m.Games)
			group[id] = pos
			game := pack.Game{ID: id, Title: release.Title, ReleaseRegion: release.Region}
			if release.Status == "retail" {
				kind := "commercial"
				game.ReleaseType = &kind
			}
			if release.ReleaseClass == "unlicensed" {
				license := "unlicensed"
				game.OriginalLicense = &license
			}
			m.Games = append(m.Games, game)
		}
		name := fmt.Sprintf("music/item-%d.%s", item.ID, f.Format)
		credit, basis := item.Credit, item.Rights
		if credit == "" {
			credit = source
		}
		if basis == "" {
			basis = rights
		}
		if credit == "" || basis == "" {
			return fmt.Errorf("missing source or usage basis for %q", f.Path)
		}
		m.Files = append(m.Files, pack.File{Path: name, SHA256: f.SHA256, SourceRegion: item.Region, Source: credit, Rights: basis})
		sources[name] = f.Path
		s := pack.Soundtrack{ID: sid, Title: title}
		for i := 1; i <= f.NES.NativeCount; i++ {
			t := pack.Track{ID: fmt.Sprintf("track-%d-%d", item.ID, i), Index: i, File: name, Title: item.Labels[i]}
			if t.Title == "" && len(f.NES.Tracks) > 0 {
				t.Title = f.NES.Tracks[i-1].Title
			}
			if t.Title == "" {
				t.Title = fmt.Sprintf("Track %d", i)
			}
			s.Tracks = append(s.Tracks, t)
		}
		m.Games[pos].Soundtracks = append(m.Games[pos].Soundtracks, s)
		report.Files++
		report.Tracks += len(s.Tracks)
		if report.Files > 2048 || report.Tracks > 65536 {
			return fmt.Errorf("personal NES collection exceeds v2 capacity")
		}
		return nil
	})
	if err != nil {
		return report, err
	}
	if len(items) != 0 {
		return report, fmt.Errorf("%d catalog paths missing from source tree; reconcile inventory", len(items))
	}
	return report, pack.GenerateRevision(m, dir, out, sources, previous)
}
