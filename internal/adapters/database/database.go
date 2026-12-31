// Package database opens the app's SQLite database.
package database

import (
	"database/sql"
	"errors"
	"io/fs"
	"os"

	_ "modernc.org/sqlite" // lets sql.Open open SQLite files
)

// Create makes a new, empty database at path, replacing the file if it exists.
func Create(path string) (*sql.DB, error) {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	// Without synchronous, a power cut can break the file. That is fine for a
	// database that is made again at every startup, and saving is much faster.
	db, err := sql.Open("sqlite", path+"?_pragma=synchronous(off)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite refuses to save from two connections at the same time
	return db, nil
}
