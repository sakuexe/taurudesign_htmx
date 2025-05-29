package middleware

import (
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/sakuexe/taurudesign/internal/auth"
	"github.com/sakuexe/taurudesign/internal/security"
)

func Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		clientIP := getClientIP(r)

        // check for the cookie
        authCookie, err := r.Cookie(auth.JwtCookieName)
        if err != nil {
            slog.Warn("Could not find authentication cookie", "error", err.Error(), "path", r.URL.Path, "ip", clientIP)
            http.Redirect(w, r, fmt.Sprintf("/login?redirect=%s", r.RequestURI), http.StatusFound)
            return
        }

        token, err := jwt.ParseWithClaims(authCookie.Value, &auth.CustomClaims{}, func(token *jwt.Token) (any, error) {
            return []byte(security.SecretToken), nil
        }, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
        if err != nil {
            slog.Warn("Could not parse the jwt token from auth cookie", "error", err.Error())
            http.Redirect(w, r, fmt.Sprintf("/login?redirect=%s", r.RequestURI), http.StatusFound)
            return
        }

        claims, ok := token.Claims.(*auth.CustomClaims) 
        if !ok {
            slog.Error("Could not typecast token claims")
            http.Redirect(w, r, "/login?error=internalservererror", http.StatusFound)
            return
        }

        // validate the expiry
        expirationTime, err := claims.GetExpirationTime()
        if err != nil {
            slog.Debug("No expiration time was found in claims", "error", err.Error(), "path", r.URL.Path, "ip", clientIP)
            http.Redirect(w, r, "/login", http.StatusFound)
            return
        }

        if expirationTime.Unix() < time.Now().Unix() {
            slog.Debug("Token has expired", "path", r.URL.Path)
            http.Redirect(w, r, "/login", http.StatusFound)
            return
        }

		// validate the absolute expiry time
        absoluteExpirationTime, err := claims.GetIssuedAt()
        if err != nil {
            slog.Debug("Absolute expiration time was not found in claims", "error", err.Error(), "path", r.URL.Path)
            http.Redirect(w, r, "/login", http.StatusFound)
            return
        }

        if absoluteExpirationTime.Add(auth.JWTAbsoluteExpirationTime).Unix() < time.Now().Unix() {
            slog.Debug("Token's absolute time has expired", "path", r.URL.Path)
            http.Redirect(w, r, "/login", http.StatusFound)
            return
        }

        issuer, err := claims.GetIssuer()
        if err != nil {
            slog.Warn("Could not find issuer in token", "error", err.Error(), "path", r.URL.Path, "ip", clientIP)
            http.Redirect(w, r, "/login", http.StatusFound)
            return
        }

        if (issuer != auth.Issuer) {
            slog.Info("Issuers did not match", "expectedIssuer", auth.Issuer, "tokenIssuer", issuer, "path", r.URL.Path, "ip", clientIP)
            http.Redirect(w, r, "/login", http.StatusFound)
        }

        audience, err := claims.GetAudience()
        if err != nil {
            slog.Warn("Could not find audience in token", "error", err.Error(), "path", r.URL.Path, "ip", clientIP)
            http.Redirect(w, r, "/login", http.StatusFound)
            return
        }

        if (!slices.Contains(audience, auth.Audience)) {
            slog.Info("Audiences did not match", "expectedAudience", auth.Audience, "tokenAudience", audience, "path", r.URL.Path, "ip", clientIP)
            http.Redirect(w, r, "/login", http.StatusFound)
        }

		// refresh the token on successful authentication
		// this way the user stays logged in if they are active
		newToken, err := auth.GenerateJWT(claims.Subject, claims.IsAdmin)
		if err != nil {
			slog.Error("Could not refresh JWT token", "error", err.Error())
		}
		auth.SetJWT(&w, newToken)

        // continue
		next.ServeHTTP(w, r)
	})
}

func getClientIP(r *http.Request) string {
    // 1. Prefer Cloudflare's header if it exists
    if ip := r.Header.Get("CF-Connecting-IP"); ip != "" {
        return ip
    }

    // 2. Fall back to X-Forwarded-For
    if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
        // In case of multiple IPs, the first is the original client
        ips := strings.Split(ip, ",")
        if len(ips) > 0 {
            return strings.TrimSpace(ips[0])
        }
    }

    // 3. Fallback to the direct RemoteAddr
    ip, _, err := net.SplitHostPort(r.RemoteAddr)
    if err != nil {
        return r.RemoteAddr
    }

    return ip
}

