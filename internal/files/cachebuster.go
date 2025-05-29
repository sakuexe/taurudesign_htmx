package files

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"
	"time"
)

var (
	hashCache       = NewHashCache()
	cacheExpiration = time.Minute * 30
)

type HashEntry struct {
	Hash   string
	Expiry time.Time
}

type HashCache struct {
	Cache map[string]HashEntry
	Mutex *sync.RWMutex
}

func (c HashCache) Get(filepath string) (HashEntry, bool) {
	// only lock the reads for the duration of the get
	c.Mutex.RLock()
	defer c.Mutex.RUnlock()

	cacheHit, ok := c.Cache[filepath]

	if ok && cacheHit.Expiry.UTC().Unix() < time.Now().UTC().Unix() {
		delete(c.Cache, filepath)
		return HashEntry{}, false
	}

	return cacheHit, ok
}

func (c HashCache) Set(filepath string) string {
	// lock the reads and writes for the duration of the set
	c.Mutex.Lock()
	defer c.Mutex.Unlock()

	hash, err := hashFile(filepath)
	if err != nil {
		slog.Error("could not generate file hash", "error", err.Error(), "filepath", filepath)
		return "hasherror"
	}

	c.Cache[filepath] = HashEntry{hash, time.Now().Add(cacheExpiration)}
	return hash
}

func NewHashCache() *HashCache {
	newCache := HashCache{}
	newCache.Cache = make(map[string]HashEntry)
	newCache.Mutex = &sync.RWMutex{}
	return &newCache
}

// Returns the url with a version query parameter
// based on the file contents. This can then be used
// as a cache buster when files change
func AppendVersion(filepath string) string {
	// check the cache for the file hash
	cachedHash, isInCache := hashCache.Get(filepath)
	if isInCache {
		return fmt.Sprintf("%s?v=%s", filepath, cachedHash)
	}

	// store in cache
	hash := hashCache.Set(filepath)
	return fmt.Sprintf("%s?v=%s", filepath, hash)
}

func hashFile(path string) (string, error) {
	if StaticDirectory == nil {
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
