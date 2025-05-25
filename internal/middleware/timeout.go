package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

const timeout = time.Second * 30

// handle long hanging requests
func Timeout(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// using the context package, it will also stop long running processes
		// like sql queries and whatnot
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()

		next.ServeHTTP(w, r.WithContext(ctx))

		if err := ctx.Err(); err != nil {
			slog.Error("request was timed out", "error", err.Error(), "timeout", timeout)
			w.WriteHeader(http.StatusGatewayTimeout)
		}
	})
}
