package ingest

import (
	"regexp"
	"strings"
)

// In these patterns, (?i) ignores upper and lower case, and \b is where a word
// starts or ends.
var (
	zipExtension   = regexp.MustCompile(`(?i)\.zip$`)
	droppedWords   = regexp.MustCompile(`(?i)\b(STL|LYS|Pre-Supported|Supported|Unsupported)\b *`)
	emptyBrackets  = regexp.MustCompile(`\([ -]*\) *`)
	leadingNumbers = regexp.MustCompile(`^[\d -]+\b`)
)

// suggestName turns a file name such as 1065_Princess.zip into princess.
func suggestName(file string) string {
	full := zipExtension.ReplaceAllString(file, "")
	full = strings.ReplaceAll(full, "_", " ")

	// The words go first, because they can leave empty brackets behind, or a
	// number at the start.
	name := droppedWords.ReplaceAllString(full, "")
	name = emptyBrackets.ReplaceAllString(name, "")
	name = leadingNumbers.ReplaceAllString(name, "")
	name = strings.Trim(name, " -")
	if name == "" {
		name = full
	}
	return strings.ToLower(name) // the way it is saved
}
