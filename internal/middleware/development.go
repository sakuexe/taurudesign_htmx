package middleware

import (
	"net/http"
	"os"
)

func Caching(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		_, isDev := os.LookupEnv("DEVELOPMENT")
		if isDev {
			// if in development mode, add no cache headers
      // this is done because sometimes the static files like css,
      // do not want to show newest changes even with browser cache off
			w.Header().Add("Cache-Control", "no-cache, no-store, must-revalidate")
		}

		next.ServeHTTP(w, r)
	})
}
