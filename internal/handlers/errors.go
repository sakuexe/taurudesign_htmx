package handlers

import (
	"log/slog"
	"net/http"

	"github.com/sakuexe/taurudesign/internal/templates/errorpages"
)

func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusNotFound)

	component := errorpages.NotFound()
	err := component.Render(r.Context(), w)
	if err != nil {
		slog.Error("could not render 404 error page", "error", err.Error())
		return
	}
}
