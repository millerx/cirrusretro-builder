// Package catalog owns the private, transactional SQLite working catalog.
package catalog

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ncruces/go-sqlite3"
	"github.com/ncruces/go-sqlite3/driver"
)

const appID = 0x43525242

const schemaV1 = `
CREATE TABLE games (
 id INTEGER PRIMARY KEY AUTOINCREMENT, provider TEXT NOT NULL, source TEXT NOT NULL,
 key TEXT NOT NULL, title TEXT NOT NULL, region TEXT NOT NULL, status TEXT NOT NULL,
 original TEXT NOT NULL, as_of TEXT NOT NULL, terms TEXT NOT NULL, source_sha TEXT NOT NULL,
 active INTEGER NOT NULL, UNIQUE(provider,source,key)
);
CREATE TABLE items (
 id INTEGER PRIMARY KEY AUTOINCREMENT, current_sha TEXT NOT NULL, manual INTEGER REFERENCES games(id),
 omitted INTEGER NOT NULL DEFAULT 0, region TEXT NOT NULL DEFAULT 'unknown',
 credit TEXT NOT NULL DEFAULT '', rights TEXT NOT NULL DEFAULT ''
);
CREATE TABLE versions (
 sha TEXT PRIMARY KEY, item INTEGER NOT NULL REFERENCES items(id), format TEXT NOT NULL,
 tracks INTEGER NOT NULL, game_tag TEXT NOT NULL, track_tag TEXT NOT NULL
);
CREATE TABLE paths (path TEXT PRIMARY KEY, sha TEXT NOT NULL REFERENCES versions(sha));
CREATE INDEX paths_sha ON paths(sha,path);
CREATE TABLE labels (item INTEGER NOT NULL REFERENCES items(id), idx INTEGER NOT NULL,
 title TEXT NOT NULL, PRIMARY KEY(item,idx));
PRAGMA application_id=1129468482;
PRAGMA user_version=1;
`

const migrateToV2 = `
ALTER TABLE versions ADD COLUMN inventory_only INTEGER NOT NULL DEFAULT 0 CHECK(inventory_only IN (0,1));
PRAGMA user_version=2;
`

func Open(path string, create bool) (*sql.DB, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if create {
		f, err := os.OpenFile(abs, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
		if err == nil {
			if err = f.Close(); err != nil {
				return nil, err
			}
		} else if !os.IsExist(err) {
			return nil, err
		}
	}
	st, err := os.Lstat(abs)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, fmt.Errorf("expected regular catalog file")
	}
	db, err := driver.Open(abs, func(conn *sqlite3.Conn) error { return conn.Exec("PRAGMA foreign_keys=ON; PRAGMA trusted_schema=OFF") })
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err = initialize(db, create); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func initialize(db *sql.DB, create bool) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id, version int
	if err = tx.QueryRow("PRAGMA application_id").Scan(&id); err != nil {
		return err
	}
	if err = tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if id == 0 && version == 0 && create {
		var count int
		if err = tx.QueryRow("SELECT count(*) FROM sqlite_schema").Scan(&count); err != nil {
			return err
		}
		if count != 0 {
			return fmt.Errorf("existing database is not a Builder catalog")
		}
		if _, err = tx.Exec(schemaV1); err != nil {
			return err
		}
		id, version = appID, 1
	}
	if id != appID || (version != 1 && version != 2) {
		return fmt.Errorf("unsupported working catalog (application %x, version %d)", id, version)
	}
	if version == 1 {
		if _, err = tx.Exec(migrateToV2); err != nil {
			return err
		}
	}
	return tx.Commit()
}
