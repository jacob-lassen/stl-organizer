// Package kits has the kits in the library.
package kits

import (
	"database/sql"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/jacob-lassen/stl-organizer/internal/adapters/disk"
	"github.com/jacob-lassen/stl-organizer/internal/domain/tags"
)

var (
	ErrMissing      = errors.New("A kit needs a producer and a name")
	ErrKitExists    = errors.New("already has a kit named")
	ErrFolderExists = errors.New("already exists in the library")
	ErrInsideKit    = errors.New("would be inside another kit")
)

// Kit is one kit in the library. The fields with a JSON name are saved in the
// kit's kit.json.
type Kit struct {
	ID         int64      `json:"-"`
	Name       string     `json:"name"`
	Producer   string     `json:"producer"`
	Collection string     `json:"collection,omitempty"`
	Tags       []string   `json:"tags"`
	Thumbnail  string     `json:"thumbnail,omitempty"` // path in the kit's folder
	Pictures   []string   `json:"-"`                   // paths in the kit's folder, the thumbnail first
	Ingested   []Ingested `json:"ingested"`
}

// Ingested is a zip whose files are in the kit.
type Ingested struct {
	File string `json:"file"`
	Hash string `json:"hash"`
}

// Service adds and finds kits.
type Service struct {
	library    string
	repository repository
}

// New uses library as the folder that has the kits, and an empty db to find
// them in.
func New(library string, db *sql.DB) (*Service, error) {
	s := &Service{library: library, repository: repository{db}}
	return s, s.repository.createTables()
}

// Add copies files from inside a zip or folder to a new kit's folder, and saves
// the kit. files has the path of each file, and its path in the kit's folder.
func (s *Service) Add(kit Kit, zipOrFolder string, files map[string]string) (Kit, error) {
	kit.Name = strings.TrimSpace(kit.Name)
	kit.Producer = strings.TrimSpace(kit.Producer)
	kit.Collection = strings.TrimSpace(kit.Collection)
	kit.Tags = tags.Clean(kit.Tags)
	if kit.Name == "" || kit.Producer == "" {
		return kit, ErrMissing
	}

	if err := s.checkIsNew(kit); err != nil {
		return kit, err
	}
	if err := s.repository.writeFiles(kit, filepath.Join(s.library, folderOf(kit)), zipOrFolder, files); err != nil {
		return kit, err
	}
	return kit, s.repository.add(&kit)
}

func (s *Service) checkIsNew(kit Kit) error {
	existing, err := s.repository.all()
	if err != nil {
		return err
	}
	for _, other := range existing {
		if other.isSameAs(kit) {
			return fmt.Errorf("%s %w %s", other.Producer, ErrKitExists, other.Name)
		}
	}

	folder := folderOf(kit)
	if disk.Exists(filepath.Join(s.library, folder)) {
		return fmt.Errorf("The folder %s %w", folder, ErrFolderExists)
	}
	for parent := path.Dir(folder); parent != "."; parent = path.Dir(parent) {
		if disk.Exists(filepath.Join(s.library, parent, "kit.json")) {
			return fmt.Errorf("The folder %s %w", folder, ErrInsideKit)
		}
	}
	return nil
}

// isSameAs ignores upper and lower case, because Windows folders do too.
func (k Kit) isSameAs(other Kit) bool {
	return strings.EqualFold(k.Producer, other.Producer) &&
		strings.EqualFold(k.Collection, other.Collection) &&
		strings.EqualFold(k.Name, other.Name)
}

// notInFolderNames matches what Windows doesn't allow in a folder name: these
// characters anywhere, and a dot at the end.
var notInFolderNames = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]|\.$`)

// folderOf returns the place of a new kit's folder in the library, such as
// Loot Studios/Vampires/Ardanna.
func folderOf(kit Kit) string {
	var names []string
	for _, name := range []string{kit.Producer, kit.Collection, kit.Name} {
		if name != "" {
			names = append(names, notInFolderNames.ReplaceAllString(name, "-"))
		}
	}
	return path.Join(names...)
}
