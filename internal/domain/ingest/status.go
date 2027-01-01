package ingest

import (
	"errors"
	"path/filepath"

	"github.com/jacob-lassen/stl-organizer/internal/adapters/disk"
)

var (
	ErrChecking = errors.New("is still being checked")
	ErrIngested = errors.New("is already ingested as")
)

// Status tells whether an item can be approved.
type Status string

const (
	Checking Status = "checking" // the zip is not hashed yet
	Ready    Status = "ready"
	Ingested Status = "ingested" // this exact zip was ingested into a kit in the library
)

// hashedZip is the hash of a zip, and the version of the file that has it.
type hashedZip struct {
	hash    string
	version disk.Version
}

// statusOf returns an item's status, and the name of the kit if it is Ingested.
func (s *Service) statusOf(file string) (status Status, ingestedAs string, err error) {
	// While an ingest runs, its kit can have the hash before the zip is moved.
	if s.isIngesting(file) || disk.IsFolder(filepath.Join(s.inbox, file)) {
		return Ready, "", nil
	}
	hash, isKnown := s.hashOf(file)
	if !isKnown {
		return Checking, "", nil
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

// hashOf returns the hash of a zip in the Inbox, if the zip as it is now has been
// checked.
func (s *Service) hashOf(file string) (hash string, isKnown bool) {
	version, err := disk.VersionOf(filepath.Join(s.inbox, file))

	s.mutex.Lock()
	defer s.mutex.Unlock()
	zip, isKnown := s.hashes[file]
	return zip.hash, err == nil && isKnown && zip.version == version
}

// checkInBackground hashes zips one by one, without waiting for it. If it is busy
// with zips from an earlier call it does nothing, because the page soon asks for the
// Inbox again.
func (s *Service) checkInBackground(zips []string) {
	if len(zips) == 0 || !s.checking.TryLock() {
		return
	}
	go func() {
		defer s.checking.Unlock()
		for _, file := range zips {
			s.check(file)
		}
	}()
}

// check hashes a zip and remembers the result. A zip that can't be read, because it
// is still on its way into the Inbox, is tried again the next time the page asks for
// the Inbox.
//
// It does not lock s.reading, because an ingest would then wait for it. It doesn't
// have to: an item is only ingested, and moved, after it is checked.
func (s *Service) check(file string) {
	if _, isKnown := s.hashOf(file); isKnown {
		return
	}
	// The version comes first. If the zip changes while it is hashed, its version is
	// then another one than this, and the hash is not used.
	path := filepath.Join(s.inbox, file)
	version, err := disk.VersionOf(path)
	if err != nil {
		return
	}
	hash, err := disk.Hash(path)
	if err != nil {
		return
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.hashes[file] = hashedZip{hash, version}
}

func (s *Service) isIngesting(file string) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.ingesting == file
}

func (s *Service) setIngesting(file string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.ingesting = file
}
