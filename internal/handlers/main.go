package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
	"sakuexe/taurudesign/internal/templates"
)

func IndexHandler(writer http.ResponseWriter, request *http.Request) {
	cards := []templates.Card{
    {Id: 1, Header: "Jukka Kuoppamäki", Description: "Sininen on taivas", Image: "/static/images/placeholder.png"},
    {Id: 2, Header: "Leevi & the Leavings", Description: "Turkmenilainen tyttöystävä", Image: "/static/images/placeholder.png"},
		{Id: 3, Header: "Jope Ruonansuu", Description: "Meidän isä synnyttää", Image: "/static/images/placeholder.png"},
		{Id: 4, Header: "Rauli Badding Sommerjoki", Description: "Paratiisi"},
		{Id: 5, Header: "Leevi & the Leavings", Description: "Sopivasti lihava", Image: "/static/images/placeholder.png"},
	}
	data := templates.IndexData{Cards: cards}

  // request.Header.Set("Cache-Control", "no-cache, no-store, must-revalidate")

	component := templates.Index(&data)
	component.Render(request.Context(), writer)
}

func WorkHandler(writer http.ResponseWriter, request *http.Request) {
	id := request.PathValue("id") // get the variable from url
  slog.Info("hitting work handler", "work", id)
	fmt.Fprintf(writer, "Fetched work with id: %v\n", id)
}
