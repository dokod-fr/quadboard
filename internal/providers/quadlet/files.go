package quadlet

import (
	"path/filepath"
	"strings"
)

func isDropIn(path string) bool {
	return strings.Contains(path, ".container.d")
}

func isTemplate(path string) bool {
	return strings.Contains(filepath.Base(path), "@.")
}
