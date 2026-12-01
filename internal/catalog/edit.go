package catalog

import (
	"database/sql"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

var regionCode = regexp.MustCompile(`^(?:[A-Z]{2}|world|unknown)$`)

func textOK(s string) bool {
	return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= 256 && utf8.ValidString(s)
}

func changed(r sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := r.RowsAffected()
	if err == nil && n != 1 {
		return fmt.Errorf("unknown item or ineligible selection")
	}
	return err
}

func Choose(db *sql.DB, item, game int64) error {
	return changed(db.Exec(`UPDATE items SET manual=?,omitted=0 WHERE id=? AND EXISTS
(SELECT 1 FROM versions v WHERE v.item=items.id AND v.sha=items.current_sha AND v.format IN ('nsf','nsfe')) AND EXISTS
(SELECT 1 FROM games WHERE id=? AND active=1)`, game, item, game))
}
func SetOmitted(db *sql.DB, item int64, omit bool) error {
	return changed(db.Exec("UPDATE items SET omitted=?,manual=NULL WHERE id=? AND current_sha<>''", omit, item))
}
func Credit(db *sql.DB, item int64, region, source, rights string) error {
	if !regionCode.MatchString(region) || !textOK(source) || !textOK(rights) {
		return fmt.Errorf("invalid source region, attribution or rights")
	}
	return changed(db.Exec("UPDATE items SET region=?,credit=?,rights=? WHERE id=? AND current_sha<>''", region, source, rights, item))
}
func Label(db *sql.DB, item int64, idx int, title string) error {
	if !textOK(title) {
		return fmt.Errorf("invalid track title")
	}
	return changed(db.Exec(`INSERT INTO labels(item,idx,title)
SELECT i.id,?,? FROM items i JOIN versions v ON i.current_sha=v.sha AND i.id=v.item
WHERE i.id=? AND ? BETWEEN 1 AND v.tracks
ON CONFLICT(item,idx) DO UPDATE SET title=excluded.title`, idx, title, item, idx))
}

// Revise transfers a newly seen, uncurated version to an absent item's lineage.
// The retired item's ID is never reused. Historical hashes cannot reactivate
// a superseded version even if the old bytes return on a later scan.
func Revise(db *sql.DB, oldID, newID int64) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var sha string
	err = tx.QueryRow(`SELECT n.current_sha FROM items n JOIN versions nv ON nv.item=n.id AND nv.sha=n.current_sha,
 items o JOIN versions ov ON ov.item=o.id AND ov.sha=o.current_sha
 WHERE o.id=? AND n.id=? AND n.id<>o.id AND nv.format=ov.format AND nv.tracks=ov.tracks AND nv.inventory_only=ov.inventory_only
 AND n.manual IS NULL AND n.omitted=0 AND n.credit='' AND NOT EXISTS(SELECT 1 FROM labels WHERE item=n.id)
 AND (SELECT count(*) FROM versions WHERE item=n.id)=1
 AND EXISTS(SELECT 1 FROM paths WHERE sha=n.current_sha)
 AND NOT EXISTS(SELECT 1 FROM paths WHERE sha=o.current_sha)`, oldID, newID).Scan(&sha)
	if err == sql.ErrNoRows {
		return fmt.Errorf("revision requires absent old and present uncurated new items with equal format, track count and v1 eligibility")
	}
	if err != nil {
		return err
	}
	if _, err = tx.Exec("UPDATE versions SET item=? WHERE sha=?", oldID, sha); err != nil {
		return err
	}
	if _, err = tx.Exec("UPDATE items SET current_sha='' WHERE id=?", newID); err != nil {
		return err
	}
	if _, err = tx.Exec("UPDATE items SET current_sha=? WHERE id=?", sha, oldID); err != nil {
		return err
	}
	return tx.Commit()
}
