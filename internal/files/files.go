package files

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
)

// Checks if the file with given url exists
//
// url should be from the perspective of the root
// of the project. Example: "/static/images/cool.webp"
func DoesFileExist(url string) bool {
	basepath, err := os.Getwd()
	if err != nil {
		slog.Error("Could not get working directory with `os.Getwd()`", "error", err)
		return false
	}
	filepath := filepath.Join(basepath, url)

	info, err := os.Stat(filepath)
	if err != nil {
		slog.Debug(fmt.Sprintf("No file was found with path '%s'", filepath), "error", err)
		// file was not in fact found
		return false
	}
	// make sure to check for if the url is a folder
	return !info.IsDir()
}

// Checks if the folder within given url exists
//
// url should be from the perspective of the root
// of the project. Example: "/static/images/cool_pics"
func DoesFolderExist(url string) bool {
	basepath, err := os.Getwd()
	if err != nil {
		slog.Error("Could not get working directory with `os.Getwd()`", "error", err)
		return false
	}
	filepath := filepath.Join(basepath, url)

	info, err := os.Stat(filepath)
	if err != nil {
		slog.Debug(fmt.Sprintf("No file was found with path '%s'", filepath), "error", err)
		// file was not in fact found
		return false
	}
	// make sure to check for if the url is a folder
	return info.IsDir()
}
