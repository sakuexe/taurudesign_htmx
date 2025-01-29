package handlers

import (
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"

	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/works"
)

// HTTP handler for the works page. It handles the base page
func WorksHandler(writer http.ResponseWriter, request *http.Request) {
	layoutData := templates.LayoutData{}
	layoutData.New("Works", "Töitämme", "Taurudesign Oy")

	pageData := works.WorksData{}
	// create dummy data
	for index := range 5 {
		imageUrl := ""
		if rand.IntN(5) < 4 {
			imageUrl = "/static/images/placeholder.png"
		}

		pageData.Thumbnails = append(pageData.Thumbnails, works.WorkThumbnail{
			Id:       index + 1,
			ImageSrc: imageUrl,
			Title:    fmt.Sprintf("Esimerkkituote #%d", index+1),
		})
	}

	pageData.Thumbnails[rand.IntN(5)].Title = "Miljoona makapakaa ja silai etti tiedetteekkee ei voiolla"

	component := works.Index(&layoutData, &pageData)
	component.Render(request.Context(), writer)
}

// HTTP handler for a specific work. Chosen by the id
func WorkHandler(writer http.ResponseWriter, request *http.Request) {
	id := request.PathValue("id") // get the variable from url
	slog.Debug("hitting work handler", "work", id)
	fmt.Fprintf(writer, "Fetched work with id: %v\n", id)
}
