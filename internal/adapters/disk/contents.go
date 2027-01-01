package disk

import (
	"archive/zip"
	"bytes"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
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

// FindFiles returns the path of every file with a name, anywhere inside a
// folder. It does not look further inside a folder that has the file.
func FindFiles(folder, name string) ([]string, error) {
	var found []string
	err := filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if file := filepath.Join(path, name); entry.IsDir() && Exists(file) {
			found = append(found, file)
			return fs.SkipDir
		}
		return nil
	})
	return found, err
}

// ListFiles returns the path of every file inside a zip or folder, such as
// renders/front.jpg, sorted by path. A zip is not unpacked.
func ListFiles(zipOrFolder string) ([]string, error) {
	info, err := os.Stat(zipOrFolder)
	if err != nil {
		return nil, err
	}
	var files []string
	if info.IsDir() {
		files, err = listFolder(zipOrFolder)
	} else {
		files, err = listZip(zipOrFolder)
	}
	slices.Sort(files)
	return files, err
}

func listFolder(folder string) ([]string, error) {
	var files []string
	err := fs.WalkDir(os.DirFS(folder), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	return files, err
}

func listZip(path string) ([]string, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer archive.Close()

	var files []string
	for _, entry := range archive.File {
		if file := pathInZip(entry); file != "" && !strings.HasSuffix(file, "/") { // folders end with /
			files = append(files, file)
		}
	}
	return files, nil
}

// dotFolders matches each ./ in a path, but not ../
var dotFolders = regexp.MustCompile(`(^|/)(\./+)+`)

// pathInZip returns the path of a file in a zip. Some Windows programs write \
// in it instead of /, and some programs start it with ./
// A ../ is not worked out, so a path that points outside can still be refused.
func pathInZip(entry *zip.File) string {
	return dotFolders.ReplaceAllString(strings.ReplaceAll(entry.Name, `\`, "/"), "$1")
}

// ReadFile returns one file from inside a zip or folder. file is a path from
// ListFiles.
func ReadFile(zipOrFolder, file string) ([]byte, error) {
	info, err := os.Stat(zipOrFolder)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return os.ReadFile(filepath.Join(zipOrFolder, file))
	}
	return readFromZip(zipOrFolder, file)
}

// HasContentsOf tells whether the file at path has the same contents as a file
// from inside a zip or folder. file is a path from ListFiles.
func HasContentsOf(path, zipOrFolder, file string) (bool, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	other, err := ReadFile(zipOrFolder, file)
	return bytes.Equal(contents, other), err
}

// readFromZip goes through the zip's own list instead of using archive.Open,
// which refuses names that are not UTF-8 and names that are there twice.
func readFromZip(path, file string) ([]byte, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer archive.Close()

	for _, entry := range archive.File {
		if pathInZip(entry) == file {
			reader, err := entry.Open()
			if err != nil {
				return nil, err
			}
			defer reader.Close()
			return io.ReadAll(reader)
		}
	}
	return nil, fs.ErrNotExist
}
