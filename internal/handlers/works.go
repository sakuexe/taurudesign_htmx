package handlers

import (
	"log/slog"
	"net/http"

	"github.com/sakuexe/taurudesign/internal/middleware"
	database "github.com/sakuexe/taurudesign/internal/queries"
	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/works"
)

// HTTP handler for the works page. It handles the base page
func WorksHandler(w http.ResponseWriter, r *http.Request) {
	layoutData := templates.LayoutData{}
	layoutData.New("Works", "Töitämme", "Taurudesign Oy")

	queries, ok := r.Context().Value(middleware.QueriesContextKey).(*database.Queries)
	if !ok {
		slog.Error("Could not get queries object from http.Request.Context")
		http.Error(w, "Error with the database connection", 500)
		return
	}

	workThumbnails, err := queries.GetWorkThumbnails(r.Context())
	if err != nil {
    slog.Error("error fetching work thumbnails", "error", err)
		NotFoundHandler(w, r)
		return
	}

	component := works.Index(&layoutData, &workThumbnails)
	component.Render(r.Context(), w)
}
