package web

import (
	"embed"
	"fmt"
	"io/fs"
)

// embeddedAssets contains every template and browser asset required by the
// web application.
//
// This means that all resources are compiled inside the binary and
// we don't need a separate assets folder
//
//go:embed static
var embeddedAssets embed.FS

// staticFileSystem returns the embedded static asset subtree.
func staticFileSystem() (fs.FS, error) {
	staticFiles, err := fs.Sub(embeddedAssets, "static")
	if err != nil {
		return nil, fmt.Errorf("create static file system: %w", err)
	}

	return staticFiles, nil
}
