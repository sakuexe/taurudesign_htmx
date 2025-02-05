package handlers

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/sakuexe/taurudesign/internal/middleware"
	database "github.com/sakuexe/taurudesign/internal/queries"
	"github.com/sakuexe/taurudesign/internal/security"
	"github.com/sakuexe/taurudesign/internal/templates"
	workpage "github.com/sakuexe/taurudesign/internal/templates/work_page"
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

// HTTP handler for a specific work. Chosen by the path url named 'id'
func WorkPageHandler(w http.ResponseWriter, r *http.Request) {
	layoutData := templates.LayoutData{}
	layoutData.New("Work", "Töitämme", "Taurudesign Oy")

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
		Id:          int(priorWork.Workid),
		Name:        priorWork.Name,
		Description: priorWork.Description,
		Material:    priorWork.Material,
		Size:        priorWork.Size.String,
		Price:       priorWork.Price.Float64,
		ImageUrls:   workImages,
	}

  csrfToken, err := security.GetCsrfToken(w)
  if err != nil {
    http.Error(w, err.Error(), 500)
  }

  pageData := workpage.WorkPageData{
    PriorWork: work,
    Form: workpage.InterestFormData{
      Id: work.Id,
      CsrfToken: csrfToken,
    },
  }

  // and also remember to send it to the page
	component := workpage.Index(&layoutData, &pageData)
	component.Render(r.Context(), w)
}
