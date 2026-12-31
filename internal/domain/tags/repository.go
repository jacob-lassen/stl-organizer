package tags

import (
	"errors"
	"io/fs"

	"github.com/jacob-lassen/stl-organizer/internal/adapters/disk"
)

// repository keeps the tag list in tags.json.
type repository struct {
	path string
}

func (r repository) load() (List, error) {
	var list List
	err := disk.ReadJSON(r.path, &list)
	return list, err
}

func (r repository) save(list List) error {
	return disk.WriteJSON(r.path, list)
}

// createIfMissing saves list, unless there already is a tags.json.
func (r repository) createIfMissing(list List) error {
	_, err := r.load()
	if errors.Is(err, fs.ErrNotExist) {
		return r.save(list)
	}
	return err
}
