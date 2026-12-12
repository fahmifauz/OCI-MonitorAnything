package webui

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var rawFS embed.FS

// DistFS returns the embedded frontend dist filesystem (index.html + assets/*).
func DistFS() (fs.FS, error) {
	return fs.Sub(rawFS, "dist")
}
