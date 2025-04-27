package security

// CSRF learning materials:
// https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html#signed-double-submit-cookie-recommended
// https://docs.djangoproject.com/en/5.1/ref/csrf/

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"
)

var (
	// SecretToken = "mcxDEK1RraGkuHVn6STOt-9OnOhRFC3l"
	SecretToken = os.Getenv("SECRET_TOKEN")
)

// sets the csrftoken cookie and returns the token
func SetCsrfToken(w *http.ResponseWriter) error {
	if SecretToken == "" {
		return errors.New("SECRET_TOKEN enviroment variable was not set")
	}
	_, isDevMode := os.LookupEnv("DEVELOPMENT")

	csrfToken, err := GenerateCsrfToken()
	if err != nil {
		slog.Error("Could not create csrf token for work page", "error", err)
		return errors.New("Could not &&&*generate csrf token")
	}

	// set the csrf token as the user's cookie
	csrfTokenCookie := http.Cookie{
		Name:     "csrftoken",
		Value:    csrfToken,
		HttpOnly: false,
		Expires:  time.Now().Add(12 * time.Hour),
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
		Secure:   !isDevMode, // set secure (https only) in prod, not in development
	}
	http.SetCookie(*w, &csrfTokenCookie)

	return nil
}

// generate a signed csrf token
func GenerateCsrfToken() (string, error) {
	randomSize := 8 // bytes
	// gather the values of the token
	timestamp := fmt.Sprint(time.Now().Unix())
	randomValue := make([]byte, randomSize)
	// generate a randomized byte array
	if _, err := rand.Read(randomValue); err != nil {
		return "", err
	}

	// create the token
	message := fmt.Sprintf("%d!%s!%d!%s", len(timestamp), timestamp, randomSize, randomValue)
	hmac := hmac.New(sha256.New, []byte(SecretToken))
	_, err := hmac.Write([]byte(message))
	if err != nil {
		return "", err
	}

	message = base64.StdEncoding.EncodeToString([]byte(message))
	signature := base64.StdEncoding.EncodeToString(hmac.Sum(nil))

	// use this pattern, so that there will be no need for server side state
	// because the signature is on the token for validation
	csrf := fmt.Sprintf("%s.%s", message, signature)

	return csrf, nil
}

// validate a csrf token by decryption
func ValidateCsrfToken(token string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return false
	}
	message, err := base64.StdEncoding.DecodeString(parts[0])
	if err != nil {
		return false
	}
	signature, err := base64.StdEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}

	// recompute the message
	h := hmac.New(sha256.New, []byte(SecretToken))
	h.Write([]byte(message))
	expectedSignature := h.Sum(nil)

	return hmac.Equal(expectedSignature, signature)
}
