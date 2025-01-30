package security

import (
	"crypto/aes"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"log/slog"
)

// TODO: generate a new one and move it to .env for production
const (
	SecretToken = "mcxDEK1RraGkuHVn6STOt-9OnOhRFC3l"
)

// generate a csrf token that's n bytes in size
func GenerateCsrfToken(size int) (string, error) {
	if size < 16 {
		return "", errors.New("CSRF token must be at least 16 bytes long")
	}

	token := make([]byte, size)
	// generate a randomized byte array
	if _, err := rand.Read(token); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(token), nil
}

// compare two csrf tokens
func CompareCsrfTokens(cookieToken, encryptedToken string) bool {
	encryptedCookie, err := EncryptCsrfToken(cookieToken)
	if err != nil {
		slog.Error("Error encrypting csrf cookie", "error", err)
		return false
	}
	comparison := subtle.ConstantTimeCompare([]byte(encryptedCookie), []byte(encryptedToken))
	return comparison == 1
}

func EncryptCsrfToken(token string) (string, error) {
	block, err := aes.NewCipher([]byte(SecretToken))
	if err != nil {
		return "", err
	}
	cipherText := make([]byte, len(token))
	block.Encrypt(cipherText, []byte(token))

	return string(cipherText), nil
}
