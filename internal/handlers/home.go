package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
	"github.com/sakuexe/taurudesign/internal/templates/index"
)

func IndexHandler(writer http.ResponseWriter, request *http.Request) {
	component := index.Index()
	component.Render(request.Context(), writer)
}

func WorkHandler(writer http.ResponseWriter, request *http.Request) {
	id := request.PathValue("id") // get the variable from url
  slog.Info("hitting work handler", "work", id)
	fmt.Fprintf(writer, "Fetched work with id: %v\n", id)
}
