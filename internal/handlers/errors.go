package handlers

import (
	"net/http"

	"github.com/sakuexe/taurudesign/internal/templates/errors"
)

func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusNotFound)

	component := errors.NotFound()
	component.Render(r.Context(), w)
}
