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

		// check for same origin headers
		allowedOrigin := "http://localhost:8080"
		referer := r.Header.Get("Referer")
		origin := r.Header.Get("Origin")

		if referer != "" && !strings.HasPrefix(referer, allowedOrigin) {
			slog.Warn("Invalid Referer header", "referer", referer)
			w.WriteHeader(403)
			return
		}

		if origin != "" && origin != allowedOrigin {
			slog.Warn("Invalid Origin header", "origin", origin)
			w.WriteHeader(403)
			return
		}

		// get the first csrf token (the cookie)
		cookieToken, err := r.Cookie("csrftoken")
		if err != nil {
			slog.Warn("`csrftoken` cookie not found")
			w.WriteHeader(403)
			return
		}

		// get the second csrf token (in this case the form value)
		r.ParseForm()
		comparisonToken := r.PostFormValue("csrftoken")
		if comparisonToken == "" {
			slog.Warn("CSRF comparison token not found in form data")
			w.WriteHeader(403)
			return
		}

		if !security.CompareCsrfTokens(cookieToken.Value, comparisonToken) {
			slog.Warn("csrf tokens did not match", "cookie", cookieToken.Value, "comparison", comparisonToken)
			w.WriteHeader(403)
			return
		}

		next.ServeHTTP(wrapped, r)
	})
}
