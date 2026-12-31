package disk

import (
	"archive/zip"
	"bytes"
	"errors"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
)

// NewFiles writes files that don't exist yet, and remembers them so they can be
// deleted again.
type NewFiles struct {
	created []string // files and folders, in the order they were made
}

// Copy writes files from inside a zip or folder. files has the path of each
// file, as in ListFiles, and the path to write it to.
func (n *NewFiles) Copy(zipOrFolder string, files map[string]string) error {
	if IsFolder(zipOrFolder) {
		return n.copyFromFolder(zipOrFolder, files)
	}
	return n.copyFromZip(zipOrFolder, files)
}

func (n *NewFiles) copyFromFolder(folder string, files map[string]string) error {
	for _, file := range slices.Sorted(maps.Keys(files)) {
		contents, err := os.Open(filepath.Join(folder, file))
		if err != nil {
			return err
		}
		err = n.write(files[file], contents)
		contents.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func (n *NewFiles) copyFromZip(path string, files map[string]string) error {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer archive.Close()

	for _, entry := range archive.File {
		target, ok := files[pathInZip(entry)]
		if !ok {
			continue
		}
		contents, err := entry.Open()
		if err != nil {
			return err
		}
		err = n.write(target, contents)
		contents.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// WriteJSON saves value as a new JSON file.
func (n *NewFiles) WriteJSON(path string, value any) error {
	contents, err := toJSON(value)
	if err != nil {
		return err
	}
	return n.write(path, bytes.NewReader(contents))
}

func (n *NewFiles) write(path string, contents io.Reader) error {
	if err := n.makeFolder(filepath.Dir(path)); err != nil {
		return err
	}
	// O_EXCL refuses a file that already exists.
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	n.created = append(n.created, path)
	_, err = io.Copy(file, contents)
	return errors.Join(err, file.Close())
}

// makeFolder does the same as os.MkdirAll, but remembers each folder it makes.
func (n *NewFiles) makeFolder(path string) error {
	err := os.Mkdir(path, 0o755)
	if parent := filepath.Dir(path); errors.Is(err, fs.ErrNotExist) && parent != path {
		if err := n.makeFolder(parent); err != nil {
			return err
		}
		err = os.Mkdir(path, 0o755)
	}
	if errors.Is(err, fs.ErrExist) {
		return nil
	}
	if err == nil {
		n.created = append(n.created, path)
	}
	return err
}

// Delete deletes the files and folders it wrote. A folder that has got other
// files in it stays, because os.Remove only deletes empty folders.
func (n *NewFiles) Delete() {
	for _, path := range slices.Backward(n.created) {
		os.Remove(path)
	}
}
