package httperrors

import (
	"net/http"

	"github.com/sakuexe/taurudesign/internal/templates/errorpages"
)

func RenderServerError(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusNotFound)

	component := errorpages.NotFound()
	component.Render(r.Context(), w)
}
