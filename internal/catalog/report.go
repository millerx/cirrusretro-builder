package catalog

import (
	"database/sql"
	"strings"
	"unicode"

	"github.com/millerx/cirrusretro-builder/internal/provider"
)

type Game struct {
	ID           int64  `json:"id"`
	Title        string `json:"title"`
	Region       string `json:"region"`
	Status       string `json:"status"`
	Provider     string `json:"provider"`
	Source       string `json:"source"`
	Key          string `json:"key"`
	Original     string `json:"original"`
	AsOf         string `json:"as_of"`
	Terms        string `json:"terms"`
	SourceSHA    string `json:"source_sha256"`
	ReleaseClass string `json:"release_class,omitempty"`
}

type Item struct {
	ID               int64          `json:"id"`
	SHA              string         `json:"sha256"`
	Format           string         `json:"format"`
	Tracks           int            `json:"track_count"`
	GameTag          string         `json:"game_tag,omitempty"`
	InventoryOnly    bool           `json:"inventory_only,omitempty"`
	TrackTag         string         `json:"track_tag,omitempty"`
	Paths            []string       `json:"paths"`
	Labels           map[int]string `json:"track_titles,omitempty"`
	Status           string         `json:"status"`
	GameID           int64          `json:"selected_game,omitempty"`
	Candidates       []int64        `json:"candidates,omitempty"`
	ExcludedVariants []int64        `json:"excluded_variants,omitempty"`
	TitleSuggestions []int64        `json:"title_suggestions,omitempty"`
	Region           string         `json:"source_region"`
	Credit           string         `json:"source_credit,omitempty"`
	Rights           string         `json:"rights,omitempty"`
}

type Report struct {
	Games []Game `json:"games"`
	Items []Item `json:"items"`
}

func normalized(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }

// titleSuggestionKey recognizes article ordering in release lists and treats
// punctuation and spacing as presentation differences. Use it only for leads.
func titleSuggestionKey(title string) string {
	if i := strings.LastIndexByte(title, ','); i >= 0 {
		article := normalized(title[i+1:])
		switch article {
		case "a", "an", "the":
			title = article + " " + title[:i]
		}
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, title)
}

// View reads a consistent snapshot. A match requires one US retail NES row
// and no other US candidate with the same normalized embedded game title.
func View(db *sql.DB) (*Report, error) {
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	report := Report{Games: []Game{}, Items: []Item{}}
	games := map[int64]Game{}
	byTitle := map[string][]int64{}
	bySuggestedTitle := map[string][]int64{}
	worldwide := map[string][]int64{}
	excludedDAT := map[string][]int64{}
	rows, err := tx.Query("SELECT id,title,region,status,provider,source,key,original,as_of,terms,source_sha FROM games WHERE active=1 ORDER BY id")
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var g Game
		if err := rows.Scan(&g.ID, &g.Title, &g.Region, &g.Status, &g.Provider, &g.Source, &g.Key, &g.Original, &g.AsOf, &g.Terms, &g.SourceSHA); err != nil {
			rows.Close()
			return nil, err
		}
		if g.Provider == "no-intro" {
			g.ReleaseClass = provider.ClassifyNoIntro(g.Original)
		}
		report.Games = append(report.Games, g)
		games[g.ID] = g
		key := normalized(g.Title)
		switch {
		case g.Region == "US" && g.Provider == "no-intro" && g.Status == "excluded":
			excludedDAT[key] = append(excludedDAT[key], g.ID)
		case g.Region == "US":
			byTitle[key] = append(byTitle[key], g.ID)
			if suggestion := titleSuggestionKey(g.Title); g.Status != "excluded" && suggestion != "" {
				bySuggestedTitle[suggestion] = append(bySuggestedTitle[suggestion], g.ID)
			}
		case g.Region == "world" && g.Status == "candidate":
			worldwide[key] = append(worldwide[key], g.ID)
		}
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	rows, err = tx.Query(`SELECT i.id,v.sha,v.format,v.tracks,v.game_tag,v.track_tag,v.inventory_only,coalesce(i.manual,0),i.omitted,i.region,i.credit,i.rights
FROM items i JOIN versions v ON v.item=i.id AND v.sha=i.current_sha ORDER BY i.id`)
	if err != nil {
		return nil, err
	}
	index := map[int64]int{}
	for rows.Next() {
		var item Item
		var manual int64
		var omitted bool
		if err = rows.Scan(&item.ID, &item.SHA, &item.Format, &item.Tracks, &item.GameTag, &item.TrackTag, &item.InventoryOnly, &manual, &omitted, &item.Region, &item.Credit, &item.Rights); err != nil {
			rows.Close()
			return nil, err
		}
		if item.Format == "nsf" || item.Format == "nsfe" {
			key := normalized(item.GameTag)
			item.Candidates = byTitle[key]
			item.ExcludedVariants = excludedDAT[key]
			if len(item.Candidates) == 0 {
				item.Candidates = worldwide[key]
			}
			if len(item.Candidates) == 0 && len(item.ExcludedVariants) == 0 {
				item.TitleSuggestions = bySuggestedTitle[titleSuggestionKey(item.GameTag)]
			}
		}
		switch {
		case omitted:
			item.Status = "omitted"
		case manual != 0:
			item.GameID = manual
			if _, ok := games[manual]; ok {
				item.Status = "manual"
			} else {
				item.Status = "stale"
			}
		case len(item.Candidates) > 1:
			item.Status = "ambiguous"
		case len(item.Candidates) == 1:
			g := games[item.Candidates[0]]
			if g.Region == "US" && g.Status == "retail" {
				item.GameID, item.Status = g.ID, "matched"
			} else {
				item.Status = "needs-review"
			}
		case len(item.ExcludedVariants) != 0 || len(item.TitleSuggestions) != 0:
			item.Status = "needs-review"
		default:
			item.Status = "unmatched"
		}
		index[item.ID] = len(report.Items)
		report.Items = append(report.Items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	rows, err = tx.Query(`SELECT i.id,p.path FROM items i JOIN versions v ON v.item=i.id AND v.sha=i.current_sha JOIN paths p ON p.sha=v.sha ORDER BY i.id,p.path`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int64
		var path string
		if err = rows.Scan(&id, &path); err != nil {
			rows.Close()
			return nil, err
		}
		item := &report.Items[index[id]]
		item.Paths = append(item.Paths, path)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	rows, err = tx.Query("SELECT item,idx,title FROM labels ORDER BY item,idx")
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int64
		var idx int
		var title string
		if err = rows.Scan(&id, &idx, &title); err != nil {
			rows.Close()
			return nil, err
		}
		item := &report.Items[index[id]]
		if item.Labels == nil {
			item.Labels = map[int]string{}
		}
		item.Labels[idx] = title
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	for i := range report.Items {
		if len(report.Items[i].Paths) == 0 && report.Items[i].Status != "omitted" {
			report.Items[i].Status = "missing"
		}
	}
	return &report, tx.Commit()
}
