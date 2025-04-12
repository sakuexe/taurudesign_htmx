package auth

import (
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	database "github.com/sakuexe/taurudesign/internal/queries"
	"github.com/sakuexe/taurudesign/internal/security"
	_ "modernc.org/sqlite"
)

type CustomClaims struct {
	UserId uint8 `json:"userId"`
    IsAdmin bool `json:"isAdmin"`
    jwt.RegisteredClaims
}

const (
    JwtExpirationTime = time.Minute * 30
    Issuer = "taurudesign oy"
    Audience = "taurudesign.com"
)

var _, IsDevMode = os.LookupEnv("DEVELOPMENT")

func GenerateJWT(user database.User) (string, error) {
    claims := CustomClaims{
        uint8(user.UserID),
        user.IsAdmin,
        jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(JwtExpirationTime)),
            Issuer: Issuer,
            Audience: jwt.ClaimStrings{Audience},
        },
    }
	// send authentication token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// sign and encode the token
	return token.SignedString([]byte(security.SecretToken))
}

func SetJWT(w *http.ResponseWriter, jwt string) {
	// set the csrf token as the user's cookie
	jwtCookie := http.Cookie{
		Name:     "auth",
		Value:    jwt,
		HttpOnly: true,
		Expires:  time.Now().Add(JwtExpirationTime),
		SameSite: http.SameSiteStrictMode,
		Path:     "/",
		Secure:   !IsDevMode, // dont use when in dev mode
	}
	http.SetCookie(*w, &jwtCookie)
}
