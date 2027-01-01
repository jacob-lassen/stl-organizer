package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/jacob-lassen/stl-organizer/internal/domain/ingest"
)

type inboxAPI struct {
	ingest *ingest.Service
}

type inboxItem struct {
	ID         int           `json:"id"`
	Name       string        `json:"name"`
	Thumbnail  string        `json:"thumbnail,omitempty"`
	File       string        `json:"file"`
	Status     ingest.Status `json:"status"`
	IngestedAs string        `json:"ingestedAs,omitempty"`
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
			ID:         item.ID,
			Name:       item.Name,
			Thumbnail:  thumbnail,
			File:       item.File,
			Status:     item.Status,
			IngestedAs: item.IngestedAs,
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

func (api inboxAPI) match(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	fields := kitFields{Name: query.Get("name"), Producer: query.Get("producer"), Collection: query.Get("collection")}
	found, err := api.ingest.Match(fields.toKit())
	if err != nil {
		writeError(w, err)
		return
	}
	var result struct {
		Kit *kit `json:"kit"`
	}
	if found != nil {
		detail := withPictures(*found)
		result.Kit = &detail.kit
	}
	writeJSON(w, http.StatusOK, result)
}

// approve does not look at whether the page is still there (r.Context), so an
// ingest that has started also finishes when the tab is closed.
func (api inboxAPI) approve(w http.ResponseWriter, r *http.Request) {
	id, err := itemID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	var fields kitFields
	if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
		writeError(w, errNotJSON)
		return
	}
	approved, isNew, err := api.ingest.Approve(id, fields.toKit())
	if err != nil {
		writeError(w, err)
		return
	}
	status := http.StatusOK
	if isNew {
		status = http.StatusCreated
	}
	writeJSON(w, status, withPictures(approved))
}
