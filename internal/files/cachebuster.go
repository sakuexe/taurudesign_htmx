package files

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"

	"github.com/sakuexe/taurudesign/assets"
)

var (
	hashCache = NewHashCache()
)

type HashCache struct {
	Cache map[string]string
	Mutex *sync.RWMutex
}

func (c HashCache) Get(filepath string) (string, bool) {
	// only lock the reads for the duration of the get
	// we need locks because the map is updated more than once,
	// so that there are no overlapping writes (bad!)
	c.Mutex.RLock()
	defer c.Mutex.RUnlock()

	cacheHit, ok := c.Cache[filepath]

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

	c.Cache[filepath] = hash
	return hash
}

func NewHashCache() *HashCache {
	newCache := HashCache{}
	newCache.Cache = make(map[string]string)
	newCache.Mutex = &sync.RWMutex{}
	return &newCache
}

// Returns the url with a version query parameter
// based on the file contents. This can then be used
// as a cache buster when files change
func AppendVersion(filepath string) string {
	// check the cache for the file hash
	hash, isInCache := hashCache.Get(filepath)
	if isInCache {
		return fmt.Sprintf("%s?v=%s", filepath, hash)
	}

	// store in cache
	hash = hashCache.Set(filepath)
	return fmt.Sprintf("%s?v=%s", filepath, hash)
}

func hashFile(path string) (string, error) {
	path = strings.TrimPrefix(path, "/")

	file, err := assets.StaticDir.Open(path)
	if err != nil {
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
