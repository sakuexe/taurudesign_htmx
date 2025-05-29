package handlers

import (
	"fmt"
	"net/http"

	database "github.com/sakuexe/taurudesign/db/generated"
	"github.com/sakuexe/taurudesign/internal/httperrors"
	"github.com/sakuexe/taurudesign/internal/middleware"
	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/works"
)

type WorkThumbnailError struct {
    StatusCode int
    Heading    string
    Message    string
}

// HTTP handler for the works page. It handles the base page
func WorksHandler(w http.ResponseWriter, r *http.Request) error {
    layoutData := templates.LayoutData{}
	layoutData.New("Töitämme", "Töitämme", "Taurudesign Oy")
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
		PageUrl: "/works/",
	}

    component := works.Index(&layoutData)
    return component.Render(r.Context(), w)
}

func WorkThumbnailsHandler(w http.ResponseWriter, r *http.Request) error {
    queries, ok := r.Context().Value(middleware.QueriesContextKey).(*database.Queries)
    if !ok {
        component := works.WorkThumbnailsError(http.StatusServiceUnavailable, "Virhe aikaisempia töitä haettaessa", "Tietokantaan ei saatu yhteyttä")
		return httperrors.NewHttpError(http.StatusServiceUnavailable, "Could not get queries object from http.Request.Context", "", component)
    }

    workThumbnails, err := queries.GetWorkThumbnails(r.Context(), 8)
    if err != nil {
        component := works.WorkThumbnailsError(http.StatusServiceUnavailable, "Virhe aikaisempia töitä haettaessa", "Töiden haku tietokannasta epäonnistui")
		errMessage := fmt.Sprintf("error fetching work thumbnails: %s", err.Error())
		return httperrors.NewHttpError(http.StatusServiceUnavailable, errMessage, "", component)
    }

    if len(workThumbnails) < 1 {
        component := works.WorkThumbnailsPlaceholder()
        component.Render(r.Context(), w)
        return nil
    }

    component := works.WorkThumbnails(&workThumbnails)
    return component.Render(r.Context(), w)
}
