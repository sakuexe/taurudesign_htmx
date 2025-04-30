package middleware

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		wrapped := &wrappedWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		next.ServeHTTP(wrapped, r)

		// don't log requests to static files
		if strings.HasPrefix(r.URL.Path, "/static/") {
			return
		}

		// log failed on non 200 and 300 codes
		if strings.HasPrefix(strconv.Itoa(wrapped.statusCode), "2") && strings.HasPrefix(strconv.Itoa(wrapped.statusCode), "3") {
			slog.Warn(
				"Request failed",
				"path", r.URL.Path,
				"status", wrapped.statusCode,
				"method", r.Method,
				"duration", time.Since(start).String(),
			)
			return
		}

		slog.Info(
			"Request recieved",
			"path", r.URL.Path,
			"status", wrapped.statusCode,
			"method", r.Method,
			"duration", time.Since(start).String(),
		)
	})
}
