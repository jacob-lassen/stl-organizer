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
	ErrTagExists    = errors.New("already exists")
	ErrNoName       = errors.New("A tag needs a name")
	ErrUnknownGroup = errors.New("A tag goes under type, setting or loose")
)

// List has every tag, in the place it belongs. It is saved as tags.json.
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

// Add puts a new tag in one of the two groups, "type" or "setting", or makes it
// loose when group is "loose".
func (s *Service) Add(name, group string) error {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return ErrNoName
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	list, err := s.repository.load()
	if err != nil {
		return err
	}
	for existing, names := range list.groups() {
		if slices.Contains(*names, name) {
			return fmt.Errorf("%q %w under %s", name, ErrTagExists, existing)
		}
	}
	names, ok := list.groups()[group]
	if !ok {
		return ErrUnknownGroup
	}
	*names = append(*names, name)
	return s.repository.save(list)
}

// Remove takes a tag out of the list.
func (s *Service) Remove(name string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	list, err := s.repository.load()
	if err != nil {
		return err
	}
	for _, names := range list.groups() {
		*names = slices.DeleteFunc(*names, func(existing string) bool { return existing == name })
	}
	return s.repository.save(list)
}

// groups gives access to the tags in each group, and to the loose tags, by name.
func (l *List) groups() map[string]*[]string {
	return map[string]*[]string{
		"type":    &l.Type,
		"setting": &l.Setting,
		"loose":   &l.Loose,
	}
}
