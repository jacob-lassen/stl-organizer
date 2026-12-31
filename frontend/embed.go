// Package frontend holds the built Svelte page, so it ends up inside the .exe.
package frontend

import "embed"

//go:embed dist
var Files embed.FS
