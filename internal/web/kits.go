package web

import (
	"fmt"

	"github.com/jacob-lassen/stl-organizer/internal/domain/kits"
)

type kitDetail struct {
	ID         int64    `json:"id"`
	Name       string   `json:"name"`
	Producer   string   `json:"producer"`
	Collection string   `json:"collection"`
	Tags       []string `json:"tags"`
	Thumbnail  string   `json:"thumbnail,omitempty"`
	Pictures   []string `json:"pictures"`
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
