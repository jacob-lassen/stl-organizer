package web

import (
	"encoding/json"
	"net/http"

	"github.com/jacob-lassen/stl-organizer/internal/domain/kits"
	"github.com/jacob-lassen/stl-organizer/internal/domain/tags"
)

type tagsAPI struct {
	tags *tags.Service
	kits *kits.Service
}

type tagList struct {
	Type    []tagWithKits `json:"type"`
	Setting []tagWithKits `json:"setting"`
	Loose   []tagWithKits `json:"loose"`
}

type tagWithKits struct {
	Name string `json:"name"`
	Kits int    `json:"kits"`
}

func (api tagsAPI) list(w http.ResponseWriter, r *http.Request) {
	list, err := api.tags.List()
	if err != nil {
		writeError(w, err)
		return
	}
	kitsPerTag, err := api.kits.KitsPerTag()
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tagList{
		Type:    withKits(list.Type, kitsPerTag),
		Setting: withKits(list.Setting, kitsPerTag),
		Loose:   withKits(list.Loose, kitsPerTag),
	})
}

func (api tagsAPI) add(w http.ResponseWriter, r *http.Request) {
	var tag struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&tag); err != nil {
		writeError(w, errNotJSON)
		return
	}
	if err := api.tags.Add(tag.Name); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (api tagsAPI) remove(w http.ResponseWriter, r *http.Request) {
	if err := api.kits.RemoveTag(r.PathValue("name")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// withKits adds the number of kits to each tag.
func withKits(names []string, kitsPerTag map[string]int) []tagWithKits {
	result := []tagWithKits{}
	for _, name := range names {
		result = append(result, tagWithKits{Name: name, Kits: kitsPerTag[name]})
	}
	return result
}
