package files

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"
)

var (
	cacheExpiry = time.Hour * 8
	hashCache   = map[string]HashCacheEntry{}
)

type HashCacheEntry struct {
	Filepath   string
	Hash       string
	// this is here in case I place a file without
	// rebuilding the program...
	ValidUntil time.Time
}

func (e HashCacheEntry) CheckExpiry() bool {
	if e.ValidUntil.Unix() > time.Now().Unix() {
		return true
	}
	// remove element from the cache after check
	defer delete(hashCache, e.Filepath)

	return false
}

// Returns the url with a version query parameter
// based on the file contents. This can then be used
// as a cache buster when files change
func VersionedUrl(filepath string) string {
	cachedHash, isInCache := hashCache[filepath]
	if isInCache && cachedHash.CheckExpiry() {
		return fmt.Sprintf("%s?v=%s", filepath, cachedHash.Hash[:12])
	}

	hash, err := fileHash(filepath)
	if err != nil {
		return filepath
	}

	// store in cache
	hashCache[filepath] = HashCacheEntry{filepath, hash, time.Now().Add(cacheExpiry)}
	return fmt.Sprintf("%s?v=%s", filepath, hash[:12])
}

func fileHash(path string) (string, error) {
	if (StaticDirectory == nil) {
		return "", errors.New("static folder is not set")
	}

	path = strings.TrimPrefix(path, "/static/")

	file, err := StaticDirectory.Open(path)
	if err != nil {
		slog.Error("could not open file from the static folder", "error", err.Error(), "file", path)
		return "", err
	}
	defer file.Close()

	hasher := sha256.New()

	if _, err := io.Copy(hasher, file); err != nil {
		slog.Error("error while io.Copying file", "error", err.Error(), "file", path)
		return "", err
	}

	return hex.EncodeToString(hasher.Sum(nil)), nil
}
