package main

import (
	"fmt"
	"log"
	"net/http"
	"sakuexe/taurudesign/internal/handlers"
	"strconv"
)

func main() {
	port := 8081
	router := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./static"))
	router.Handle("/static/", http.StripPrefix("/static", fileServer))

	router.HandleFunc("/", handlers.IndexHandler)

	// testing
	router.HandleFunc("GET /work/{id}", handlers.WorkHandler)
	router.HandleFunc("GET /test", handlers.TodoHandler)
	router.HandleFunc("POST /create", handlers.CreateHandler)

	server := http.Server{
		Addr:    ":" + strconv.Itoa(port),
		Handler: router,
	}

	fmt.Printf("Listening on port :%v\n", port)
	log.Fatal(server.ListenAndServe())
}
