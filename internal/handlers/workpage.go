package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/sakuexe/taurudesign/internal/middleware"
	database "github.com/sakuexe/taurudesign/internal/queries"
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
func WorkPageHandler(w http.ResponseWriter, r *http.Request) {
	layoutData := templates.LayoutData{}
	layoutData.New("Work", "Töitämme", "Taurudesign Oy")
	layoutData.ShowCta = true

	id := getId(r)

	queries, ok := r.Context().Value(middleware.QueriesContextKey).(*database.Queries)
	if !ok {
		slog.Error("Could not get queries object from http.Request.Context")
		http.Error(w, "Error with the database connection", 500)
		return
	}

	priorWork, err := queries.GetWork(r.Context(), id)
	if err != nil {
		NotFoundHandler(w, r)
		return
	}

	workImages, err := queries.GetWorkImages(r.Context(), id)
	if err != nil {
		slog.Error("Error fetching work images", "error", err)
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
		http.Error(w, err.Error(), 500)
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
		PageUrl:   fmt.Sprintf("https://taurudesign.com/works/%d", priorWork.WorkID),
	}

	pageData := workpage.WorkPageData{
		PriorWork: work,
		Form: workpage.InterestFormData{
			Id: work.Id,
		},
	}

	component := workpage.Index(&layoutData, &pageData)
	component.Render(r.Context(), w)
}

func AdditionalWorksHandler(w http.ResponseWriter, r *http.Request) {
	id := getId(r)

	queries, ok := r.Context().Value(middleware.QueriesContextKey).(*database.Queries)
	if !ok {
		slog.Error("Could not get queries object from http.Request.Context")
		component := works.WorkThumbnailsError(500, "Virhe aikaisempia töitä haettaessa", "Tietokantaan ei saatu yhteyttä")
		component.Render(r.Context(), w)
		return
	}

	params := database.GetAdditionalWorkThumbnailsParams{
		WorkID: id,
		Limit:  4,
	}

	workThumbnails, err := queries.GetAdditionalWorkThumbnails(r.Context(), params)
	if err != nil {
		slog.Error("error fetching work thumbnails", "error", err)
		component := works.WorkThumbnailsError(500, "Virhe aikaisempia töitä haettaessa", "Töiden haku tietokannasta epäonnistui")
		component.Render(r.Context(), w)
		return
	}

	if len(workThumbnails) < 1 {
		component := works.WorkThumbnailsError(204, "Ei muita töitä tietokannassa", "Vielä...")
		component.Render(r.Context(), w)
		return
	}

	// simulate slow response times
	// time.Sleep(3 * time.Second)

	component := workpage.AdditionalWorks(&workThumbnails)
	component.Render(r.Context(), w)
}
