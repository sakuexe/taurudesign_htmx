package middleware

import (
	"log/slog"
	"net/http"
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
		if strings.Contains(r.URL.Path, "/static/") {
			return
		}

		// log failed requests with a higher level
		if wrapped.statusCode != 200 {
			slog.Warn(
				"Request failed",
				"path", r.URL.Path,
				"status", wrapped.statusCode,
				"method", r.Method,
				"elapsed_time_s", time.Since(start).Seconds(),
			)
			return
		}

		slog.Info(
			"Request recieved",
			"path", r.URL.Path,
			"status", wrapped.statusCode,
			"method", r.Method,
			"elapsed_time_s", time.Since(start).Seconds(),
		)
	})
}
