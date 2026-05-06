// Package macbroom holds embedded frontend assets at module root.
// Put here because //go:embed paths are relative to the source file
// and the web/dist directory lives at the module root.
package macbroom

import "embed"

//go:embed all:web/dist
var Frontend embed.FS
