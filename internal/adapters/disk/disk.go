// Package disk reads and writes files on the drive.
package disk

import (
	"bytes"
	"encoding/json"
	"os"
)

// ReadJSON fills value with the contents of a JSON file.
func ReadJSON(path string, value any) error {
	contents, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(contents, value)
}

// WriteJSON saves value as a JSON file, replacing the file if it exists.
func WriteJSON(path string, value any) error {
	var contents bytes.Buffer
	encoder := json.NewEncoder(&contents)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false) // keeps & readable for those who edit the file by hand
	if err := encoder.Encode(value); err != nil {
		return err
	}
	return os.WriteFile(path, contents.Bytes(), 0o644)
}
