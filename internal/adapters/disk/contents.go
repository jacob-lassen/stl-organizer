package disk

import (
	"archive/zip"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// ZipsAndFolders returns the names of the zips and folders directly in a
// folder, sorted. Other files are left out.
func ZipsAndFolders(folder string) ([]string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() || strings.EqualFold(filepath.Ext(entry.Name()), ".zip") {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

// contents is what is inside a zip or folder. Both are read the same way, and
// a zip is not unpacked.
type contents interface {
	fs.FS
	io.Closer
}

// folder is contents with nothing to close.
type folder struct{ fs.FS }

func (folder) Close() error { return nil }

func openContents(path string) (contents, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return folder{os.DirFS(path)}, nil
	}
	return zip.OpenReader(path)
}

// ListFiles returns the path of every file inside a zip or folder, such as
// renders/front.jpg, sorted by path.
func ListFiles(zipOrFolder string) ([]string, error) {
	inside, err := openContents(zipOrFolder)
	if err != nil {
		return nil, err
	}
	defer inside.Close()

	var files []string
	err = fs.WalkDir(inside, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	slices.Sort(files)
	return files, err
}

// ReadFile returns one file from inside a zip or folder.
func ReadFile(zipOrFolder, file string) ([]byte, error) {
	inside, err := openContents(zipOrFolder)
	if err != nil {
		return nil, err
	}
	defer inside.Close()

	return fs.ReadFile(inside, file)
}
