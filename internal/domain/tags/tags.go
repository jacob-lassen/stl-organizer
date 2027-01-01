// Package tags has the list of tags you can put on a kit.
package tags

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
)

var (
	ErrTagExists     = errors.New("already exists")
	ErrNoName        = errors.New("A tag needs a name")
	ErrPredefinedTag = errors.New("can't be removed")
)

// List has every tag, under type, setting or loose. It is saved as tags.json. The
// app only changes the loose tags; type and setting tags are predefined.
type List struct {
	Type    []string `json:"type"`
	Setting []string `json:"setting"`
	Loose   []string `json:"loose"`
}

var startingTags = List{
	Type:    []string{"miniature", "terrain", "scenery", "bits", "base", "bust", "accessory"},
	Setting: []string{"fantasy", "sci-fi", "historic", "modern"},
	Loose:   []string{},
}

// Service reads and changes the tag list.
type Service struct {
	mutex      sync.Mutex // requests run at the same time, but the file is used by one at a time
	repository repository
}

// New uses the tag list saved at path, and writes the starting tags there if
// the file does not exist.
func New(path string) (*Service, error) {
	s := &Service{repository: repository{path}}
	return s, s.repository.createIfMissing(startingTags)
}

// List returns all tags.
func (s *Service) List() (List, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	return s.repository.load()
}

// Add puts a new loose tag in the list.
func (s *Service) Add(name string) error {
	name = clean(name)
	if name == "" {
		return ErrNoName
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	list, err := s.repository.load()
	if err != nil {
		return err
	}
	if slices.Contains(list.Loose, name) {
		return fmt.Errorf("%q %w", name, ErrTagExists)
	}
	list.Loose = append(list.Loose, name)
	return s.repository.save(list)
}

// AddLoose puts the names that are not loose tags yet in the list.
func (s *Service) AddLoose(names []string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	list, err := s.repository.load()
	if err != nil {
		return err
	}
	before := len(list.Loose)
	for _, name := range CleanAll(names) {
		if !slices.Contains(list.Loose, name) {
			list.Loose = append(list.Loose, name)
		}
	}
	if len(list.Loose) == before {
		return nil
	}
	return s.repository.save(list)
}

// AddMissing puts the names that are nowhere in the list there as loose tags.
func (s *Service) AddMissing(names []string) error {
	list, err := s.List()
	if err != nil {
		return err
	}
	var missing []string
	for _, name := range names {
		if !list.isPredefined(name) {
			missing = append(missing, name)
		}
	}
	return s.AddLoose(missing)
}

// Remove takes a loose tag out of the list.
func (s *Service) Remove(name string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	list, err := s.repository.load()
	if err != nil {
		return err
	}
	if !slices.Contains(list.Loose, name) && list.isPredefined(name) {
		return fmt.Errorf("%q is a predefined tag and %w", name, ErrPredefinedTag)
	}
	list.Loose = slices.DeleteFunc(list.Loose, func(existing string) bool { return existing == name })
	return s.repository.save(list)
}

// CleanAll returns names the way tags are saved, without empty ones and
// duplicates.
func CleanAll(names []string) []string {
	result := []string{}
	for _, name := range names {
		name = clean(name)
		if name != "" && !slices.Contains(result, name) {
			result = append(result, name)
		}
	}
	return result
}

func clean(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// isPredefined tells whether name is a type or setting tag. It can be a loose
// tag too.
func (l List) isPredefined(name string) bool {
	return slices.Contains(l.Type, name) || slices.Contains(l.Setting, name)
}
