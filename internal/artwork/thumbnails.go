package artwork

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/millerx/cirrusretro-builder/internal/pack"
	"github.com/millerx/cirrusretro-builder/internal/provider"
)

// These are index labels, never a list of approved download origins.
var systems = map[string]string{
	"nes":     "Nintendo - Nintendo Entertainment System",
	"snes":    "Nintendo - Super Nintendo Entertainment System",
	"genesis": "Sega - Mega Drive - Genesis",
}

type Coverage struct {
	Provider      string  `json:"provider"`
	Rights        string  `json:"rights"`
	Console       string  `json:"console"`
	Collection    string  `json:"collection_id"`
	Revision      int     `json:"revision"`
	Index         string  `json:"index_source"`
	AsOf          string  `json:"index_as_of"`
	Digest        string  `json:"index_sha256"`
	Entries       int     `json:"index_filenames"`
	DATSource     string  `json:"no_intro_source,omitempty"`
	DATTerms      string  `json:"no_intro_terms,omitempty"`
	DATDate       string  `json:"no_intro_as_of,omitempty"`
	DATDigest     string  `json:"no_intro_source_sha256,omitempty"`
	AliasesDigest string  `json:"aliases_sha256,omitempty"`
	Access        string  `json:"access"`
	Total         int     `json:"total"`
	Matched       int     `json:"matched"`
	Ambiguous     int     `json:"ambiguous"`
	Review        int     `json:"review"`
	Unmatched     int     `json:"unmatched"`
	Games         []Match `json:"games"`
}

type Match struct {
	GameID   string `json:"game_id"`
	Title    string `json:"title"`
	Status   string `json:"status"`
	Basis    string `json:"basis"`
	Filename string `json:"filename,omitempty"`
	Region   string `json:"artwork_region,omitempty"`
	Release  string `json:"no_intro_key,omitempty"`
}

var doubleEscape = regexp.MustCompile(`%[0-9a-fA-F]{2}`)

// Read only the server's autoindex format. Display text may be truncated.
// Never interpret an href as a URL, filesystem path or a v3 cover.
func boxNames(b []byte, system string) (map[string]bool, error) {
	scan := bufio.NewScanner(bytes.NewReader(b))
	header := "Index of /" + system + "/Named_Boxarts/"
	for _, want := range []string{"<html>", "<head><title>" + header + "</title></head>", "<body>", `<h1>` + header + `</h1><hr><pre><a href="../">../</a>`} {
		if !scan.Scan() || scan.Text() != want {
			return nil, fmt.Errorf("wrong console or unexpected Named_Boxarts index")
		}
	}
	names := map[string]bool{}
	for scan.Scan() {
		line := scan.Text()
		if line == "</pre><hr></body>" {
			if len(names) == 0 || !scan.Scan() || scan.Text() != "</html>" || scan.Scan() || scan.Err() != nil {
				break
			}
			return names, nil
		}
		link, ok := strings.CutPrefix(line, `<a href="`)
		raw, tail, end := strings.Cut(link, `">`)
		name, err := url.PathUnescape(raw)
		if !ok || !end || !strings.Contains(tail, "</a>") || strings.Contains(tail, "<a ") || err != nil || !utf8.ValidString(name) || len(name) > 255 ||
			!strings.HasSuffix(name, ".png") || strings.HasPrefix(name, ".") || strings.ContainsAny(name, "/\\:?") ||
			strings.ContainsAny(raw, "?#<>\"") || doubleEscape.MatchString(name) || strings.IndexFunc(name, unicode.IsControl) >= 0 || names[name] || len(names) >= 50000 {
			return nil, fmt.Errorf("invalid or duplicate index row %d", len(names)+1)
		}
		names[name] = true
	}
	return nil, fmt.Errorf("incomplete Named_Boxarts index")
}

// Preserve numbers and edition words. Never compare substrings or strip
// parenthesized qualifiers from a game title.
var article = regexp.MustCompile(`, (the|an|a)( - |$)`)

func titleKey(title string) string {
	s := strings.ToLower(strings.Join(strings.Fields(title), " "))
	if match := article.FindStringSubmatchIndex(s); match != nil {
		s = s[match[2]:match[3]] + " " + s[:match[0]] + s[match[3]:]
	}
	s = strings.ReplaceAll(strings.ReplaceAll(s, "&", "and"), "°", "degrees")
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '+' || r == '$' {
			return r
		}
		return -1
	}, s)
}

func substituteReserved(original string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune("&*/:\x60<>?\\|\"", r) {
			return '_'
		}
		return r
	}, original)
}

// Without the DAT, the index has already lost the distinction between
// reserved characters and underscores. Account for both keys when checking
// for other games that could own the same filename.
func registerTitle(keys map[string][]string, owners index, id, title string, indexOnly bool) {
	primary := titleKey(title)
	if primary != "" {
		keys[id] = append(keys[id], primary)
		owners.add(primary, id)
	}
	if indexOnly {
		if alt := titleKey(substituteReserved(title)); alt != "" {
			alt = "_:" + alt
			keys[id] = append(keys[id], alt)
			owners.add(alt, id)
		}
	}
}

type candidate struct {
	name, region, key string
	unlicensed        bool
}

type pool struct {
	primary, revisions []candidate
	// Nonstandard variants alone do not establish a match. A competing
	// unlicensed edition can also make a standard title ambiguous.
	flagged, otherUnlicensed, collision bool
}

var simpleUnlicensed = regexp.MustCompile(`^(?: *\([A-Z][a-z](?:,[A-Z][a-z])*\))? *\(Unl\)$`)
var revisionOnly = regexp.MustCompile(`^ *\(Rev [0-9A-Z]+\)$`)
var secondary = regexp.MustCompile(`(?i)\((aftermarket|pirate|proto|demo|beta|sample|preview|alpha)([ .)]|$)`)

func evidence(dat *provider.Snapshot, names map[string]bool) map[string]*pool {
	byTitle := map[string]*pool{}
	// Distinct DAT records may collapse to one name under Libretro substitutions.
	filenames := map[string]*pool{}
	add := func(original, key, filename string) {
		title, region, class := provider.NoIntroName(original)
		if region == "unknown" {
			return
		}
		k := titleKey(title) + "|" + region
		if dat == nil && strings.Contains(title, "_") {
			k = "_:" + k
		}
		p := byTitle[k]
		if p == nil {
			p = &pool{}
			byTitle[k] = p
		}
		if old := filenames[filename]; old != nil {
			old.collision = true
			p.collision = true
		}
		filenames[filename] = p
		_, suffix, _ := strings.Cut(strings.TrimPrefix(original, title), ")")
		c := candidate{name: filename, region: region, key: key}
		switch {
		case class == "us-listed" || class == "worldwide" || class == "regional":
			p.primary = append(p.primary, c)
		case class == "unlicensed" && simpleUnlicensed.MatchString(suffix):
			c.unlicensed = true
			p.primary = append(p.primary, c)
		case class == "revision" && revisionOnly.MatchString(suffix):
			p.revisions = append(p.revisions, c)
		default:
			p.flagged = true
			if class == "unlicensed" && !secondary.MatchString(suffix) {
				p.otherUnlicensed = true
			}
		}
	}
	if dat != nil {
		for _, r := range dat.Releases {
			add(r.Original, r.Key, substituteReserved(r.Original)+".png")
		}
	} else {
		for name := range names {
			add(strings.TrimSuffix(name, ".png"), "", name)
		}
	}
	return byTitle
}

func matchGame(g pack.Game, keys []string, owners index, byTitle map[string]*pool, names map[string]bool) Match {
	result := Match{GameID: g.ID, Title: g.Title, Status: "unmatched", Basis: "no eligible filename"}
	regions := []string{g.ReleaseRegion}
	if g.ReleaseRegion == "unknown" || g.ReleaseRegion == "US" || g.ReleaseRegion == "world" {
		regions = []string{"US", "world"}
	}
	for _, region := range regions {
		var selected candidate
		for _, k := range keys {
			p := byTitle[k+"|"+region]
			if p == nil {
				continue
			}
			if p.flagged {
				result.Status, result.Basis = "review", "variant evidence requires review"
			}
			choices := p.primary
			if len(choices) == 0 {
				choices = p.revisions
			}
			if len(choices) == 0 {
				continue
			}
			// Count plausible identities even if one lacks an indexed image.
			if len(choices) > 1 || owners[k] != g.ID || p.otherUnlicensed || p.collision || selected.name != "" && selected != choices[0] {
				result.Status, result.Basis = "ambiguous", "multiple game or release identities"
				return result
			}
			selected = choices[0]
		}
		if selected.name == "" {
			continue
		}
		if g.OriginalLicense != nil && (*g.OriginalLicense == "unlicensed") != selected.unlicensed {
			result.Status, result.Basis = "review", "check original licensing"
			return result
		}
		if names[selected.name] {
			result.Status, result.Basis = "matched", "unique title and index filename"
			if selected.key != "" {
				result.Basis = "unique title and exact No-Intro filename"
			}
			result.Filename, result.Region, result.Release = selected.name, selected.region, selected.key
			return result
		}
	}
	return result
}

// MatchBoxart produces a private report without retrieving any images.
func MatchBoxart(packPath, indexPath, date, aliases string, dat *provider.Snapshot) (*Coverage, error) {
	m, err := pack.Read(packPath)
	if err != nil {
		return nil, err
	}
	return matchIndex(m, indexPath, date, aliases, "", dat)
}

func matchIndex(m *pack.Manifest, indexPath, date, aliases, overrides string, dat *provider.Snapshot) (*Coverage, error) {
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return nil, err
	}
	system := systems[m.Console]
	if system == "" {
		return nil, fmt.Errorf("expected single-console v2 or v3 package")
	}
	if (m.Console == "nes") != (dat != nil) {
		return nil, fmt.Errorf("supply --no-intro for NES only")
	}
	b, err := boundedInput(indexPath, 8<<20)
	if err != nil {
		return nil, err
	}
	names, err := boxNames(b, system)
	if err != nil {
		return nil, err
	}
	report := &Coverage{
		Provider: pack.LibretroProvider, Rights: "Private thumbnail identification only. Artwork belongs to its respective rightsholders. No redistribution.",
		Console: m.Console, Collection: m.Collection, Revision: m.Revision, Total: len(m.Games), Access: "offline-only",
		Index: pack.LibretroBase(m.Console), AsOf: date, Digest: fmt.Sprintf("%x", sha256.Sum256(b)), Entries: len(names)}
	if dat != nil {
		if dat.Provider != "no-intro" || dat.Validate() != nil {
			return nil, fmt.Errorf("expected No-Intro NES snapshot")
		}
		report.Rights += " Release metadata from No-Intro."
		report.DATSource, report.DATTerms = dat.Source, dat.Terms
		report.DATDate, report.DATDigest = dat.AsOf, dat.SourceSHA
	}
	keys := map[string][]string{}
	owners := index{}
	for _, g := range m.Games {
		keys[g.ID] = nil
		registerTitle(keys, owners, g.ID, g.Title, dat == nil)
	}
	if aliases != "" {
		data, err := local(aliases)
		if err != nil {
			return nil, err
		}
		report.AliasesDigest = fmt.Sprintf("%x", sha256.Sum256(data))
		err = rows(data, 3, func(row []string) error {
			if _, ok := keys[row[1]]; !ok || row[0] != m.Collection || titleKey(row[2]) == "" {
				return fmt.Errorf("unknown game or invalid alias")
			}
			registerTitle(keys, owners, row[1], row[2], dat == nil)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	manual := map[string]string{}
	if overrides != "" {
		b, err := local(overrides)
		if err != nil {
			return nil, err
		}
		if err = rows(b, 3, func(r []string) error {
			id, name := r[1], r[2]
			if _, ok := keys[id]; !ok || r[0] != m.Collection {
				return fmt.Errorf("stale collection or game ID")
			}
			if _, seen := manual[id]; seen {
				return fmt.Errorf("duplicate override")
			}
			if name != "" {
				if !names[name] {
					return fmt.Errorf("cover override absent from index")
				}
				if _, err := pack.ResolveCover(m.Console, report.Index, name); err != nil {
					return err
				}
			}
			manual[id] = name
			return nil
		}); err != nil {
			return nil, err
		}
	}
	byTitle := evidence(dat, names)
	for _, g := range m.Games {
		row := matchGame(g, keys[g.ID], owners, byTitle, names)
		if name, ok := manual[g.ID]; ok {
			row = Match{GameID: g.ID, Title: g.Title, Status: "unmatched", Basis: "curated omission"}
			if name != "" {
				_, region, _ := provider.NoIntroName(strings.TrimSuffix(name, ".png"))
				row.Status, row.Basis, row.Region, row.Filename = "matched", "curated filename", region, name
			}
		}
		if row.Status == "matched" {
			if _, err := pack.ResolveCover(m.Console, report.Index, row.Filename); err != nil {
				row = Match{GameID: g.ID, Title: g.Title, Status: "review", Basis: "unsupported box art filename"}
			}
		}
		switch row.Status {
		case "matched":
			report.Matched++
		case "ambiguous":
			report.Ambiguous++
		case "review":
			report.Review++
		case "unmatched":
			report.Unmatched++
		}
		report.Games = append(report.Games, row)
	}
	return report, nil
}

// applyIndex recomputes choices from the authenticated predecessor. A saved
// report never becomes trusted input, and unmapped games drop old providers.
func applyIndex(m *pack.Manifest, o Options, report *Report) error {
	c, err := matchIndex(m, o.LibretroIndex, o.AsOf, o.Aliases, o.Overrides, o.NoIntro)
	if err != nil {
		return err
	}
	m.BoxArt = nil
	if c.Matched > 0 {
		m.BoxArt = &pack.BoxArt{Provider: c.Provider, BaseURL: c.Index, Access: "on-demand", Rights: c.Rights, Index: &pack.ArtworkIndex{SHA256: c.Digest, AsOf: c.AsOf}}
	}
	for i, row := range c.Games {
		game := &m.Games[i]
		if row.Basis == "curated filename" || row.Basis == "curated omission" {
			report.Overridden = append(report.Overridden, row.GameID)
		}
		game.Cover = nil
		switch row.Status {
		case "matched":
			game.Cover = &row.Filename
		case "ambiguous":
			report.Ambiguous = append(report.Ambiguous, row.GameID)
		case "review":
			report.Review = append(report.Review, row.GameID)
		}
	}
	return nil
}
