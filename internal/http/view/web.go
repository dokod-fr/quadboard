package view

import (
	"embed"
	"io/fs"
)

// dist is written by the Vite build (web/). In Git it only holds a .gitkeep:
// without a frontend build, the binary compiles but serves no page.
//
//go:embed all:dist
var files embed.FS

// FS returns the built frontend: index.html and assets/.
func FS() fs.FS {
	sub, err := fs.Sub(files, "dist")
	if err != nil {
		// Cannot happen: "dist" is embedded above.
		panic(err)
	}
	return sub
}
