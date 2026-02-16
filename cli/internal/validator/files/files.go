package files

import (
	"os"
	"path/filepath"
	"strings"
)

// Checks if the file is from the given types
func TypeIsInList(filename string, types []string) bool {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(filename), "."))
	if ext == "" {
		return false
	}
	for _, t := range types {
		if ext == strings.ToLower(t) {
			return true
		}
	}
	return false
}

// Checks that the file for the given path exists
func Exists(p string) (bool, error) {
	_, err := os.Stat(p)
	if err != nil {
		return false, err
	}
	return true, nil
}
