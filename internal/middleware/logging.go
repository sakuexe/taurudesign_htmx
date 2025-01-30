package middleware

import (
	"fmt"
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
      statusCode: http.StatusOK,
    }


		next.ServeHTTP(wrapped, r)
    
    // don't log requests to static files
    if (strings.Contains(r.URL.Path, "/static/")) {
      return
    }

		slog.Info(
			fmt.Sprintf("Request to endpoint: %s", r.URL.Path),
      "status", wrapped.statusCode,
			"method", r.Method,
			"elapsed_time_s", time.Since(start).Seconds(),
		)
	})
}
