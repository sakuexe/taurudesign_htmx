package middleware

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/sakuexe/taurudesign/internal/security"
)

func Csrf(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wrapped := &wrappedWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

    if !validateOrigin(r) {
      http.Error(wrapped, "Forbidden", 403)
      return
    }
    if !validateCsrfRequest(r) {
      http.Error(wrapped, "Forbidden", 403)
      return
    }

		next.ServeHTTP(wrapped, r)
	})
}

func validateOrigin(r *http.Request) bool {
	// check for same origin headers
	allowedOrigin := "http://localhost:8080"
	referer := r.Header.Get("Referer")
	origin := r.Header.Get("Origin")

	if referer != "" && !strings.HasPrefix(referer, allowedOrigin) {
		slog.Warn("Invalid Referer header", "referer", referer, "ip", r.RemoteAddr)
		return false
	}

	if origin != "" && origin != allowedOrigin {
		slog.Warn("Invalid Origin header", "origin", origin, "ip", r.RemoteAddr)
		return false
	}
	return true
}

func validateCsrfRequest(r *http.Request) bool {
	// get the first csrf token (the cookie)
	cookieToken, err := r.Cookie("csrftoken")
	if err != nil {
		slog.Warn("`csrftoken` cookie not found", "ip", r.RemoteAddr)
		return false
	}

	// get the second csrf token (in this case the form value)
	r.ParseForm()
	requestToken := r.PostFormValue("csrftoken")
	if requestToken == "" {
		slog.Warn("CSRF request token not found in form data", "ip", r.RemoteAddr)
		return false
	}

	// check that the csrf tokens match
	if cookieToken.Value != requestToken {
		slog.Warn("CSRF tokens did not match", "cookieToken", cookieToken, "requestToken", requestToken, "ip", r.RemoteAddr)
		return false
	}

	if !security.ValidateCsrfToken(requestToken) {
		slog.Warn("CSRF request token was not valid", "ip", r.RemoteAddr)
		return false
	}
  return true
}
