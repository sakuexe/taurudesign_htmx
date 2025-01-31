package middleware

import (
	"log/slog"
	"net/http"
	"os"
	"slices"
	"strings"

	"github.com/sakuexe/taurudesign/internal/security"
)

var allowedOrigins []string

func init() {
	originsEnv := os.Getenv("ALLOWED_ORIGINS")
	if originsEnv == "" {
		panic("environment variable ALLOWED_ORIGINS not found")
	}
	allowedOrigins = strings.Split(originsEnv, " ")
}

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
	referer := r.Header.Get("Referer")
	origin := r.Header.Get("Origin")

  // empty refer or origin headers
	if referer == "" || origin == "" {
		slog.Warn(
			"Referer- and/or Origin-header not found",
			"referer", referer,
      "origin", origin,
		)
		return false
  }

  // check if referer is found within one of the allowed origins
  var originHits int8 = 0
  for _, allowedOrigin := range allowedOrigins {
    if strings.HasPrefix(referer, allowedOrigin) {
      originHits++
    }
  }
  if originHits == 0 {
		slog.Warn("Invalid Referer header", "referer", referer)
		return false
  }

  // check for origin in allowedOrigins
	if !slices.Contains(allowedOrigins, origin) {
		slog.Warn(
			"Origin header value not found in ALLOWED_ORIGINS environment variable",
			"origin", origin,
			"ALLOWED_ORIGINS", os.Getenv("ALLOWED_ORIGINS"),
		)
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
