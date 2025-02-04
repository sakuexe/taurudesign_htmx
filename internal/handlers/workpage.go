package handlers

import (
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"strconv"

	"github.com/sakuexe/taurudesign/internal/middleware"
	database "github.com/sakuexe/taurudesign/internal/queries"
	"github.com/sakuexe/taurudesign/internal/templates"
	workpage "github.com/sakuexe/taurudesign/internal/templates/work_page"
)

// HTTP handler for a specific work. Chosen by the path url named 'id'
func WorkPageHandler(w http.ResponseWriter, r *http.Request) {
	layoutData := templates.LayoutData{}
	layoutData.New("Work", "Töitämme", "Taurudesign Oy")

	id := r.PathValue("id") // get the variable from url
	if id == "" {
		NotFoundHandler(w, r)
	}
	intId, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "Error converting id to int", 500)
		return
	}

	queries, ok := r.Context().Value(middleware.QueriesContextKey).(*database.Queries)
	if !ok {
		slog.Error("Could not get queries object from http.Request.Context")
		http.Error(w, "Error with the database connection", 500)
		return
	}

	priorWork, err := queries.GetWork(r.Context(), int64(intId))
	if err != nil {
		NotFoundHandler(w, r)
		return
	}

	fmt.Println(priorWork)

	imageUrls := []string{}
	for range 4 {
		if rand.IntN(5) < 4 {
			imageUrls = append(imageUrls, "/static/images/placeholder.png")
			continue
		}
		imageUrls = append(imageUrls, "")
	}

	work := workpage.PriorWork{
		Id:          int(priorWork.ID),
		Name:        priorWork.Name,
		Description: priorWork.Description,
		Material:    priorWork.Material,
		Size:        priorWork.Size.String,
		Price:       priorWork.Price.Float64,
		ImageUrls:   imageUrls,
	}

	component := workpage.Index(&layoutData, &work)
	component.Render(r.Context(), w)
}
