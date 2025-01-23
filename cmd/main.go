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
	router.Handle("/static/", http.StripPrefix("/static", fileServer))

	router.HandleFunc("/", handlers.IndexHandler)
	router.HandleFunc("GET /work/{id}", handlers.WorkHandler)

	server := http.Server{
		Addr:    ":" + strconv.Itoa(port),
		Handler: router,
	}

	fmt.Printf("Listening on port :%v\n", port)
	log.Fatal(server.ListenAndServe())
}
