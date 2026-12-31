package catalog

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/millerx/cirrusretro-builder/internal/provider"
	"github.com/millerx/cirrusretro-builder/internal/scan"
)

// Sync replaces the observed inventory and active provider set together.
// Historical rows and manual decisions survive absence and failed refreshes.
func Sync(db *sql.DB, dir string, caches []string) error {

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if len(caches) > 0 {
		if _, err = tx.Exec("UPDATE games SET active=0"); err != nil {
			return err
		}
	}
	if _, err = tx.Exec("DELETE FROM paths"); err != nil {
		return err
	}
	seen := map[[2]string]bool{}
	for _, path := range caches {
		s, err := ReadSnapshot(path)
		if err != nil {
			return err
		}
		source := [2]string{s.Provider, s.Source}
		if seen[source] {
			return fmt.Errorf("multiple snapshots for %s/%s", source[0], source[1])
		}
		seen[source] = true
		for _, g := range s.Releases {
			_, err = tx.Exec(`INSERT INTO games(provider,source,key,title,region,status,original,as_of,terms,source_sha,active)
VALUES(?,?,?,?,?,?,?,?,?,?,1) ON CONFLICT(provider,source,key) DO UPDATE SET title=excluded.title,region=excluded.region,status=excluded.status,original=excluded.original,as_of=excluded.as_of,terms=excluded.terms,source_sha=excluded.source_sha,active=1`,
				s.Provider, s.Source, g.Key, g.Title, g.Region, g.Status, g.Original, s.AsOf, s.Terms, s.SourceSHA)
			if err != nil {
				return err
			}
		}
	}
	err = scan.WalkCatalog(dir, func(r scan.Record) error {
		if r.Status != "supported" {
			return nil
		}
		var id int64
		var inventoryOnly bool
		err := tx.QueryRow("SELECT item,inventory_only FROM versions WHERE sha=?", r.SHA256).Scan(&id, &inventoryOnly)
		if err == sql.ErrNoRows {
			res, err := tx.Exec("INSERT INTO items(current_sha) VALUES(?)", r.SHA256)
			if err != nil {
				return err
			}
			id, err = res.LastInsertId()
			if err != nil {
				return err
			}
			_, err = tx.Exec(`INSERT INTO versions(sha,item,format,tracks,game_tag,track_tag,inventory_only)
VALUES(?,?,?,?,?,?,?)`, r.SHA256, id, r.Format, r.Tracks, r.Tags["game"], r.Tags["track"], r.InventoryOnly)
			if err != nil {
				return err
			}
		} else if err != nil {
			return err
		} else if inventoryOnly != r.InventoryOnly {
			if _, err := tx.Exec("UPDATE versions SET inventory_only=? WHERE sha=?", r.InventoryOnly, r.SHA256); err != nil {
				return err
			}
		}
		_, err = tx.Exec("INSERT INTO paths VALUES(?,?)", r.Path, r.SHA256)
		return err
	})
	if err != nil {
		return err
	}
	return tx.Commit()
}

// ReadSnapshot verifies the content-addressed provider cache without opening a database.
func ReadSnapshot(path string) (*provider.Snapshot, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return nil, err
	}
	const limit = 256 << 20
	if !st.Mode().IsRegular() || st.Size() > limit {
		return nil, fmt.Errorf("invalid snapshot size or type")
	}
	h := sha256.New()
	lr := &io.LimitedReader{R: f, N: limit + 1}
	dec := json.NewDecoder(io.TeeReader(lr, h))
	dec.DisallowUnknownFields()
	var s provider.Snapshot
	if err = dec.Decode(&s); err != nil {
		return nil, err
	}
	if err = dec.Decode(new(any)); err != io.EOF || lr.N == 0 {
		return nil, fmt.Errorf("trailing or oversized snapshot")
	}
	if filepath.Base(path) != fmt.Sprintf("%x.json", h.Sum(nil)) {
		return nil, fmt.Errorf("snapshot content address does not match filename")
	}
	if err = s.Validate(); err != nil {
		return nil, err
	}
	return &s, nil
}
