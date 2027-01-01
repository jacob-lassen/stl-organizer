package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/jacob-lassen/stl-organizer/internal/domain/kits"
)

type kitsAPI struct {
	kits *kits.Service
}

type producer struct {
	Name        string   `json:"name"`
	Collections []string `json:"collections"`
}

type kit struct {
	ID         int64    `json:"id"`
	Name       string   `json:"name"`
	Producer   string   `json:"producer"`
	Collection string   `json:"collection"`
	Tags       []string `json:"tags"`
	Thumbnail  string   `json:"thumbnail,omitempty"`
}

type kitDetail struct {
	kit
	Pictures []string `json:"pictures"`
}

// kitFields are the fields of a kit that a user fills in.
type kitFields struct {
	Name       string   `json:"name"`
	Producer   string   `json:"producer"`
	Collection string   `json:"collection"`
	Tags       []string `json:"tags"`
}

func (f kitFields) toKit() kits.Kit {
	return kits.Kit{Name: f.Name, Producer: f.Producer, Collection: f.Collection, Tags: f.Tags}
}

func (api kitsAPI) list(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	found, err := api.kits.Find(query.Get("search"), query["tag"])
	if err != nil {
		writeError(w, err)
		return
	}
	result := []kit{}
	for _, k := range found {
		result = append(result, withPictures(k).kit)
	}
	writeJSON(w, http.StatusOK, result)
}

func (api kitsAPI) get(w http.ResponseWriter, r *http.Request) {
	id, err := kitID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	found, err := api.kits.Get(id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, withPictures(found))
}

func (api kitsAPI) edit(w http.ResponseWriter, r *http.Request) {
	id, err := kitID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	found, err := api.kits.Get(id)
	if err != nil {
		writeError(w, err)
		return
	}
	// Decode only replaces the fields that are in the request, so the others
	// stay as they are.
	fields := kitFields{found.Name, found.Producer, found.Collection, found.Tags}
	if err := json.NewDecoder(r.Body).Decode(&fields); err != nil {
		writeError(w, errNotJSON)
		return
	}
	edited, err := api.kits.Edit(id, fields.toKit())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, withPictures(edited))
}

func (api kitsAPI) picture(w http.ResponseWriter, r *http.Request) {
	id, err := kitID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil {
		writeError(w, kits.ErrGone)
		return
	}
	picture, err := api.kits.Picture(id, n)
	if err != nil {
		writeError(w, err)
		return
	}
	// Not http.ServeFile: it lets the browser keep the picture, and after a
	// restart the same URL can be another kit's.
	w.Write(picture)
}

func (api kitsAPI) openFolder(w http.ResponseWriter, r *http.Request) {
	id, err := kitID(r)
	if err != nil {
		writeError(w, err)
		return
	}
	if err := api.kits.OpenFolder(id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// kitID returns the id in an endpoint's path. No kit has an id that is not a
// number.
func kitID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, kits.ErrGone
	}
	return id, nil
}

func (api kitsAPI) producers(w http.ResponseWriter, r *http.Request) {
	producers, err := api.kits.Producers()
	if err != nil {
		writeError(w, err)
		return
	}
	result := []producer{}
	for _, p := range producers {
		result = append(result, producer(p))
	}
	writeJSON(w, http.StatusOK, result)
}

// withPictures returns a kit with the URLs of its pictures.
func withPictures(k kits.Kit) kitDetail {
	detail := kitDetail{
		kit:      kit{ID: k.ID, Name: k.Name, Producer: k.Producer, Collection: k.Collection, Tags: k.Tags},
		Pictures: []string{},
	}
	for n := range k.Pictures {
		detail.Pictures = append(detail.Pictures, fmt.Sprintf("/api/kits/%d/pictures/%d", k.ID, n))
	}
	if len(detail.Pictures) > 0 {
		detail.Thumbnail = detail.Pictures[0]
	}
	return detail
}
