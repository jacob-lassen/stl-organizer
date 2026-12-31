package web

import (
	"fmt"
	"net/http"

	"github.com/jacob-lassen/stl-organizer/internal/domain/kits"
)

type kitsAPI struct {
	kits *kits.Service
}

type producer struct {
	Name        string   `json:"name"`
	Collections []string `json:"collections"`
}

type kitDetail struct {
	ID         int64    `json:"id"`
	Name       string   `json:"name"`
	Producer   string   `json:"producer"`
	Collection string   `json:"collection"`
	Tags       []string `json:"tags"`
	Thumbnail  string   `json:"thumbnail,omitempty"`
	Pictures   []string `json:"pictures"`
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

func withPictures(kit kits.Kit) kitDetail {
	detail := kitDetail{
		ID:         kit.ID,
		Name:       kit.Name,
		Producer:   kit.Producer,
		Collection: kit.Collection,
		Tags:       kit.Tags,
		Pictures:   []string{},
	}
	for n := range kit.Pictures {
		detail.Pictures = append(detail.Pictures, fmt.Sprintf("/api/kits/%d/pictures/%d", kit.ID, n))
	}
	if kit.Thumbnail != "" {
		detail.Thumbnail = detail.Pictures[0]
	}
	return detail
}
