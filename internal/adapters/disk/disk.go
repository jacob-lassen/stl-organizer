// Package disk reads and writes files on the drive.
package disk

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// ReadJSON fills value with the contents of a JSON file.
func ReadJSON(path string, value any) error {
	contents, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(contents, value)
}

// WriteJSON saves value as a JSON file, replacing the file if it exists. That file
// is only replaced once all of the new one is written, so if it fails, such as on a
// full drive, the file is as it was.
func WriteJSON(path string, value any) error {
	contents, err := toJSON(value)
	if err != nil {
		return err
	}
	temporary := path + ".tmp"
	err = os.WriteFile(temporary, contents, 0o644)
	if err == nil {
		err = os.Rename(temporary, path)
	}
	if err != nil {
		os.Remove(temporary)
	}
	return err
}

func toJSON(value any) ([]byte, error) {
	var contents bytes.Buffer
	encoder := json.NewEncoder(&contents)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false) // keeps & readable for those who edit the file by hand
	err := encoder.Encode(value)
	return contents.Bytes(), err
}

// Exists tells whether there is a file or folder at path.
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// IsFolder tells whether there is a folder at path.
func IsFolder(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// IsSame tells whether two paths lead to the same file or folder. On Windows
// that can be so when they differ in upper and lower case.
func IsSame(path, other string) bool {
	info, err := os.Stat(path)
	otherInfo, otherErr := os.Stat(other)
	return err == nil && otherErr == nil && os.SameFile(info, otherInfo)
}

// OpenInExplorer opens a folder in a Windows Explorer window. It doesn't wait
// for Explorer, whose exit code says nothing: it is 1 when all went well too.
//
// Explorer starts in the folder and opens "." instead of getting the path. It
// splits a path at a comma unless it is quoted, and Go only quotes a path with
// spaces, tabs or quotes in it.
func OpenInExplorer(folder string) error {
	explorer := exec.Command("explorer.exe", ".")
	explorer.Dir = folder
	return explorer.Start()
}

// Version tells one version of a file from another. While it is the same, the file
// has not changed.
type Version struct {
	size    int64
	changed int64 // in nanoseconds
}

// VersionOf returns the version of a file that is there now.
func VersionOf(path string) (Version, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Version{}, err
	}
	return Version{info.Size(), info.ModTime().UnixNano()}, nil
}

// Hash returns the SHA-256 hash of a file.
func Hash(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// MoveInto moves a file or folder into another folder. If its name is taken
// there, it gets a number, such as Rock (2).zip.
func MoveInto(folder, path string) error {
	name, extension := filepath.Base(path), ""
	if !IsFolder(path) {
		extension = filepath.Ext(name)
	}
	target := filepath.Join(folder, name)
	for n := 2; Exists(target); n++ {
		target = filepath.Join(folder, WithNumber(name, extension, n))
	}
	return os.Rename(path, target)
}

// WithNumber puts a number in a path, before its extension.
func WithNumber(path, extension string, n int) string {
	return fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(path, extension), n, extension)
}

// MoveTo moves a folder to target, and makes the folders target is in. If it
// fails, the folder is put back and the folders it made are deleted again.
//
// The folder gets a temporary name first, because target can be inside it.
func MoveTo(target, folder string) error {
	temporary := filepath.Join(filepath.Dir(folder), "_moving")
	if err := os.Rename(folder, temporary); err != nil {
		return err
	}
	var newFolders NewFiles
	err := newFolders.makeFolder(filepath.Dir(target))
	if err == nil {
		err = os.Rename(temporary, target)
	}
	if err != nil {
		newFolders.Delete()
		return errors.Join(err, os.Rename(temporary, folder))
	}
	return nil
}
