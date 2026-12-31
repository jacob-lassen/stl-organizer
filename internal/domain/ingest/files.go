package ingest

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/jacob-lassen/stl-organizer/internal/adapters/disk"
)

var ErrOutsideKit = errors.New("points outside the kit's folder")

// listFiles returns the path of every file in a zip or folder, sorted. The
// __MACOSX folder that Macs add to zips is left out.
func listFiles(zipOrFolder string) ([]string, error) {
	all, err := disk.ListFiles(zipOrFolder)
	var files []string
	for _, file := range all {
		if !strings.HasPrefix(file, "__MACOSX/") {
			files = append(files, file)
		}
	}
	return files, err
}

// pathInKit returns the path a file gets in the kit's folder. rootFolder is
// left out of it.
func pathInKit(file, rootFolder string) (string, error) {
	path := strings.TrimPrefix(file, rootFolder)
	if !filepath.IsLocal(file) || !filepath.IsLocal(path) {
		return "", fmt.Errorf("%s %w", file, ErrOutsideKit)
	}
	return path, nil
}

// singleRootFolder returns the folder that all files are inside, such as
// Ardanna/, or "" if there is no such folder.
func singleRootFolder(files []string) string {
	if len(files) == 0 {
		return ""
	}
	name, _, found := strings.Cut(files[0], "/")
	if !found {
		return ""
	}
	for _, file := range files {
		if !strings.HasPrefix(file, name+"/") {
			return ""
		}
	}
	return name + "/"
}
