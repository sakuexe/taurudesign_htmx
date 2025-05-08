package middleware

import (
	"net/http"
	"time"
)

// handle long hanging requests
// this could be improved in the future, since the TimeoutHandler
// is quite limited and I cannot log anything for example
func Timeout(duration time.Duration) Middleware {
	return func(next http.Handler) http.Handler {
		return http.TimeoutHandler(next, duration, "Request timed out")
	}
}
