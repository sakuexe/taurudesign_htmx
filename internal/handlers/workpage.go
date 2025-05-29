package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	database "github.com/sakuexe/taurudesign/db/generated"
	"github.com/sakuexe/taurudesign/internal/httperrors"
	"github.com/sakuexe/taurudesign/internal/middleware"
	"github.com/sakuexe/taurudesign/internal/security"
	"github.com/sakuexe/taurudesign/internal/templates"
	workpage "github.com/sakuexe/taurudesign/internal/templates/work_page"
	"github.com/sakuexe/taurudesign/internal/templates/works"
)

func getId(r *http.Request) int64 {
	id := r.PathValue("id") // get the variable from url
	if id == "" {
		return 0
	}
	intId, err := strconv.ParseInt(id, 0, 64)
	if err != nil {
		slog.Error("Error converting id to int", "id", id, "error", err)
		return 0
	}
	return intId
}

func createDescriptionPreview(description string) string {
	if len(description) < 150 {
		return description
	}

	return fmt.Sprintf("%s...", description[:150])
}

// HTTP handler for a specific work. Chosen by the path url named 'id'
func WorkPageHandler(w http.ResponseWriter, r *http.Request) error {
	layoutData := templates.LayoutData{}
	layoutData.New("Work", "Töitämme", "Taurudesign Oy")
	layoutData.ShowCta = true

	id := getId(r)

	queries, ok := r.Context().Value(middleware.QueriesContextKey).(*database.Queries)
	if !ok {
		return httperrors.NewHttpError(http.StatusInternalServerError, "Could not get queries object from http.Request.Context", "Tietokantaan ei saatu yhteyttä", nil)
	}

	priorWork, err := queries.GetWork(r.Context(), id)
	if err != nil {
		errMessage := fmt.Sprintf("Error fetching prior works: %s", err.Error())
		return httperrors.NewHttpError(http.StatusNotFound, errMessage, "Etsimääsi työtä ei ole olemassa", nil)
	}

	workImages, err := queries.GetWorkImages(r.Context(), id)
	if err != nil {
		errMessage := fmt.Sprintf("Error fetching work images: %s", err.Error())
		return httperrors.NewHttpError(http.StatusNotFound, errMessage, "Etsimääsi työtä ei ole olemassa", nil)
	}

	work := workpage.PriorWork{
		Id:          int(priorWork.WorkID),
		Name:        priorWork.Name,
		Description: priorWork.Description,
		Material:    priorWork.Material,
		Size:        priorWork.Size.String,
		Price:       priorWork.Price.Float64,
		ModelUrl:    priorWork.ModelUrl.String,
		ModelColor:  priorWork.ModelColor.String,
		ImageUrls:   workImages,
	}

	err = security.SetCsrfToken(&w)
	if err != nil {
		return httperrors.NewHttpError(http.StatusInternalServerError, err.Error(), "", nil)
	}

	layoutData.Title = priorWork.Name
	layoutData.Seo = templates.SeoMetadata{
		Description: createDescriptionPreview(priorWork.Description),
		Keywords: []string{
			"Taurudesign",
			priorWork.Name,
			priorWork.Material,
			"3D-tulostus",
			"Töitämme",
		},
		CanIndex:  true,
		CanFollow: true,
		PageUrl:   fmt.Sprintf("/works/%d", priorWork.WorkID),
	}

	pageData := workpage.WorkPageData{
		PriorWork: work,
		Form: workpage.InterestFormData{
			Id: work.Id,
		},
	}

	component := workpage.Index(&layoutData, &pageData)
	return component.Render(r.Context(), w)
}

func AdditionalWorksHandler(w http.ResponseWriter, r *http.Request) error {
	id := getId(r)

	queries, ok := r.Context().Value(middleware.QueriesContextKey).(*database.Queries)
	if !ok {
        component := works.WorkThumbnailsError(http.StatusServiceUnavailable, "Virhe aikaisempia töitä haettaessa", "Tietokantaan ei saatu yhteyttä")
		return httperrors.NewHttpError(http.StatusServiceUnavailable, "Could not get queries object from http.Request.Context", "", component)
	}

	params := database.GetAdditionalWorkThumbnailsParams{
		WorkID: id,
		Limit:  4,
	}

	workThumbnails, err := queries.GetAdditionalWorkThumbnails(r.Context(), params)
	if err != nil {
		errMessage := fmt.Sprintf("error fetching work thumbnails: %s", err.Error())
		component := works.WorkThumbnailsError(http.StatusServiceUnavailable, "Virhe aikaisempia töitä haettaessa", "Töiden haku tietokannasta epäonnistui")
		return httperrors.NewHttpError(http.StatusServiceUnavailable, errMessage, "", component)
	}

	if len(workThumbnails) < 1 {
		component := works.WorkThumbnailsError(http.StatusNoContent, "Ei muita töitä tietokannassa", "Vielä...")
		return component.Render(r.Context(), w)
	}

	component := workpage.AdditionalWorks(&workThumbnails)
	return component.Render(r.Context(), w)
}
