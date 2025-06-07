package middleware

import (
	"fmt"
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

		// don't log htmx components
		if r.Header.Get("HX-Request") == "true" {
			return
		}

		// don't log dashboard GET requests
		if strings.HasPrefix(r.URL.Path, "/dashboard/") && r.Method == http.MethodGet {
			return
		}

		// log failed on non 200 and 300 codes
		if !strings.HasPrefix(strconv.Itoa(wrapped.statusCode), "2") && !strings.HasPrefix(strconv.Itoa(wrapped.statusCode), "3") {
			slog.Warn(
				fmt.Sprintf("❌ Request failed for %s", r.URL.Path),
				"path", r.URL.Path,
				"status", wrapped.statusCode,
				"method", r.Method,
				"duration", time.Since(start).String(),
			)
			return
		}

		slog.Info(
			fmt.Sprintf("Request for %s", r.URL.Path),
			"path", r.URL.Path,
			"status", wrapped.statusCode,
			"method", r.Method,
			"duration", time.Since(start).String(),
		)
	})
}
