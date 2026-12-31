// Package ingest handles the files dropped in the Inbox.
package ingest

import (
	"errors"
	"path/filepath"
	"slices"
	"sync"

	"github.com/jacob-lassen/stl-organizer/internal/adapters/disk"
)

var ErrNoPicture = errors.New("This Inbox item or its picture is gone")

// Item is one zip or folder waiting in the Inbox.
type Item struct {
	ID         int
	Name       string // the suggested name
	File       string // the name of the zip or folder
	HasPicture bool
}

// Service looks at what is in the Inbox.
type Service struct {
	inbox string

	mutex sync.Mutex // requests run at the same time, but seen is used by one at a time
	seen  []string   // every file seen since the app started; an item's id is its place here
}

// New uses inbox as the folder where files are dropped.
func New(inbox string) *Service {
	return &Service{inbox: inbox}
}

// Items returns what is in the Inbox now, sorted by file name.
func (s *Service) Items() ([]Item, error) {
	names, err := disk.ZipsAndFolders(s.inbox)
	if err != nil {
		return nil, err
	}
	var items []Item
	for _, file := range names {
		items = append(items, Item{
			ID:         s.idOf(file),
			Name:       suggestName(file),
			File:       file,
			HasPicture: firstPicture(filepath.Join(s.inbox, file)) != "",
		})
	}
	return items, nil
}

// Picture returns the contents of an item's picture file.
func (s *Service) Picture(id int) ([]byte, error) {
	file, err := s.fileOf(id)
	if err != nil {
		return nil, err
	}
	item := filepath.Join(s.inbox, file)
	picture := firstPicture(item)
	if picture == "" {
		return nil, ErrNoPicture
	}
	return disk.ReadFile(item, picture)
}

// idOf gives a file the same id every time, so the page can ask for the list
// again and still know which item is which.
func (s *Service) idOf(file string) int {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if id := slices.Index(s.seen, file); id >= 0 {
		return id
	}
	s.seen = append(s.seen, file)
	return len(s.seen) - 1
}

func (s *Service) fileOf(id int) (string, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if id < 0 || id >= len(s.seen) {
		return "", ErrNoPicture
	}
	return s.seen[id], nil
}
