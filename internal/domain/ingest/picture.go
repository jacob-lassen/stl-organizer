package ingest

import (
	"path"
	"slices"
	"strings"
)

var pictureExtensions = []string{".jpg", ".jpeg", ".png", ".webp"}

// firstPicture returns the path of the first picture inside a zip or folder, or
// "" if there is none. A zip that can't be read has none: it may still be on
// its way into the Inbox, and the picture is found once all of it is there.
func firstPicture(zipOrFolder string) string {
	files, err := listFiles(zipOrFolder)
	if err != nil {
		return ""
	}
	for _, file := range files {
		if isPicture(file) {
			return file
		}
	}
	return ""
}

func isPicture(file string) bool {
	return slices.Contains(pictureExtensions, strings.ToLower(path.Ext(file)))
}
