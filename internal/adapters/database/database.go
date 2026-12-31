// Package database opens the app's SQLite database.
package database

import (
	"database/sql"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite" // lets sql.Open open SQLite files
)

// Create makes a new, empty database at path, replacing the file if it exists.
func Create(path string) (*sql.DB, error) {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	// Without synchronous, a power cut can break the file. That is fine for a
	// database that is made again at every startup, and saving is much faster.
	// Without locks, it also works in a WSL folder opened from Windows, where
	// locking fails. Only the app uses the file.
	db, err := sql.Open("sqlite", fileURL(path)+"?nolock=1&_pragma=synchronous(off)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite refuses to save from two connections at the same time
	return db, nil
}

// fileURL returns path as SQLite wants it when there are options after it, such
// as file:///E:/_data/index.db.
func fileURL(path string) string {
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path // a Windows drive letter
	}
	return (&url.URL{Scheme: "file", Path: path}).String()
}
