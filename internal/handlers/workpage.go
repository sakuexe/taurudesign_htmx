package handlers

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"strconv"

	database "github.com/sakuexe/taurudesign/internal/queries"
	"github.com/sakuexe/taurudesign/internal/templates"
	workpage "github.com/sakuexe/taurudesign/internal/templates/work_page"
	_ "modernc.org/sqlite"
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
	}

	// database testing
	ctx := context.Background()
	db, err := sql.Open("sqlite", "db/taurudesign.db")
	if err != nil {
		slog.Error("Could not connect to database", "error", err)
		http.Error(w, "Could not connect to database", 500)
	}

	queries := database.New(db)
	priorWork, err := queries.GetWork(ctx, int64(intId))
	if err != nil {
		http.Error(w, "could not find prior work", 500)
		return
	}
	slog.Info("prior works", "value", priorWork)

	imageUrls := []string{}
	for range 4 {
		if rand.IntN(5) < 4 {
			imageUrls = append(imageUrls, "/static/images/placeholder.png")
			continue
		}
		imageUrls = append(imageUrls, "")
	}

	work := workpage.PriorWork{
		Id:          intId,
		Name:        fmt.Sprintf("Esimerkkituote #%d", intId),
		Description: `Lorem ipsum dolor, sit amet consectetur adipisicing elit. Dolorem sed quod officiis tempore a praesentium sequi. Voluptatem eum qui similique neque. Repudiandae libero eaque doloremque nulla at corporis quos maiores?`,
		Material:    "PBT-muovi",
		Size:        "20cm, 15cm, 20cm",
		Price:       29.99,
		ImageUrls:   imageUrls,
	}

	component := workpage.Index(&layoutData, &work)
	component.Render(r.Context(), w)
}
