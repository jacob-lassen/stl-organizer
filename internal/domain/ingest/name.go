package ingest

import (
	"regexp"
	"strings"
)

// In these patterns, (?i) ignores upper and lower case, and \b is where a word
// starts or ends.
var (
	zipExtension   = regexp.MustCompile(`(?i)\.zip$`)
	leadingNumbers = regexp.MustCompile(`^[\d -]+\b`)
	droppedWords   = regexp.MustCompile(`(?i)\b(STL|LYS|Pre-Supported|Supported|Unsupported)\b *`)
)

// suggestName turns a file name such as 1065_Princess.zip into Princess.
func suggestName(file string) string {
	full := zipExtension.ReplaceAllString(file, "")
	full = strings.ReplaceAll(full, "_", " ")

	name := leadingNumbers.ReplaceAllString(full, "")
	name = droppedWords.ReplaceAllString(name, "")
	name = strings.Trim(name, " -")
	if name == "" {
		return full
	}
	return name
}
