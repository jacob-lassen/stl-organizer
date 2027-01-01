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
	id, err := itemID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	picture, err := api.ingest.Picture(id)
	if err != nil {
		writeError(w, err)
		return
	}
	w.Write(picture) // Go recognizes the kind of picture and sets the Content-Type
}

// itemID returns the id in an endpoint's path. No item has an id that is not a
// number.
func itemID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		return 0, ingest.ErrGone
	}
	return id, nil
}

// approve does not look at whether the page is still there (r.Context), so an
// ingest that has started also finishes when the tab is closed.
func (api inboxAPI) approve(w http.ResponseWriter, r *http.Request) {
	id, err := itemID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var kit struct {
		Name       string   `json:"name"`
		Producer   string   `json:"producer"`
		Collection string   `json:"collection"`
		Tags       []string `json:"tags"`
		LooseTags  []string `json:"looseTags"`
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
	}, kit.LooseTags)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, withPictures(approved))
}
