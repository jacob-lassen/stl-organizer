package kits

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jacob-lassen/stl-organizer/internal/adapters/disk"
)

// repository keeps each kit in a kit.json in its folder, and in a database to
// find it by.
type repository struct {
	db *sql.DB
}

func (r repository) createTables() error {
	_, err := r.db.Exec(`
		CREATE TABLE kits (
			id         INTEGER PRIMARY KEY,
			name       TEXT NOT NULL,
			producer   TEXT NOT NULL,
			collection TEXT NOT NULL,
			folder     TEXT NOT NULL,
			pictures   TEXT NOT NULL -- a JSON list
		);
		CREATE TABLE kit_tags (
			kit_id INTEGER NOT NULL REFERENCES kits (id),
			tag    TEXT NOT NULL
		);
		CREATE INDEX tags_of_kit ON kit_tags (kit_id);
		CREATE TABLE kit_ingested (
			kit_id INTEGER NOT NULL REFERENCES kits (id),
			hash   TEXT NOT NULL
		);
		CREATE INDEX kits_with_hash ON kit_ingested (hash);
	`)
	return err
}

// readFiles returns the kit in every kit.json in the library.
func (r repository) readFiles(library string) ([]*Kit, error) {
	paths, err := disk.FindFiles(library, "kit.json")
	if err != nil {
		return nil, err
	}
	var kits []*Kit
	for _, path := range paths {
		var kit Kit
		err := disk.ReadJSON(path, &kit)
		if err == nil {
			kit, err = Clean(kit)
		}
		if err == nil {
			kit.folder = filepath.Dir(path)
			kit.Pictures, err = picturesIn(kit.folder, kit.Thumbnail)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		kits = append(kits, &kit)
	}
	return kits, nil
}

// picturesIn returns the path of every picture in a kit's folder, the thumbnail
// first. The thumbnail can be written by hand, so also with \ instead of /, and in
// another case, which Windows ignores.
func picturesIn(folder, thumbnail string) ([]string, error) {
	files, err := disk.ListFiles(folder)
	thumbnail = strings.ReplaceAll(thumbnail, `\`, "/")
	var pictures []string
	for _, file := range files {
		switch {
		case !IsPicture(file):
		case strings.EqualFold(file, thumbnail):
			pictures = slices.Insert(pictures, 0, file)
		default:
			pictures = append(pictures, file)
		}
	}
	return pictures, err
}

// create fills a new kit's folder. If it fails, everything it wrote is deleted
// again.
func (r repository) create(kit Kit, zipOrFolder string, files map[string]string) error {
	var newFiles disk.NewFiles
	err := newFiles.Copy(zipOrFolder, targetsIn(kit.folder, files))
	if err == nil {
		err = newFiles.WriteJSON(filepath.Join(kit.folder, "kit.json"), kit)
	}
	if err != nil {
		newFiles.Delete()
	}
	return err
}

// addFiles puts new files in the folder of a kit that exists, and then saves its
// kit.json. If it fails, the files it wrote are deleted again.
func (r repository) addFiles(kit Kit, zipOrFolder string, files map[string]string) error {
	var newFiles disk.NewFiles
	err := newFiles.Copy(zipOrFolder, targetsIn(kit.folder, files))
	if err == nil {
		err = r.saveFile(kit)
	}
	if err != nil {
		newFiles.Delete()
	}
	return err
}

// targetsIn returns files with the full path of where each one goes.
func targetsIn(folder string, files map[string]string) map[string]string {
	targets := map[string]string{}
	for file, pathInKit := range files {
		targets[file] = filepath.Join(folder, pathInKit)
	}
	return targets
}

// besideExisting returns the files to write to a folder that has files already. A
// file that is there with the same contents is left out. If the one there has
// other contents, the new file gets a number, such as body (2).stl.
func (r repository) besideExisting(folder, zipOrFolder string, files map[string]string) (map[string]string, error) {
	pathsInKit := slices.Collect(maps.Values(files))
	result := map[string]string{}
	for file, pathInKit := range files {
		extension := path.Ext(pathInKit)
		target, isThere := pathInKit, false
		for n := 2; !isThere && disk.Exists(filepath.Join(folder, target)); n++ {
			var err error
			isThere, err = disk.HasContentsOf(filepath.Join(folder, target), zipOrFolder, file)
			if err != nil {
				return nil, err
			}
			target = disk.WithNumber(pathInKit, extension, n)
			for slices.Contains(pathsInKit, target) { // another new file has this name
				n++
				target = disk.WithNumber(pathInKit, extension, n)
			}
		}
		if !isThere {
			result[file] = target
		}
	}
	return result, nil
}

// add puts kits in the database and gives them their id.
func (r repository) add(kits ...*Kit) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() // does nothing after a commit

	for _, kit := range kits {
		pictures, err := json.Marshal(kit.Pictures)
		if err != nil {
			return err
		}
		result, err := tx.Exec(`INSERT INTO kits (name, producer, collection, folder, pictures) VALUES (?, ?, ?, ?, ?)`,
			kit.Name, kit.Producer, kit.Collection, kit.folder, string(pictures))
		if err != nil {
			return err
		}
		if kit.ID, err = result.LastInsertId(); err != nil {
			return err
		}
		if err := addTagsAndHashes(tx, *kit); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func addTagsAndHashes(tx *sql.Tx, kit Kit) error {
	for _, tag := range kit.Tags {
		if _, err := tx.Exec(`INSERT INTO kit_tags (kit_id, tag) VALUES (?, ?)`, kit.ID, tag); err != nil {
			return err
		}
	}
	for _, zip := range kit.Ingested {
		if _, err := tx.Exec(`INSERT INTO kit_ingested (kit_id, hash) VALUES (?, ?)`, kit.ID, zip.Hash); err != nil {
			return err
		}
	}
	return nil
}

// fillFromFile fills in what get leaves out, Thumbnail and Ingested, from kit.json.
func (r repository) fillFromFile(kit *Kit) error {
	var saved Kit
	err := disk.ReadJSON(filepath.Join(kit.folder, "kit.json"), &saved)
	kit.Thumbnail, kit.Ingested = saved.Thumbnail, saved.Ingested
	return err
}

// saveFile replaces the kit.json of a kit that exists.
func (r repository) saveFile(kit Kit) error {
	return disk.WriteJSON(filepath.Join(kit.folder, "kit.json"), kit)
}

// update saves a changed kit in the database. The kit must have its Ingested.
func (r repository) update(kit Kit) error {
	pictures, err := json.Marshal(kit.Pictures)
	if err != nil {
		return err
	}
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() // does nothing after a commit

	_, err = tx.Exec(`UPDATE kits SET name = ?, producer = ?, collection = ?, folder = ?, pictures = ? WHERE id = ?`,
		kit.Name, kit.Producer, kit.Collection, kit.folder, string(pictures), kit.ID)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM kit_tags WHERE kit_id = ?`, kit.ID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM kit_ingested WHERE kit_id = ?`, kit.ID); err != nil {
		return err
	}
	if err := addTagsAndHashes(tx, kit); err != nil {
		return err
	}
	return tx.Commit()
}

// all returns every kit, sorted by name.
func (r repository) all() ([]Kit, error) {
	return r.find("ORDER BY name, producer, collection")
}

// allByProducer returns every kit, sorted by producer and collection.
func (r repository) allByProducer() ([]Kit, error) {
	return r.find("ORDER BY producer, collection, id")
}

// allWithHash returns the kits that a zip with this hash was ingested into.
func (r repository) allWithHash(hash string) ([]Kit, error) {
	return r.find("WHERE id IN (SELECT kit_id FROM kit_ingested WHERE hash = ?) ORDER BY id", hash)
}

// get returns one kit, or ErrGone.
func (r repository) get(id int64) (Kit, error) {
	found, err := r.find("WHERE id = ?", id)
	if err != nil {
		return Kit{}, err
	}
	if len(found) == 0 {
		return Kit{}, ErrGone
	}
	return found[0], nil
}

// find returns the kits that the end of a query asks for, such as ORDER BY name.
// They come without Thumbnail and Ingested. fillFromFile gets those.
func (r repository) find(endOfQuery string, args ...any) ([]Kit, error) {
	rows, err := r.db.Query(`
		SELECT id, name, producer, collection, folder, pictures,
			(SELECT json_group_array(tag ORDER BY rowid) FROM kit_tags WHERE kit_id = kits.id)
		FROM kits `+endOfQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var kits []Kit
	for rows.Next() {
		var kit Kit
		var pictures, tags []byte
		if err := rows.Scan(&kit.ID, &kit.Name, &kit.Producer, &kit.Collection, &kit.folder, &pictures, &tags); err != nil {
			return nil, err
		}
		if err := errors.Join(json.Unmarshal(pictures, &kit.Pictures), json.Unmarshal(tags, &kit.Tags)); err != nil {
			return nil, err
		}
		kits = append(kits, kit)
	}
	return kits, rows.Err()
}

func (r repository) kitsPerTag() (map[string]int, error) {
	rows, err := r.db.Query(`SELECT tag, count(*) FROM kit_tags GROUP BY tag`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	kitsPerTag := map[string]int{}
	for rows.Next() {
		var tag string
		var count int
		if err := rows.Scan(&tag, &count); err != nil {
			return nil, err
		}
		kitsPerTag[tag] = count
	}
	return kitsPerTag, rows.Err()
}
