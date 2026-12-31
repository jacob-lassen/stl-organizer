// Package disk reads and writes files on the drive.
package disk

import (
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
	contents, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, contents, 0o644)
}
