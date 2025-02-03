package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/sakuexe/taurudesign/internal/handlers"
	"github.com/sakuexe/taurudesign/internal/middleware"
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
	router.Handle("GET /static/", http.StripPrefix("/static", fileServer))

  // basic routes
	router.HandleFunc("GET /{$}", handlers.IndexHandler)
	router.HandleFunc("GET /services", handlers.ServicesHandler)
	router.HandleFunc("POST /services", handlers.CalculatorHandler)
	router.HandleFunc("GET /contact", handlers.ContactHandler)
	router.HandleFunc("GET /works/", handlers.WorksHandler)
	router.HandleFunc("GET /works/{id}", handlers.WorkPageHandler)
  // example of using on a single handler
	// router.Handle("GET /works/{id}", middleware.Logging(http.HandlerFunc(handlers.WorkHandler)))

  // routes for email sending (that need csrf tokens but no auth)
  emailRouter := http.NewServeMux()
  emailRouter.HandleFunc("POST /contact", handlers.EmailContactHandler)
  router.Handle("/email/", http.StripPrefix("/email", middleware.Csrf(emailRouter)))

	// handle 404 errors
	router.HandleFunc("/", handlers.NotFoundHandler)

	// middlewares to use in all routes
	stack := middleware.CreateStack(
		middleware.Logging,
	)

	server := http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: stack(router),
	}

	fmt.Printf("Listening on port :%v\n", port)
	err := server.ListenAndServe()
	if err != nil {
		logger.Error("Server failed", "error", err.Error())
	}
}
