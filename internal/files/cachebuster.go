package files

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"os"
)

func fileHash(path string) (string, error) {
	rootDir, err := os.OpenRoot("static")

    file, err := rootDir.Open(path)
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

func VersionedUrl(filepath string) string {
    hash, err := fileHash(filepath)
    if err != nil {
        return filepath
    }
    return fmt.Sprintf("%s?v=%s", filepath, hash[:12])
}
