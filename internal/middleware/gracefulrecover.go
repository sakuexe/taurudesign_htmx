package middleware

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/sakuexe/taurudesign/internal/httperrors"
	"github.com/sakuexe/taurudesign/internal/templates/errorpages"
)

func GracefulRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover();
			if rec == nil {
				return
			}

			statusCode := http.StatusInternalServerError
			slog.Error("encountered a server panic", "error", formatPanic(rec))

			w.WriteHeader(statusCode)
			component := errorpages.ServerError(statusCode, httperrors.DefaultServerErrorMessage)

			if err := component.Render(r.Context(), w); err != nil {
				slog.Error("could not render server error page", "error", err.Error())
				return
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func formatPanic(p any) string {
	switch value := p.(type) {
	case string:
		return value
	case error:
		return value.Error()
	default:
		return fmt.Sprintf("%v", value)
	}
}
