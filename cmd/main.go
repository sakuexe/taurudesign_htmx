package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/sakuexe/taurudesign/internal/handlers"
)

func main() {
	var port int
	flag.IntVar(&port, "p", 8001, "the port used for the web server")
	flag.IntVar(&port, "port", 8001, "the port used for the web server")
	flag.Parse() // remember to parse the flags!

	// set the default logger to use JSON formatting
	// this way new loggers dont need to be created before logging
	// example: slog.Warn("message", "key", "value")
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	router := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./static"))
	router.Handle("GET /static/", http.StripPrefix("/static/", fileServer))

	// handle the index page
	router.HandleFunc("GET /{$}", handlers.IndexHandler)
	router.HandleFunc("GET /services", handlers.ServicesHandler)
	router.HandleFunc("GET /works", handlers.WorksHandler)
	router.HandleFunc("GET /works/{id}", handlers.WorkHandler)
	router.HandleFunc("GET /contact", handlers.ContactHandler)

	// handle apis
	router.HandleFunc("POST /email/send", handlers.EmailSendHandler)

	// handle 404
	router.HandleFunc("GET /", handlers.NotFoundHandler)

	server := http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: router,
	}

	fmt.Printf("Listening on port :%v\n", port)
	err := server.ListenAndServe()
	if err != nil {
		logger.Error("Server failed", "error", err.Error())
	}
}
