package ui

import "embed"

// StaticFiles holds the built React SPA. Populated at compile time by go:embed.
//
//go:embed dist
var StaticFiles embed.FS
