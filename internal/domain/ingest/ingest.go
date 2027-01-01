// Package ingest handles the files dropped in the Inbox.
package ingest

import (
	"errors"
	"path/filepath"
	"slices"
	"sync"

	"github.com/jacob-lassen/stl-organizer/internal/adapters/disk"
	"github.com/jacob-lassen/stl-organizer/internal/domain/kits"
)

var ErrGone = errors.New("This Inbox item or its picture is gone")

// Item is one zip or folder waiting in the Inbox.
type Item struct {
	ID         int
	Name       string // the suggested name
	File       string // the name of the zip or folder
	HasPicture bool
	Status     Status
	IngestedAs string // the name of the kit it was ingested into, if it was
}

// Service looks at what is in the Inbox, and moves it to the library.
type Service struct {
	inbox    string
	ingested string
	kits     *kits.Service

	mutex     sync.Mutex           // requests run at the same time, but these three are used by one at a time
	seen      []string             // every file seen since the app started; an item's id is its place here
	hashes    map[string]hashedZip // the zips that are checked, by file name
	ingesting string               // the file that an ingest runs for now, or ""

	checking  sync.Mutex   // one zip is hashed at a time
	approving sync.Mutex   // one ingest runs at a time
	reading   sync.RWMutex // an item can't be moved while it is read, because Windows refuses that
}

// New uses inbox as the folder where files are dropped, and ingested as the
// folder where they go once their kit is in the library.
func New(inbox, ingested string, kits *kits.Service) *Service {
	return &Service{inbox: inbox, ingested: ingested, kits: kits, hashes: map[string]hashedZip{}}
}

// Items returns what is in the Inbox now, sorted by file name. It does not wait for
// new zips to be checked. That is done in the background, and a later call has the
// result.
func (s *Service) Items() ([]Item, error) {
	s.reading.RLock()
	defer s.reading.RUnlock()

	names, err := disk.ZipsAndFolders(s.inbox)
	if err != nil {
		return nil, err
	}
	var items []Item
	var unchecked []string
	for _, file := range names {
		status, ingestedAs, err := s.statusOf(file)
		if err != nil {
			return nil, err
		}
		if status == Checking {
			unchecked = append(unchecked, file)
		}
		items = append(items, Item{
			ID:         s.idOf(file),
			Name:       suggestName(file),
			File:       file,
			HasPicture: firstPicture(filepath.Join(s.inbox, file)) != "",
			Status:     status,
			IngestedAs: ingestedAs,
		})
	}
	s.checkInBackground(unchecked)
	return items, nil
}

// Picture returns the contents of an item's picture file.
func (s *Service) Picture(id int) ([]byte, error) {
	s.reading.RLock()
	defer s.reading.RUnlock()

	file, err := s.fileOf(id)
	if err != nil {
		return nil, err
	}
	item := filepath.Join(s.inbox, file)
	picture := firstPicture(item)
	if picture == "" {
		return nil, ErrGone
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
		return "", ErrGone
	}
	return s.seen[id], nil
}
