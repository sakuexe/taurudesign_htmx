package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/sakuexe/taurudesign/internal/middleware"
	"github.com/sakuexe/taurudesign/internal/security"
)

var (
	csrfHandler = middleware.Csrf(dummyHandler())
	csrfCookie http.Cookie
)

func init() {
	csrfToken, err := security.GenerateCsrfToken()
	if err != nil {
		panic(err.Error())
	}

	// set the csrf token as the user's cookie
	csrfCookie = http.Cookie{
		Name:     "csrftoken",
		Value:    csrfToken,
		HttpOnly: false,
		Expires:  time.Now().Add(12 * time.Hour),
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
	}
}

// handler for testing (only returns 200)
func dummyHandler() http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
}

// Test case: Missing CSRF token and the cookie
func TestEmptyCSRF(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.Header.Add("Origin", "http://localhost:8080")
	req.Header.Add("Referer", "http://localhost:8080")

	w := httptest.NewRecorder()
	csrfHandler.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected status %d, got %d", http.StatusForbidden, w.Code)
	}
}

// Test case: Missing only the CSRF token
func TestMissingCSRFHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.Header.Add("Origin", "http://localhost:8080")
	req.Header.Add("Referer", "http://localhost:8080")
	req.AddCookie(&csrfCookie)

	w := httptest.NewRecorder()
	csrfHandler.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected status %d, got %d", http.StatusForbidden, w.Code)
	}
}

// Test case: Invalid CSRF token
func TestInvalidCSRF(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.Header.Set("X-CSRF-Token", "bad_token")
	req.Header.Add("Origin", "http://localhost:8080")
	req.Header.Add("Referer", "http://localhost:8080")
	req.AddCookie(&csrfCookie)

	w := httptest.NewRecorder()
	csrfHandler.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected status %d, got %d", http.StatusForbidden, w.Code)
	}
}

// Test case: Valid CSRF token and cookie
func TestValidCSRF(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.Header.Add("Origin", "http://localhost:8080")
	req.Header.Add("Referer", "http://localhost:8080")
	req.Header.Set("X-CSRF-Token", csrfCookie.Value)
	req.AddCookie(&csrfCookie)

	w := httptest.NewRecorder()
	csrfHandler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, w.Code)
	}
}

