// Package acquire retrieves explicitly approved, checksum-pinned NES music.
package acquire

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"
)

const (
	maxConfig   = 256 << 10
	maxAssets   = 64
	maxMembers  = 256
	maxAsset    = 32 << 20
	maxExpanded = 64 << 20
	maxTransfer = 128 << 20
	maxOutput   = 256 << 20
)

type Config struct {
	Version int     `json:"version"`
	Source  string  `json:"source"`
	Assets  []Asset `json:"assets"`
}

type Asset struct {
	URL         string   `json:"url"`
	SHA256      string   `json:"sha256"`
	Name        string   `json:"name,omitempty"`
	Members     []string `json:"members,omitempty"`
	Attribution string   `json:"attribution"`
	UsageBasis  string   `json:"usage_basis"`
	RightsURL   string   `json:"rights_url"`
	AccessBasis string   `json:"access_basis"`
	AccessURL   string   `json:"access_url"`
	VerifiedOn  string   `json:"verified_on"`
}

var slug = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
var hexDigest = regexp.MustCompile(`^[a-f0-9]{64}$`)

func ReadConfig(name string) (Config, error) {
	f, err := os.Open(name)
	if err != nil {
		return Config{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return Config{}, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxConfig {
		return Config{}, fmt.Errorf("expected a regular acquisition configuration up to 256 KiB")
	}
	limited := &io.LimitedReader{R: f, N: maxConfig + 1}
	dec := json.NewDecoder(limited)
	dec.DisallowUnknownFields()
	var c Config
	if err := dec.Decode(&c); err != nil {
		return Config{}, err
	}
	if err := dec.Decode(new(any)); err != io.EOF || limited.N == 0 {
		return Config{}, fmt.Errorf("trailing or oversized acquisition configuration")
	}
	return c, c.validate()
}

func httpsURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && len(s) <= 2048 && u.Scheme == "https" && u.Hostname() != "" &&
		u.User == nil && u.Fragment == "" && u.Opaque == ""
}

func statement(s string) bool {
	return strings.TrimSpace(s) != "" && len(s) <= 2048 && strings.IndexFunc(s, unicode.IsControl) == -1
}

func (c Config) validate() error {
	if c.Version != 1 || !slug.MatchString(c.Source) || portablePath(c.Source) != nil ||
		len(c.Assets) == 0 || len(c.Assets) > maxAssets {
		return fmt.Errorf("expected acquisition version 1, a portable source name and 1 to %d assets", maxAssets)
	}
	seen := map[string]bool{}
	for i, a := range c.Assets {
		if !httpsURL(a.URL) || !httpsURL(a.RightsURL) || !httpsURL(a.AccessURL) ||
			!statement(a.Attribution) || !statement(a.UsageBasis) || !statement(a.AccessBasis) ||
			!hexDigest.MatchString(a.SHA256) || seen[a.SHA256] {
			return fmt.Errorf("asset %d needs a unique SHA-256, HTTPS URLs, attribution, usage basis and access basis", i+1)
		}
		seen[a.SHA256] = true
		if _, err := time.Parse(time.DateOnly, a.VerifiedOn); err != nil {
			return fmt.Errorf("asset %d needs a verification date in YYYY-MM-DD format", i+1)
		}
		if a.Name != "" && len(a.Members) == 0 {
			if path.Base(a.Name) != a.Name || !musicPath(a.Name) {
				return fmt.Errorf("asset %d needs a portable NSF or NSFe filename", i+1)
			}
			continue
		}
		if a.Name != "" || len(a.Members) == 0 || len(a.Members) > maxMembers {
			return fmt.Errorf("asset %d needs a direct filename or 1 to %d selected ZIP members", i+1, maxMembers)
		}
		members := map[string]bool{}
		for _, name := range a.Members {
			key := strings.ToLower(name)
			if !musicPath(name) || members[key] {
				return fmt.Errorf("asset %d has an unsafe, non-music or repeated member %q", i+1, name)
			}
			members[key] = true
		}
	}
	return nil
}

func musicPath(name string) bool {
	ext := strings.ToLower(path.Ext(name))
	return (ext == ".nsf" || ext == ".nsfe") && portablePath(name) == nil
}

func portablePath(name string) error {
	if !fs.ValidPath(name) || name == "." || len(name) > 240 || strings.Count(name, "/") >= 16 {
		return fmt.Errorf("unsafe path %q", name)
	}
	for _, part := range strings.Split(name, "/") {
		if len(part) > 120 || strings.TrimSpace(part) != part || strings.HasSuffix(part, ".") ||
			strings.IndexFunc(part, func(r rune) bool {
				return r < 32 || r > 126 || strings.ContainsRune(`\:*?"<>|`, r)
			}) >= 0 {
			return fmt.Errorf("unsafe path %q", name)
		}
	}
	// Localize also bans Windows device filenames on Windows. Enforce them
	// everywhere so the same configuration works on each supported OS.
	for _, part := range strings.Split(name, "/") {
		base, _, _ := strings.Cut(strings.ToUpper(part), ".")
		base = strings.TrimRight(base, " ")
		if strings.Contains("|CON|PRN|AUX|NUL|CONIN$|CONOUT$|", "|"+base+"|") ||
			(len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) &&
				base[3] >= '0' && base[3] <= '9') {
			return fmt.Errorf("reserved path %q", name)
		}
	}
	_, err := filepath.Localize(name)
	return err
}
