// Package provider imports deliberately selected local metadata snapshots.
package provider

import (
	"bytes"
	"crypto/sha256"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const maxInput = 32 << 20
const maxRecords = 50000

type Release struct {
	Key      string `json:"key"`
	Title    string `json:"title"`
	Region   string `json:"region"`
	Status   string `json:"status"`
	Original string `json:"original"`
}
type Snapshot struct {
	Version   int       `json:"version"`
	Provider  string    `json:"provider"`
	Platform  string    `json:"platform"`
	AsOf      string    `json:"as_of"`
	Source    string    `json:"source"`
	Terms     string    `json:"terms"`
	SourceSHA string    `json:"source_sha256"`
	Releases  []Release `json:"releases"`
}

var region = regexp.MustCompile(`^([A-Z]{2}|unknown|world)$`)
var digest = regexp.MustCompile(`^[a-f0-9]{64}$`)

func label(s string) bool {
	return strings.TrimSpace(s) != "" && utf8.ValidString(s) && utf8.RuneCountInString(s) <= 256
}

func (s Snapshot) Validate() error {
	if s.Version != 1 || s.Platform != "NES" || (s.Provider != "no-intro" && s.Provider != "curator") || !label(s.Source) || !label(s.Terms) || !digest.MatchString(s.SourceSHA) {
		return fmt.Errorf("invalid snapshot provenance")
	}
	if _, err := time.Parse(time.DateOnly, s.AsOf); err != nil {
		return err
	}
	if len(s.Releases) == 0 || len(s.Releases) > maxRecords {
		return fmt.Errorf("expected 1 to %d release records", maxRecords)
	}
	seen := map[string]bool{}
	for i, r := range s.Releases {
		if !label(r.Key) || seen[r.Key] || !label(r.Title) || !label(r.Original) || !region.MatchString(r.Region) || !slices.Contains([]string{"retail", "candidate", "excluded"}, r.Status) {
			return fmt.Errorf("invalid or duplicate release at row %d", i+1)
		}
		seen[r.Key] = true
	}
	return nil
}

func Import(kind, input, date, source, terms string) (*Snapshot, error) {
	f, err := os.Open(input)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() || st.Size() > maxInput {
		return nil, fmt.Errorf("expected regular metadata file up to 32 MiB")
	}
	b, err := io.ReadAll(io.LimitReader(f, maxInput+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxInput || !utf8.Valid(b) {
		return nil, fmt.Errorf("metadata exceeds 32 MiB or contains invalid UTF-8")
	}
	s := Snapshot{Version: 1, Provider: kind, Platform: "NES", AsOf: date, Source: source, Terms: terms, SourceSHA: fmt.Sprintf("%x", sha256.Sum256(b))}
	// Keep the digest over the original bytes, including an optional UTF-8 BOM.
	b = bytes.TrimPrefix(b, []byte("\ufeff"))
	switch kind {
	case "no-intro":
		s.Source = "No-Intro DAT-o-MATIC"
		s.Terms = "https://datomatic.no-intro.org/terms.html"
		s.Releases, err = readDAT(b)
	case "curator":
		s.Releases, err = readCSV(b)
	default:
		return nil, fmt.Errorf("unknown provider %q", kind)
	}
	if err != nil {
		return nil, err
	}
	if err = s.Validate(); err != nil {
		return nil, err
	}
	slices.SortFunc(s.Releases, func(a, b Release) int { return strings.Compare(a.Key, b.Key) })
	return &s, nil
}

func readCSV(b []byte) ([]Release, error) {
	r := csv.NewReader(bytes.NewReader(b))
	want := []string{"key", "title", "region", "status"}
	header, err := r.Read()
	if err != nil || !slices.Equal(header, want) {
		return nil, fmt.Errorf("expected CSV header %s", strings.Join(want, ","))
	}
	var out []Release
	for {
		row, err := r.Read()
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		if len(out) >= maxRecords {
			return nil, fmt.Errorf("too many release records")
		}
		out = append(out, Release{Key: row[0], Title: row[1], Region: row[2], Status: row[3], Original: row[1]})
	}
}

// Cache publishes a complete snapshot at its content address. Concurrent
// importers of the same snapshot can safely share an existing identical file.
func Cache(dir string, s *Snapshot) (string, error) {
	if err := s.Validate(); err != nil {
		return "", err
	}
	b, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	b = append(b, '\n')
	if err = os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	path := filepath.Join(dir, fmt.Sprintf("%x.json", sha256.Sum256(b)))
	f, err := os.CreateTemp(dir, ".snapshot-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(b)
	closeErr := f.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	if err = os.Link(f.Name(), path); os.IsExist(err) {
		existing, err := os.Open(path)
		if err != nil {
			return "", err
		}
		defer existing.Close()
		data, err := io.ReadAll(io.LimitReader(existing, int64(len(b))+1))
		if err != nil {
			return "", err
		}
		if !bytes.Equal(b, data) {
			return "", fmt.Errorf("existing cache content differs")
		}
		return path, nil
	}
	if err != nil {
		return "", err
	}
	return path, nil
}

var group = regexp.MustCompile(`\(([^()]*)\)`)
var languageGroup = regexp.MustCompile(`^\([A-Z][a-z](-([A-Z]{2}|[A-Z][a-z]{3}))?(, ?[A-Z][a-z](-([A-Z]{2}|[A-Z][a-z]{3}))?)*\)$`)
var revisionGroup = regexp.MustCompile(`\((rev(ision)?[ .][^()]*|v[0-9]+(\.[0-9]+)*[a-z]?)\)`)
var prereleaseGroup = regexp.MustCompile(`\((proto(type)?|beta|alpha|sample|demo|preview)([ .][^()]*)?\)`)

var datTerritories = map[string]string{
	"Argentina": "AR", "Asia": "unknown", "Australia": "AU", "Brazil": "BR",
	"Canada": "CA", "China": "CN", "Europe": "unknown", "France": "FR",
	"Germany": "DE", "Hong Kong": "HK", "India": "IN", "Italy": "IT",
	"Japan": "JP", "Korea": "KR", "Mexico": "MX", "Netherlands": "NL",
	"Russia": "RU", "Scandinavia": "unknown", "Spain": "ES", "Sweden": "SE",
	"Taiwan": "TW", "United Kingdom": "GB", "Unknown": "unknown",
	"USA": "US", "World": "world",
}

// ClassifyNoIntro describes naming evidence. A DAT entry cannot by itself
// confirm a title's US commercial distribution or a soundtrack's origin.
func ClassifyNoIntro(name string) string {
	_, _, class := NoIntroName(name)
	return class
}

// NoIntroName parses a title, territory and variant from a No-Intro release label.
func NoIntroName(name string) (title, territory, class string) {
	for _, m := range group.FindAllStringSubmatchIndex(name, -1) {
		parts := strings.Split(name[m[2]:m[3]], ",")
		region, valid := "unknown", true
		us, world := false, false
		for _, part := range parts {
			code, ok := datTerritories[strings.TrimSpace(part)]
			if !ok {
				valid = false
				break
			}
			us = us || code == "US"
			world = world || code == "world"
			if len(parts) == 1 {
				region = code
			}
		}
		if !valid {
			continue
		}
		class = "regional"
		switch {
		case us:
			region, class = "US", "us-listed"
		case world:
			region, class = "world", "worldwide"
		case region == "unknown" && len(parts) == 1 && strings.TrimSpace(parts[0]) == "Unknown":
			class = "unknown-territory"
		}
		title = strings.TrimSpace(name[:m[0]])
		if title == "" {
			continue
		}
		return title, region, noIntroVariant(strings.TrimSpace(name[m[1]:]), class, name)
	}
	return name, "unknown", noIntroVariant("", "unknown-territory", name)
}

func noIntroVariant(suffix, base, original string) string {
	flags := strings.ToLower(suffix)
	lower := strings.ToLower(original)
	switch {
	case strings.Contains(flags, "(unl)") || strings.Contains(flags, "(unlicensed)") ||
		strings.Contains(flags, "(pirate)") || strings.Contains(flags, "(aftermarket)") ||
		strings.Contains(lower, "(homebrew)"):
		return "unlicensed"
	case prereleaseGroup.MatchString(flags):
		return "prerelease"
	case revisionGroup.MatchString(flags):
		return "revision"
	case strings.HasPrefix(lower, "[bios]") || (suffix != "" && !languageGroup.MatchString(suffix)):
		return "other-variant"
	default:
		return base
	}
}

func datRelease(name, id string) Release {
	title, region, class := NoIntroName(name)
	status := "excluded"
	if slices.Contains([]string{"us-listed", "worldwide", "regional"}, class) {
		status = "candidate"
	}
	if id == "" {
		id = name
	}
	return Release{Key: id, Title: title, Region: region, Status: status, Original: name}
}

// Stream over ROM metadata without decoding binary data or resolving DTDs.
func readDAT(b []byte) ([]Release, error) {
	d := xml.NewDecoder(bytes.NewReader(b))
	var out []Release
	var depth int
	var rootSeen, nes bool
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			if depth == 1 {
				if rootSeen || t.Name.Local != "datafile" {
					return nil, fmt.Errorf("expected one datafile root")
				}
				rootSeen = true
			}
			if depth != 2 {
				continue
			}
			switch t.Name.Local {
			case "header":
				var h struct {
					Name string `xml:"name"`
				}
				if err := d.DecodeElement(&h, &t); err != nil {
					return nil, err
				}
				depth--
				if !slices.Contains([]string{"Nintendo - Nintendo Entertainment System", "Nintendo - Nintendo Entertainment System (Headered)", "Nintendo - Nintendo Entertainment System (Headerless)"}, h.Name) {
					return nil, fmt.Errorf("expected Nintendo Entertainment System DAT header")
				}
				nes = true
			case "game", "machine":
				var name, id string
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "name":
						name = a.Value
					case "id":
						id = a.Value
					}
				}
				if !label(name) {
					return nil, fmt.Errorf("invalid DAT release name")
				}
				if len(out) >= maxRecords {
					return nil, fmt.Errorf("too many release records")
				}
				out = append(out, datRelease(name, id))
				if err := d.Skip(); err != nil {
					return nil, err
				}
				depth--
			}
		case xml.EndElement:
			depth--
		case xml.CharData:
			if depth == 0 && len(bytes.TrimSpace(t)) > 0 {
				return nil, fmt.Errorf("text outside datafile")
			}
		}
	}
	if !nes {
		return nil, fmt.Errorf("missing NES DAT header")
	}
	return out, nil
}
