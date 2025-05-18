// Package for all authentication related functionalities.
// It currently includes working with JWT tokens
package auth

import (
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/sakuexe/taurudesign/internal/security"
)

type CustomClaims struct {
    IsAdmin bool `json:"isAdmin"`
    jwt.RegisteredClaims
}

const (
	JwtCookieName = "kummelikultakuume"
    JwtExpirationTime = time.Minute * 30
	JWTAbsoluteExpirationTime = time.Hour * 8
    Issuer = "taurudesign oy"
    Audience = "taurudesign.com"
)

func GenerateJWT(userId string, isAdmin bool) (string, error) {
    claims := CustomClaims{
		isAdmin,
        jwt.RegisteredClaims{
            Issuer: Issuer,
			Subject: userId,
            Audience: jwt.ClaimStrings{Audience},
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(JwtExpirationTime)),
			NotBefore: jwt.NewNumericDate(time.Now()),
			IssuedAt: jwt.NewNumericDate(time.Now()),
			ID: uuid.NewString(),
        },
    }
	// send authentication token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// sign and encode the token
	return token.SignedString([]byte(security.SecretToken))
}

func SetJWT(w *http.ResponseWriter, jwt string) {
	var _, isDevMode = os.LookupEnv("DEVELOPMENT")

	// set the csrf token as the user's cookie
	jwtCookie := http.Cookie{
		Name:     JwtCookieName,
		Value:    jwt,
		HttpOnly: true,
		Expires:  time.Now().Add(JwtExpirationTime),
		SameSite: http.SameSiteStrictMode,
		Path:     "/",
		Secure:   !isDevMode, // dont use when in dev mode
	}
	http.SetCookie(*w, &jwtCookie)
}
