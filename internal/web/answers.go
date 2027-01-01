package web

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/jacob-lassen/stl-organizer/internal/domain/ingest"
	"github.com/jacob-lassen/stl-organizer/internal/domain/kits"
	"github.com/jacob-lassen/stl-organizer/internal/domain/tags"
)

var errNotJSON = errors.New("The request is not valid JSON")

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

// writeError answers with a readable message and the status that fits the error.
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, errNotJSON), errors.Is(err, tags.ErrNoName), errors.Is(err, kits.ErrNoProducerOrName),
		errors.Is(err, ingest.ErrOutsideKit):
		status = http.StatusBadRequest
	case errors.Is(err, ingest.ErrGone), errors.Is(err, kits.ErrGone):
		status = http.StatusNotFound
	case errors.Is(err, tags.ErrTagExists), errors.Is(err, tags.ErrPredefinedTag),
		errors.Is(err, kits.ErrKitExists), errors.Is(err, kits.ErrFolderExists), errors.Is(err, kits.ErrInsideKit),
		errors.Is(err, kits.ErrTagInUse), errors.Is(err, ingest.ErrChecking), errors.Is(err, ingest.ErrIngested):
		status = http.StatusConflict
	}
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
