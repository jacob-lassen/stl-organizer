package kits

import (
	"database/sql"
	"path/filepath"

	"github.com/jacob-lassen/stl-organizer/internal/adapters/disk"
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

// all returns the name, producer and collection of every kit.
func (r repository) all() ([]Kit, error) {
	rows, err := r.db.Query(`SELECT id, name, producer, collection FROM kits`)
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
