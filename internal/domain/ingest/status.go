package ingest

import (
	"errors"
	"path/filepath"

	"github.com/jacob-lassen/stl-organizer/internal/adapters/disk"
)

var ErrIngested = errors.New("is already ingested as")

// Status tells whether an item can be approved.
type Status string

const (
	Ready    Status = "ready"
	Ingested Status = "ingested" // a kit in the library has the files of this exact zip
)

// statusOf returns an item's status, and the name of the kit if it is Ingested.
func (s *Service) statusOf(file string) (status Status, ingestedAs string, err error) {
	item := filepath.Join(s.inbox, file)
	if disk.IsFolder(item) {
		return Ready, "", nil
	}
	hash, err := disk.Hash(item)
	if err != nil {
		return "", "", err
	}
	kit, err := s.kits.IngestedAs(hash)
	if err != nil {
		return "", "", err
	}
	if kit == nil {
		return Ready, "", nil
	}
	return Ingested, kit.Name, nil
}
