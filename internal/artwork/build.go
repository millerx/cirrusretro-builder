// Package artwork joins local resource files to a validated collection.
// It never resolves DNS, fetches covers or writes to the curation database.
package artwork

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/millerx/cirrusretro-builder/internal/pack"
	"github.com/millerx/cirrusretro-builder/internal/provider"
)

type Options struct {
	TrackOpen                              bool
	LibretroIndex, AsOf                    string
	NoIntro                                *provider.Snapshot
	Resources, Mapping, Aliases, Overrides string
}
type Report struct {
	Overridden    []string `json:"overridden_game_ids,omitempty"`
	Review        []string `json:"review_game_ids,omitempty"`
	Games         int      `json:"games"`
	Matched       int      `json:"matched"`
	BlankRows     int      `json:"blank_rows"`
	Unmatched     []string `json:"unmatched_game_ids"`
	Ambiguous     []string `json:"ambiguous_game_ids"`
	Unknown       []string `json:"unknown_mapping_keys"`
	AmbiguousKeys []string `json:"ambiguous_mapping_keys"`
}

func local(name string) ([]byte, error) {
	return boundedInput(name, 1<<20)
}

func boundedInput(name string, limit int64) ([]byte, error) {
	st, err := os.Stat(name)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() > limit {
		return nil, fmt.Errorf("invalid artwork input %q", name)
	}
	f, err := os.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit || !utf8.Valid(b) || bytes.IndexByte(b, 0) >= 0 {
		return nil, fmt.Errorf("invalid artwork input %q", name)
	}
	return b, nil
}

func Build(old, out string, o Options) (Report, error) {
	var report Report
	if o.TrackOpen && (o.Mapping == "" || o.Aliases != "" || o.Overrides != "") {
		return report, fmt.Errorf("--track-open requires an owner path mapping without aliases or overrides")
	}
	m, err := pack.Read(old)
	if err != nil {
		return report, err
	}
	if m.SchemaVersion < 2 {
		return report, fmt.Errorf("build-v3 requires a single-console v2 or v3 predecessor")
	}
	dir := filepath.Join(o.Resources, "consoles", m.Console)
	b, err := local(filepath.Join(dir, "image.json"))
	if err != nil {
		return report, err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var img pack.ConsoleImage
	if err = dec.Decode(&img); err != nil {
		return report, err
	}
	if dec.Decode(new(any)) != io.EOF {
		return report, fmt.Errorf("trailing image descriptor data")
	}
	m.ConsoleImage = &img
	if o.LibretroIndex != "" {
		if o.Mapping != "" {
			return report, fmt.Errorf("Libretro index cannot be mixed with a mapping")
		}
		if err = applyIndex(m, o, &report); err != nil {
			return report, err
		}
	} else if o.NoIntro != nil || o.AsOf != "" {
		return report, fmt.Errorf("index options require --libretro-index")
	} else if o.Mapping != "" {
		if err = reconcile(m, o, &report); err != nil {
			return report, err
		}
	} else if o.Aliases != "" || o.Overrides != "" {
		return report, fmt.Errorf("aliases and overrides require a mapping")
	}
	m.SchemaVersion = 3
	m.Revision++
	report.Games = len(m.Games)
	pending := map[string]bool{}
	for _, id := range report.Review {
		pending[id] = true
	}
	for _, id := range report.Ambiguous {
		pending[id] = true
	}
	for _, g := range m.Games {
		if g.Cover != nil {
			report.Matched++
		} else if !pending[g.ID] {
			report.Unmatched = append(report.Unmatched, g.ID)
		}
	}
	return report, pack.FromArchive(*m, old, dir, out)
}

func rows(b []byte, fields int, visit func([]string) error) error {
	r := csv.NewReader(bytes.NewReader(b))
	r.FieldsPerRecord = fields
	for n := 0; ; n++ {
		row, err := r.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if n >= 8192 {
			return fmt.Errorf("too many mapping rows")
		}
		for _, s := range row {
			if len(s) > 1024 || strings.ContainsAny(s, "\r\n") {
				return fmt.Errorf("invalid mapping field")
			}
		}
		if strings.TrimSpace(row[0]) == "" {
			return fmt.Errorf("empty mapping key")
		}
		if err = visit(row); err != nil {
			return fmt.Errorf("row %d: %w", n+1, err)
		}
	}
}

// A collision is represented by a present key with an empty game ID.
type index map[string]string

func (x index) add(key, id string) {
	if old, ok := x[key]; ok && old != id {
		id = ""
	}
	x[key] = id
}

func normalize(title string) string {
	s := strings.ToLower(strings.Join(strings.Fields(title), " "))
	if i := strings.LastIndexByte(s, ','); i >= 0 {
		switch article := strings.TrimSpace(s[i+1:]); article {
		case "the", "a", "an":
			return article + " " + strings.TrimSpace(s[:i])
		}
	}
	return s
}

func reconcile(m *pack.Manifest, o Options, report *Report) error {
	data, err := local(o.Mapping)
	if err != nil {
		return err
	}
	prefix, body, ok := bytes.Cut(data, []byte{'\n'})
	base := strings.TrimSuffix(string(prefix), "\r")
	if !ok {
		return fmt.Errorf("missing mapping header")
	}
	source := &pack.BoxArt{BaseURL: base}
	switch {
	case base == pack.NESBase && m.Console == "nes":
		source.Provider = pack.ZopharProvider
		source.Access = "offline-only"
		source.Rights = "Private references only. Cover rights remain with their owners. Retrieval and reuse require separate clearance."
		if o.TrackOpen {
			source.Access = pack.TrackOpen
			source.Rights = "Owner-supplied mapping. Private US identification only on explicit track-list open. Artwork belongs to its respective rightsholders. No redistribution."
		}
	case base == pack.StudyBase && !o.TrackOpen:
		source.Access = "test-only"
		source.Provider = "Builder synthetic study"
		source.Rights = "CC0-1.0"
	default:
		return fmt.Errorf("invalid mapping origin for console or access mode")
	}
	paths, exact, normalized := index{}, index{}, index{}
	ids := map[string]bool{}
	addTitle := func(title, id string) {
		exact.add(title, id)
		normalized.add(normalize(title), id)
	}
	for _, g := range m.Games {
		ids[g.ID] = true
		addTitle(g.Title, g.ID)
		for _, s := range g.Soundtracks {
			for _, t := range s.Tracks {
				paths.add(t.File, g.ID)
			}
		}
	}
	curated := func(file string, visit func(string, string) error) error {
		if file == "" {
			return nil
		}
		b, err := local(file)
		if err != nil {
			return err
		}
		return rows(b, 3, func(r []string) error {
			if r[0] != m.Collection || !ids[r[1]] {
				return fmt.Errorf("stale collection or game ID")
			}
			return visit(r[1], r[2])
		})
	}
	if err = curated(o.Aliases, func(id, title string) error {
		if strings.TrimSpace(title) == "" {
			return fmt.Errorf("empty alias")
		}
		addTitle(title, id)
		return nil
	}); err != nil {
		return err
	}
	choices := index{}
	err = rows(body, 2, func(r []string) error {
		key, name := r[0], r[1]
		if o.TrackOpen && (!strings.HasPrefix(key, "music/") || paths[key] == "") {
			return fmt.Errorf("track-open requires a unique inventoried music path")
		}
		if name == "" {
			report.BlankRows++
			return nil
		}
		if err := source.CheckCover(m.Console, name); err != nil {
			return err
		}
		var id string
		var found bool
		if strings.HasPrefix(key, "music/") {
			id, found = paths[key]
		} else {
			id, found = exact[key]
			if !found {
				id, found = normalized[normalize(key)]
			}
		}
		switch {
		case !found:
			report.Unknown = append(report.Unknown, key)
		case id == "":
			report.AmbiguousKeys = append(report.AmbiguousKeys, key)
		default:
			choices.add(id, name)
		}
		return nil
	})
	if err != nil {
		return err
	}
	overrides := map[string]string{}
	if err = curated(o.Overrides, func(id, name string) error {
		if _, ok := overrides[id]; ok {
			return fmt.Errorf("duplicate override")
		}
		if name != "" {
			if err := source.CheckCover(m.Console, name); err != nil {
				return err
			}
		}
		overrides[id] = name
		return nil
	}); err != nil {
		return err
	}
	m.BoxArt = nil
	for i := range m.Games {
		g := &m.Games[i]
		g.Cover = nil
		name, manual := overrides[g.ID]
		if !manual {
			var found bool
			name, found = choices[g.ID]
			if found && name == "" {
				report.Ambiguous = append(report.Ambiguous, g.ID)
			}
		}
		if name != "" {
			g.Cover = &name
			m.BoxArt = source
		}
	}
	return nil
}
