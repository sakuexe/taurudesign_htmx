package security

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
)

// generate a csrf token that's n bytes in size
func GenerateCsrfToken(size int) (string, error) {
  token := make([]byte, size)
  // generate a randomized byte array
  if _, err := rand.Read(token); err != nil {
    return "", err
  }
  return base64.StdEncoding.EncodeToString(token), nil
}

// compare two csrf tokens
func CompareCsrfTokens(firstToken, secondToken string) bool {
  comparison := subtle.ConstantTimeCompare([]byte(firstToken), []byte(secondToken))
  return comparison == 1
}
