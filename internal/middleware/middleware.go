package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type Middleware func(http.Handler) http.Handler

func CreateStack(xs ...Middleware) Middleware {
  return func(next http.Handler) http.Handler {
    for _, mw := range xs {
      next = mw(next)
    }
    return next
  }
}

type wrappedWriter struct {
  http.ResponseWriter
  statusCode int
}

func (w *wrappedWriter) WriteHeader(statusCode int) {
  w.ResponseWriter.WriteHeader(statusCode)
  w.statusCode = statusCode
}

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

    wrapped := &wrappedWriter{
      ResponseWriter: w,
      statusCode: http.StatusOK,
    }

		next.ServeHTTP(wrapped, r)
    
    // avoid loggin static files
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
