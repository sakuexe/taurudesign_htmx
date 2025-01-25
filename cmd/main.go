package main

import (
	"fmt"
	"log"
	"net/http"
	"github.com/sakuexe/taurudesign/internal/handlers"
	"strconv"
)

func main() {
	port := 8081
	router := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./static"))
	router.Handle("GET /static/", http.StripPrefix("/static/", fileServer))

  // handle the index page
	router.HandleFunc("GET /{$}", handlers.IndexHandler)
	router.HandleFunc("GET /services", handlers.ServicesHandler)
	router.HandleFunc("GET /work/{id}", handlers.WorkHandler)

	// handle 404
	router.HandleFunc("GET /", handlers.NotFoundHandler)

	server := http.Server{
		Addr:    ":" + strconv.Itoa(port),
		Handler: router,
	}

	fmt.Printf("Listening on port :%v\n", port)
	log.Fatal(server.ListenAndServe())
}
