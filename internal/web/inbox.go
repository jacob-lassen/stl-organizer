package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/jacob-lassen/stl-organizer/internal/domain/ingest"
	"github.com/jacob-lassen/stl-organizer/internal/domain/kits"
)

type inboxAPI struct {
	ingest *ingest.Service
}

type inboxItem struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Thumbnail string `json:"thumbnail,omitempty"`
	File      string `json:"file"`
	Status    string `json:"status"`
}

func (api inboxAPI) list(w http.ResponseWriter, r *http.Request) {
	items, err := api.ingest.Items()
	if err != nil {
		writeError(w, err)
		return
	}
	result := []inboxItem{}
	for _, item := range items {
		thumbnail := ""
		if item.HasPicture {
			thumbnail = fmt.Sprintf("/api/inbox/%d/picture", item.ID)
		}
		result = append(result, inboxItem{
			ID:        item.ID,
			Name:      item.Name,
			Thumbnail: thumbnail,
			File:      item.File,
			Status:    "ready",
		})
	}
	writeJSON(w, http.StatusOK, result)
}

func (api inboxAPI) picture(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, ingest.ErrGone)
		return
	}
	picture, err := api.ingest.Picture(id)
	if err != nil {
		writeError(w, err)
		return
	}
	w.Write(picture) // Go recognizes the kind of picture and sets the Content-Type
}

// approve does not look at whether the page is still there (r.Context), so an
// ingest that has started also finishes when the tab is closed.
func (api inboxAPI) approve(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, ingest.ErrGone)
		return
	}
	var kit struct {
		Name       string   `json:"name"`
		Producer   string   `json:"producer"`
		Collection string   `json:"collection"`
		Tags       []string `json:"tags"`
	}
	if err := json.NewDecoder(r.Body).Decode(&kit); err != nil {
		writeError(w, errNotJSON)
		return
	}
	approved, err := api.ingest.Approve(id, kits.Kit{
		Name:       kit.Name,
		Producer:   kit.Producer,
		Collection: kit.Collection,
		Tags:       kit.Tags,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, withPictures(approved))
}
