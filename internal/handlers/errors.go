package handlers

import (
	"log/slog"
	"net/http"

	"github.com/sakuexe/taurudesign/internal/templates/errors"
)

func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusNotFound)

	component := errors.NotFound()
	err := component.Render(r.Context(), w)
	if err != nil {
		slog.Error("could not render 404 error page", "error", err.Error())
		return
	}
}

func RenderServerError(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusInternalServerError)

	component := errors.ServerError(http.StatusInternalServerError)
	err := component.Render(r.Context(), w)
	if err != nil {
		slog.Error("could not render server error page", "error", err.Error())
		return
	}
}
