package handlers

import (
    "log/slog"
    "net/http"
    "time"

    "github.com/sakuexe/taurudesign/internal/middleware"
    database "github.com/sakuexe/taurudesign/internal/queries"
    "github.com/sakuexe/taurudesign/internal/templates"
    "github.com/sakuexe/taurudesign/internal/templates/works"
)

type WorkThumbnailError struct {
    StatusCode int
    Heading    string
    Message    string
}

// HTTP handler for the works page. It handles the base page
func WorksHandler(w http.ResponseWriter, r *http.Request) {
    layoutData := templates.LayoutData{}
    layoutData.New("Works", "Töitämme", "Taurudesign Oy")
    layoutData.ShowCta = true;
	layoutData.Seo = templates.SeoMetadata{
		Description: "Tutustu Taurudesignin aiempiin projekteihin! " +
		"Esittelemme asiakastöitämme, kuten prototyyppejä ja räätälöityjä " +
		"3D-tulosteita. Inspiroidu ja ota yhteyttä, niin toteutamme " +
		"ideasi yhdessä.",
		Keywords: []string{
			"Taurudesign",
			"3D-tulostus",
			"3D-mallinnus",
			"3D-tulosteita",
			"Töitämme",
		},
		CanIndex: true,
		CanFollow: true,
		PageUrl: "https://taurudesign.com/works/",
	}

    component := works.Index(&layoutData)
    component.Render(r.Context(), w)
}

func WorkThumbnailsHandler(w http.ResponseWriter, r *http.Request) {
    queries, ok := r.Context().Value(middleware.QueriesContextKey).(*database.Queries)
    if !ok {
        slog.Error("Could not get queries object from http.Request.Context")
        component := works.WorkThumbnailsError(500, "Virhe aikaisempia töitä haettaessa", "Tietokantaan ei saatu yhteyttä")
        component.Render(r.Context(), w)
        return
    }

    workThumbnails, err := queries.GetWorkThumbnails(r.Context(), 8)
    if err != nil {
        slog.Error("error fetching work thumbnails", "error", err)
        component := works.WorkThumbnailsError(500, "Virhe aikaisempia töitä haettaessa", "Töiden haku tietokannasta epäonnistui")
        component.Render(r.Context(), w)
        return
    }

    if len(workThumbnails) < 1 {
        component := works.WorkThumbnailsError(204, "Ei aikaisempia töitä tietokannassa", "Vielä...")
        component.Render(r.Context(), w)
        return
    }

    // simulate slow response times
    time.Sleep(3 * time.Second)

    component := works.WorkThumbnails(&workThumbnails)
    component.Render(r.Context(), w)
}
