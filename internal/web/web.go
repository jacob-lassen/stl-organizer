// Package web has the app's HTTP endpoints.
package web

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
)

// New creates the app's folders on the drive if they are missing, and returns
// the app's endpoints. page holds the built Svelte page.
func New(drive string, page fs.FS) (http.Handler, error) {
	for _, name := range []string{"_inbox", "_ingested", "library", "_data"} {
		if err := os.MkdirAll(filepath.Join(drive, name), 0o755); err != nil {
			return nil, err
		}
	}

	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(page))
	return mux, nil
}
