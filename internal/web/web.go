// Package web has the app's HTTP endpoints.
package web

import (
	"io/fs"
	"net/http"
	"os"
	"path/filepath"

	"github.com/jacob-lassen/stl-organizer/internal/adapters/database"
	"github.com/jacob-lassen/stl-organizer/internal/domain/ingest"
	"github.com/jacob-lassen/stl-organizer/internal/domain/kits"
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

	db, err := database.Create(filepath.Join(drive, "_data", "index.db"))
	if err != nil {
		return nil, err
	}
	kitService, err := kits.New(filepath.Join(drive, "library"), db, tagService)
	if err != nil {
		return nil, err
	}
	ingestService := ingest.New(filepath.Join(drive, "_inbox"), filepath.Join(drive, "_ingested"), kitService)

	mux := http.NewServeMux()
	tagEndpoints := tagsAPI{tagService, kitService}
	mux.HandleFunc("GET /api/tags", tagEndpoints.list)
	mux.HandleFunc("POST /api/tags", tagEndpoints.add)
	mux.HandleFunc("DELETE /api/tags/{name}", tagEndpoints.remove)
	inboxEndpoints := inboxAPI{ingestService}
	mux.HandleFunc("GET /api/inbox", inboxEndpoints.list)
	mux.HandleFunc("GET /api/inbox/match", inboxEndpoints.match)
	mux.HandleFunc("GET /api/inbox/{id}/picture", inboxEndpoints.picture)
	mux.HandleFunc("POST /api/inbox/{id}/approve", inboxEndpoints.approve)
	kitEndpoints := kitsAPI{kitService}
	mux.HandleFunc("GET /api/kits", kitEndpoints.list)
	mux.HandleFunc("GET /api/kits/{id}", kitEndpoints.get)
	mux.HandleFunc("PATCH /api/kits/{id}", kitEndpoints.edit)
	mux.HandleFunc("GET /api/kits/{id}/pictures/{n}", kitEndpoints.picture)
	mux.HandleFunc("POST /api/kits/{id}/open-folder", kitEndpoints.openFolder)
	mux.HandleFunc("GET /api/producers", kitEndpoints.producers)
	mux.Handle("GET /", http.FileServerFS(page))
	return mux, nil
}
