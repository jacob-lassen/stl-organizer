// Package kits has the kits in the library.
package kits

import (
	"database/sql"
	"errors"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/jacob-lassen/stl-organizer/internal/adapters/disk"
	"github.com/jacob-lassen/stl-organizer/internal/domain/tags"
)

var (
	ErrNoProducerOrName = errors.New("A kit needs a producer and a name")
	ErrKitExists        = errors.New("already has a kit named")
	ErrFolderExists     = errors.New("already exists in the library")
	ErrInsideKit        = errors.New("would be inside another kit")
	ErrTagInUse         = errors.New("is on a kit and can't be removed")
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
	tags       *tags.Service
	repository repository
}

// Producer is someone who made kits, with the collections they are in.
type Producer struct {
	Name        string
	Collections []string
}

// New uses library as the folder that has the kits. It fills db, which must be
// empty, with every kit in there.
func New(library string, db *sql.DB, tags *tags.Service) (*Service, error) {
	s := &Service{library: library, tags: tags, repository: repository{db}}
	if err := s.repository.createTables(); err != nil {
		return nil, err
	}
	kits, err := s.repository.readFiles(library)
	if err != nil {
		return nil, err
	}
	return s, s.index(kits...)
}

// index makes saved kits findable, and their tags part of the tag list.
func (s *Service) index(kits ...*Kit) error {
	if err := s.repository.add(kits...); err != nil {
		return err
	}
	var names []string
	for _, kit := range kits {
		names = append(names, kit.Tags...)
	}
	return s.tags.AddMissing(names)
}

// Clean returns what a user filled in for a kit the way it is saved. It is
// refused if something required is missing.
func Clean(kit Kit) (Kit, error) {
	kit.Name = strings.TrimSpace(kit.Name)
	kit.Producer = strings.TrimSpace(kit.Producer)
	kit.Collection = strings.TrimSpace(kit.Collection)
	kit.Tags = tags.CleanAll(kit.Tags)
	return kit, kit.checkRequired()
}

// Add copies files from inside a zip or folder to a new kit's folder, and saves
// the kit. The kit must have passed Clean and CheckIsNew. files has the path of
// each file, and its path in the kit's folder.
func (s *Service) Add(kit Kit, zipOrFolder string, files map[string]string) (Kit, error) {
	if err := s.repository.writeFiles(kit, filepath.Join(s.library, folderOf(kit)), zipOrFolder, files); err != nil {
		return kit, err
	}
	return kit, s.index(&kit)
}

// CheckIsNew refuses a kit that exists, or whose folder is taken.
func (s *Service) CheckIsNew(kit Kit) error {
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

func (k Kit) checkRequired() error {
	if k.Name == "" || k.Producer == "" {
		return ErrNoProducerOrName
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

// Producers returns every producer in the library, sorted by name.
func (s *Service) Producers() ([]Producer, error) {
	kits, err := s.repository.all()
	if err != nil {
		return nil, err
	}
	var producers []Producer
	for _, kit := range kits {
		i := slices.IndexFunc(producers, func(p Producer) bool { return strings.EqualFold(p.Name, kit.Producer) })
		if i < 0 {
			i = len(producers)
			producers = append(producers, Producer{Name: kit.Producer, Collections: []string{}})
		}
		producer := &producers[i]
		isListed := func(collection string) bool { return strings.EqualFold(collection, kit.Collection) }
		if kit.Collection != "" && !slices.ContainsFunc(producer.Collections, isListed) {
			producer.Collections = append(producer.Collections, kit.Collection)
		}
	}
	return producers, nil
}

// KitsPerTag returns the number of kits with each tag. Tags without kits are
// not in it.
func (s *Service) KitsPerTag() (map[string]int, error) {
	return s.repository.kitsPerTag()
}

// RemoveTag takes a loose tag out of the tag list, if no kit has it.
func (s *Service) RemoveTag(name string) error {
	kitsPerTag, err := s.KitsPerTag()
	if err != nil {
		return err
	}
	if kitsPerTag[name] > 0 {
		return fmt.Errorf("%q %w", name, ErrTagInUse)
	}
	return s.tags.Remove(name)
}
