// Package web has the app's HTTP endpoints.
package web

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"

	"github.com/jacob-lassen/stl-organizer/internal/domain/ingest"
	"github.com/jacob-lassen/stl-organizer/internal/domain/tags"
)

// New creates the app's folders on the drive if they are missing, and returns
// the app's endpoints. page holds the built Svelte page.
func New(drive string, page fs.FS) (http.Handler, error) {
	for _, name := range []string{"_inbox", "_ingested", "library", "_data"} {
		if err := os.MkdirAll(filepath.Join(drive, name), 0o755); err != nil {
			return nil, err
		}
	}

	tagService, err := tags.New(filepath.Join(drive, "_data", "tags.json"))
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	tagEndpoints := tagsAPI{tagService}
	mux.HandleFunc("GET /api/tags", tagEndpoints.list)
	mux.HandleFunc("POST /api/tags", tagEndpoints.add)
	mux.HandleFunc("DELETE /api/tags/{name}", tagEndpoints.remove)
	inboxEndpoints := inboxAPI{ingest.New(filepath.Join(drive, "_inbox"))}
	mux.HandleFunc("GET /api/inbox", inboxEndpoints.list)
	mux.HandleFunc("GET /api/inbox/{id}/picture", inboxEndpoints.picture)
	mux.Handle("GET /", http.FileServerFS(page))
	return mux, nil
}
