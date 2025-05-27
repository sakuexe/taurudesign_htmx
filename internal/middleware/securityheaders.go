package middleware

import (
	"net/http"
	"os"
)

// https://medium.com/@bpschorr/adding-a-csp-to-your-web-app-3a74f15120e6
const cspPolicy = "default-src 'none';" +
	// connection restricts the URLS which can be loaded using scripts
	"connect-src 'self' https://*.taurudesign.com;" +
	// the unsafe-inline should be removed, but it breaks shit, so fuck it for now
	"script-src 'unsafe-inline' 'self' https://cdn.jsdelivr.net;" +
	"style-src 'unsafe-inline' 'self';" +
	// only allow own images and images with https
	"img-src 'self' https://*;" +
	// iframes and form submissions
	"frame-ancestors 'none'; form-action 'self';" +
	"object-src 'none';"

func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Content Security Policy (CSP)
		w.Header().Set("Content-Security-Policy", cspPolicy)
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-site")

		// device permissions
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")

		// HSTS with the duration of 1 year (only for production!)
		_, isDev := os.LookupEnv("DEVELOPMENT"); if !isDev {
			w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")
		}

		next.ServeHTTP(w, r)
	})
}
