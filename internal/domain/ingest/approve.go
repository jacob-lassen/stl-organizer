package ingest

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/jacob-lassen/stl-organizer/internal/adapters/disk"
	"github.com/jacob-lassen/stl-organizer/internal/domain/kits"
)

// Match returns the kit that an item's files would be added to, or nil if they
// would become a new kit. kit has what the user filled in.
func (s *Service) Match(kit kits.Kit) (*kits.Kit, error) {
	kit, err := kits.Clean(kit)
	if err != nil {
		return nil, err
	}
	return s.kits.Match(kit)
}

// Approve copies an item's files to the library, and moves the item out of the
// Inbox. kit has what the user filled in. If that kit exists, the files are added
// to it. Otherwise they become a new kit, and isNew is true.
func (s *Service) Approve(id int, kit kits.Kit) (approved kits.Kit, isNew bool, err error) {
	s.approving.Lock()
	defer s.approving.Unlock()

	kit, err = kits.Clean(kit)
	if err != nil {
		return kit, false, err
	}
	file, err := s.fileOf(id)
	if err != nil {
		return kit, false, err
	}
	item := filepath.Join(s.inbox, file)
	if !disk.Exists(item) {
		return kit, false, ErrGone
	}
	status, ingestedAs, err := s.statusOf(file)
	if err != nil {
		return kit, false, err
	}
	switch status {
	case Checking:
		return kit, false, fmt.Errorf("%s %w", file, ErrChecking)
	case Ingested:
		return kit, false, fmt.Errorf("%s %w %s", file, ErrIngested, ingestedAs)
	}
	s.setIngesting(file)
	defer s.setIngesting("")

	existing, err := s.kits.Match(kit)
	if err != nil {
		return kit, false, err
	}
	isNew = existing == nil
	if isNew {
		if err := s.kits.CheckFolder(kit); err != nil {
			return kit, false, err
		}
	}
	files, err := listFiles(item)
	if err != nil {
		return kit, false, err
	}

	rootFolder := singleRootFolder(files)
	pathsInKit := map[string]string{}
	for _, file := range files {
		path, err := pathInKit(file, rootFolder)
		if err != nil {
			return kit, false, err
		}
		if strings.EqualFold(path, "kit.json") {
			continue // the app writes its own
		}
		pathsInKit[file] = path
	}

	kit.Ingested = []kits.Ingested{}
	if !disk.IsFolder(item) {
		hash, isKnown := s.hashOf(file)
		if !isKnown { // the zip was replaced just now
			return kit, false, fmt.Errorf("%s %w", file, ErrChecking)
		}
		kit.Ingested = append(kit.Ingested, kits.Ingested{File: file, Hash: hash})
	}

	if isNew {
		kit, err = s.kits.Add(kit, item, pathsInKit)
	} else {
		kit, err = s.kits.AddTo(existing.ID, kit, item, pathsInKit)
	}
	if err != nil {
		return kit, false, err
	}

	s.reading.Lock()
	defer s.reading.Unlock()
	return kit, isNew, disk.MoveInto(s.ingested, item)
}
