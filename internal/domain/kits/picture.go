package kits

import (
	"path"
	"slices"
	"strings"
)

var pictureExtensions = []string{".jpg", ".jpeg", ".png", ".webp"}

// IsPicture tells whether a file is a picture, by its extension.
func IsPicture(file string) bool {
	return slices.Contains(pictureExtensions, strings.ToLower(path.Ext(file)))
}
