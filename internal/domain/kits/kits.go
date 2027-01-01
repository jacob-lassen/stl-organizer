// Package kits has the kits in the library.
package kits

import (
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/jacob-lassen/stl-organizer/internal/adapters/disk"
	"github.com/jacob-lassen/stl-organizer/internal/domain/tags"
)

var (
	ErrNoProducerOrName = errors.New("A kit needs a producer and a name")
	ErrKitExists        = errors.New("already has a kit named")
	ErrFolderExists     = errors.New("already exists in the library")
	ErrInsideKit        = errors.New("would be inside another kit")
	ErrGone             = errors.New("This kit or its picture is gone")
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
	folder     string     // where its kit.json is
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

	changing sync.Mutex // an existing kit is changed by one at a time, so a change made during an ingest waits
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

// Clean returns what a user filled in for a kit the way it is saved: in
// lowercase, like tags. It is refused if something required is missing.
func Clean(kit Kit) (Kit, error) {
	kit.Name = strings.ToLower(strings.TrimSpace(kit.Name))
	kit.Producer = strings.ToLower(strings.TrimSpace(kit.Producer))
	kit.Collection = strings.ToLower(strings.TrimSpace(kit.Collection))
	kit.Tags = tags.CleanAll(kit.Tags)
	if kit.Name == "" || kit.Producer == "" {
		return kit, ErrNoProducerOrName
	}
	return kit, nil
}

// Add copies files from inside a zip or folder to a new kit's folder, and saves
// the kit. The kit must have passed Clean and CheckFolder, and Match must have found
// none. files has the path of each file, and its path in the kit's folder.
func (s *Service) Add(kit Kit, zipOrFolder string, files map[string]string) (Kit, error) {
	kit.folder = filepath.Join(s.library, folderOf(kit))
	kit.addPictures(files)
	if err := s.repository.writeFiles(kit, zipOrFolder, files); err != nil {
		return kit, err
	}
	return kit, s.index(&kit)
}

// AddTo copies files from inside a zip or folder to the folder of a kit that
// exists, and adds the tags and Ingested of added to it. files is the same as for
// Add. A file that is already in the kit is skipped.
func (s *Service) AddTo(id int64, added Kit, zipOrFolder string, files map[string]string) (Kit, error) {
	s.changing.Lock()
	defer s.changing.Unlock()

	kit, err := s.Get(id)
	if err != nil {
		return kit, err
	}
	if err := s.repository.fillFromFile(&kit); err != nil {
		return kit, err
	}
	files, err = s.repository.besideExisting(kit.folder, zipOrFolder, files)
	if err != nil {
		return kit, err
	}
	kit.Tags = tags.CleanAll(append(kit.Tags, added.Tags...))
	kit.Ingested = append(kit.Ingested, added.Ingested...)
	kit.addPictures(files)
	if err := s.repository.writeFiles(kit, zipOrFolder, files); err != nil {
		return kit, err
	}
	if err := s.repository.update(kit); err != nil {
		return kit, err
	}
	return kit, s.tags.AddMissing(kit.Tags)
}

// addPictures adds the pictures in files, which has paths as for Add. The kit
// keeps its thumbnail. If it has none, its first picture becomes it.
func (k *Kit) addPictures(files map[string]string) {
	for _, file := range slices.Sorted(maps.Values(files)) {
		if IsPicture(file) {
			k.Pictures = append(k.Pictures, file)
		}
	}
	if len(k.Pictures) == 0 {
		return
	}
	slices.Sort(k.Pictures[1:]) // the order they have after a restart
	if k.Thumbnail == "" {
		k.Thumbnail = k.Pictures[0]
	}
}

// Edit gives a kit the name, producer, collection and tags that change returns.
// change gets the kit as it is now. The kit's folder only moves if it gets another
// name, producer or collection.
func (s *Service) Edit(id int64, change func(Kit) (Kit, error)) (Kit, error) {
	s.changing.Lock()
	defer s.changing.Unlock()

	kit, err := s.Get(id)
	if err != nil {
		return kit, err
	}
	changed, err := change(kit)
	if err != nil {
		return kit, err
	}
	changed, err = Clean(changed)
	if err != nil {
		return kit, err
	}
	isMoved := !kit.isSameAs(changed)
	if err := s.repository.fillFromFile(&kit); err != nil {
		return kit, err
	}
	kit.Name, kit.Producer, kit.Collection, kit.Tags = changed.Name, changed.Producer, changed.Collection, changed.Tags

	if isMoved {
		if kit.folder, err = s.move(kit); err != nil {
			return kit, err
		}
	}
	if err := s.repository.saveFile(kit); err != nil {
		return kit, err
	}
	if err := s.repository.update(kit); err != nil {
		return kit, err
	}
	return kit, s.tags.AddMissing(kit.Tags)
}

// move moves a kit's folder to where its name, producer and collection say, and
// returns its new path. It is refused if the kit exists or the folder is taken.
func (s *Service) move(kit Kit) (string, error) {
	if err := s.checkNotTaken(kit); err != nil {
		return "", err
	}
	target := filepath.Join(s.library, folderOf(kit))
	// The names a:b and a?b give the same folder, and Windows ignores case, so the
	// kit can be there already.
	if disk.IsSame(target, kit.folder) {
		return kit.folder, nil
	}
	if err := s.CheckFolder(kit); err != nil {
		return "", err
	}
	return target, disk.MoveTo(target, kit.folder)
}

// checkNotTaken refuses a kit if one has its producer, collection and name.
func (s *Service) checkNotTaken(kit Kit) error {
	existing, err := s.Match(kit)
	if err != nil {
		return err
	}
	if existing != nil {
		return fmt.Errorf("%s %w %s", existing.Producer, ErrKitExists, existing.Name)
	}
	return nil
}

// CheckFolder refuses a kit whose folder exists, or would be inside another kit.
// Inside the folder it has now is fine, as that one moves away.
func (s *Service) CheckFolder(kit Kit) error {
	folder := folderOf(kit)
	if disk.Exists(filepath.Join(s.library, folder)) {
		return fmt.Errorf("The folder %s %w", folder, ErrFolderExists)
	}
	for parent := path.Dir(folder); parent != "."; parent = path.Dir(parent) {
		parentFolder := filepath.Join(s.library, parent)
		if disk.Exists(filepath.Join(parentFolder, "kit.json")) && !disk.IsSame(parentFolder, kit.folder) {
			return fmt.Errorf("The folder %s %w", folder, ErrInsideKit)
		}
	}
	return nil
}

func (k Kit) isSameAs(other Kit) bool {
	return k.Producer == other.Producer && k.Collection == other.Collection && k.Name == other.Name
}

// notInFolderNames matches what Windows doesn't allow in a folder name: these
// characters anywhere, and a dot at the end.
var notInFolderNames = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1f]|\.$`)

// folderOf returns the place of a new or moved kit's folder in the library, such as
// loot studios/vampires/ardanna.
func folderOf(kit Kit) string {
	var names []string
	for _, name := range []string{kit.Producer, kit.Collection, kit.Name} {
		if name != "" {
			names = append(names, notInFolderNames.ReplaceAllString(name, "-"))
		}
	}
	return path.Join(names...)
}

// Get returns one kit. It is without Thumbnail and Ingested, so saving it to
// kit.json would lose those.
func (s *Service) Get(id int64) (Kit, error) {
	return s.repository.get(id)
}

// Picture returns the contents of one of a kit's picture files. n is its place
// in Pictures.
func (s *Service) Picture(id int64, n int) ([]byte, error) {
	kit, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	if n < 0 || n >= len(kit.Pictures) {
		return nil, ErrGone
	}
	return disk.ReadFile(kit.folder, kit.Pictures[n])
}

// OpenFolder opens a kit's folder in Explorer.
func (s *Service) OpenFolder(id int64) error {
	kit, err := s.Get(id)
	if err != nil {
		return err
	}
	return disk.OpenInExplorer(kit.folder)
}

// Producers returns every producer in the library, sorted by name.
func (s *Service) Producers() ([]Producer, error) {
	kits, err := s.repository.allByProducer()
	if err != nil {
		return nil, err
	}
	var producers []Producer
	for _, kit := range kits {
		i := slices.IndexFunc(producers, func(p Producer) bool { return p.Name == kit.Producer })
		if i < 0 {
			i = len(producers)
			producers = append(producers, Producer{Name: kit.Producer, Collections: []string{}})
		}
		producer := &producers[i]
		if kit.Collection != "" && !slices.Contains(producer.Collections, kit.Collection) {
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
