package kits

import (
	"database/sql"
	"fmt"
	"path/filepath"

	"github.com/jacob-lassen/stl-organizer/internal/adapters/disk"
	"github.com/jacob-lassen/stl-organizer/internal/domain/tags"
)

// repository keeps each kit in a kit.json in its folder, and in a database to
// find it by.
type repository struct {
	db *sql.DB
}

func (r repository) createTables() error {
	_, err := r.db.Exec(`
		CREATE TABLE kits (
			id         INTEGER PRIMARY KEY,
			name       TEXT NOT NULL,
			producer   TEXT NOT NULL,
			collection TEXT NOT NULL
		);
		CREATE TABLE kit_tags (
			kit_id INTEGER NOT NULL REFERENCES kits (id),
			tag    TEXT NOT NULL
		);
	`)
	return err
}

// readFiles returns the kit in every kit.json in the library.
func (r repository) readFiles(library string) ([]*Kit, error) {
	paths, err := disk.FindFiles(library, "kit.json")
	if err != nil {
		return nil, err
	}
	var kits []*Kit
	for _, path := range paths {
		var kit Kit
		err := disk.ReadJSON(path, &kit)
		if err == nil {
			err = kit.checkRequired()
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		kit.Tags = tags.CleanAll(kit.Tags)
		kits = append(kits, &kit)
	}
	return kits, nil
}

// writeFiles fills a new kit's folder. If it fails, everything it wrote is
// deleted again.
func (r repository) writeFiles(kit Kit, folder, zipOrFolder string, files map[string]string) error {
	targets := map[string]string{}
	for file, pathInKit := range files {
		targets[file] = filepath.Join(folder, pathInKit)
	}
	var newFiles disk.NewFiles
	err := newFiles.Copy(zipOrFolder, targets)
	if err == nil {
		err = newFiles.WriteJSON(filepath.Join(folder, "kit.json"), kit)
	}
	if err != nil {
		newFiles.Delete()
	}
	return err
}

// add puts kits in the database and gives them their id.
func (r repository) add(kits ...*Kit) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() // does nothing after a commit

	for _, kit := range kits {
		result, err := tx.Exec(`INSERT INTO kits (name, producer, collection) VALUES (?, ?, ?)`,
			kit.Name, kit.Producer, kit.Collection)
		if err != nil {
			return err
		}
		if kit.ID, err = result.LastInsertId(); err != nil {
			return err
		}
		for _, tag := range kit.Tags {
			if _, err := tx.Exec(`INSERT INTO kit_tags (kit_id, tag) VALUES (?, ?)`, kit.ID, tag); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

// all returns the name, producer and collection of every kit, sorted by
// producer and collection.
func (r repository) all() ([]Kit, error) {
	rows, err := r.db.Query(`
		SELECT id, name, producer, collection FROM kits
		ORDER BY producer COLLATE NOCASE, collection COLLATE NOCASE, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var kits []Kit
	for rows.Next() {
		var kit Kit
		if err := rows.Scan(&kit.ID, &kit.Name, &kit.Producer, &kit.Collection); err != nil {
			return nil, err
		}
		kits = append(kits, kit)
	}
	return kits, rows.Err()
}

func (r repository) kitsPerTag() (map[string]int, error) {
	rows, err := r.db.Query(`SELECT tag, count(*) FROM kit_tags GROUP BY tag`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	kitsPerTag := map[string]int{}
	for rows.Next() {
		var tag string
		var count int
		if err := rows.Scan(&tag, &count); err != nil {
			return nil, err
		}
		kitsPerTag[tag] = count
	}
	return kitsPerTag, rows.Err()
}
