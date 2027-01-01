package ingest

import (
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

// Approve copies an item's files to the library as a new kit, and moves the
// item out of the Inbox. kit has what the user filled in.
func (s *Service) Approve(id int, kit kits.Kit) (kits.Kit, error) {
	s.approving.Lock()
	defer s.approving.Unlock()

	kit, err := kits.Clean(kit)
	if err != nil {
		return kit, err
	}
	file, err := s.fileOf(id)
	if err != nil {
		return kit, err
	}
	item := filepath.Join(s.inbox, file)
	if !disk.Exists(item) {
		return kit, ErrGone
	}
	if err := s.kits.CheckIsNew(kit); err != nil {
		return kit, err
	}
	files, err := listFiles(item)
	if err != nil {
		return kit, err
	}

	rootFolder := singleRootFolder(files)
	pathsInKit := map[string]string{}
	for _, file := range files {
		path, err := pathInKit(file, rootFolder)
		if err != nil {
			return kit, err
		}
		if strings.EqualFold(path, "kit.json") {
			continue // the app writes its own
		}
		pathsInKit[file] = path
		if kits.IsPicture(path) {
			kit.Pictures = append(kit.Pictures, path)
		}
	}
	if len(kit.Pictures) > 0 {
		kit.Thumbnail = kit.Pictures[0]
	}

	kit.Ingested = []kits.Ingested{}
	if !disk.IsFolder(item) {
		hash, err := disk.Hash(item)
		if err != nil {
			return kit, err
		}
		kit.Ingested = append(kit.Ingested, kits.Ingested{File: file, Hash: hash})
	}

	kit, err = s.kits.Add(kit, item, pathsInKit)
	if err != nil {
		return kit, err
	}

	s.reading.Lock()
	defer s.reading.Unlock()
	return kit, disk.MoveInto(s.ingested, item)
}
