package main

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sakuexe/taurudesign/internal/handlers"
	"github.com/sakuexe/taurudesign/internal/logging"
	"github.com/sakuexe/taurudesign/internal/middleware"
	database "github.com/sakuexe/taurudesign/db/generated"
	_ "modernc.org/sqlite"
)

// embed the static files into memory of the compiled program
//
//go:embed static
var staticDirectory embed.FS

func initializeDatabase() *sql.DB {
	dbPath := "db/taurudesign.db"
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		slog.Error(fmt.Sprintf("could not open sqlite database from %s", dbPath), "error", err)
		panic("shutting down...")
	}
	return db
}

func main() {
	var port int
	flag.IntVar(&port, "p", 8001, "the port used for the web server")
	flag.IntVar(&port, "port", 8001, "the port used for the web server")
	flag.Parse() // remember to parse the flags!

	logging.SetupLogger()

	router := http.NewServeMux()
	fs := http.FileServerFS(staticDirectory)

	router.Handle("GET /static/", fs)

	// basic routes
	router.HandleFunc("GET /{$}", handlers.IndexHandler)
	router.HandleFunc("GET /services", handlers.ServicesHandler)
	router.HandleFunc("POST /services", handlers.CalculatorHandler)
	router.HandleFunc("GET /contact", handlers.ContactHandler)
	router.HandleFunc("GET /privacy-policy", handlers.PrivacyHandler)
	// example of using on a single handler
	// router.Handle("GET /works/{id}", middleware.Logging(http.HandlerFunc(handlers.WorkHandler)))

	// routes related to prior works
	worksRouter := http.NewServeMux()
	worksRouter.HandleFunc("GET /", handlers.WorksHandler)
	worksRouter.HandleFunc("GET /thumbnails", handlers.WorkThumbnailsHandler)
	worksRouter.HandleFunc("GET /additional/{id}", handlers.AdditionalWorksHandler)
	worksRouter.HandleFunc("GET /{id}", handlers.WorkPageHandler)
	router.Handle("/works/", http.StripPrefix("/works", worksRouter))

	// routes for email sending (that need csrf tokens but no auth)
	emailRouter := http.NewServeMux()
	emailRouter.HandleFunc("POST /contact", handlers.ContactEmailHandler)
	emailRouter.HandleFunc("POST /work", handlers.PriorWorkEmailHandler)
	router.Handle("/email/", http.StripPrefix("/email", middleware.Csrf(emailRouter)))

	// routes for authenticating the user
	router.HandleFunc("GET /login", handlers.LoginPageHandler)
	router.Handle("POST /login", middleware.Csrf(http.HandlerFunc(handlers.LoginHandler)))

	// routes for the dashboard
	dashboardRouter := http.NewServeMux()
	dashboardRouter.HandleFunc("GET /", handlers.DashboardHandler)
	router.Handle("/dashboard/", http.StripPrefix("/dashboard", middleware.Authenticate(dashboardRouter)))

	// seo specific handlers
	router.HandleFunc("GET /sitemap.xml", handlers.SitemapHandler)
	router.HandleFunc("GET /robots.txt", func(w http.ResponseWriter, r *http.Request) {

		robotsFile, err := staticDirectory.ReadFile("static/robots.txt")
		if err != nil {
			slog.Error("could not get the robots.txt file from embedded static folder", "error", err.Error())
		}

		w.Header().Set("Content-Type", "text/plain")
		_, err = w.Write(robotsFile)
		if err != nil {
			slog.Error("could not write robots file for the response", "error", err.Error())
			w.WriteHeader(http.StatusInternalServerError)
		}
	})

	// handle errors and server health checks
	router.HandleFunc("/", handlers.NotFoundHandler)
	router.HandleFunc("GET /check-health", handlers.CheckHealthHandler)

	// database functions
	db := initializeDatabase()
	defer db.Close() // close the db connection after everything is done
	// queries on the database
	queries := database.New(db)

	// middlewares to use in all routes
	stack := middleware.CreateStack(
		middleware.Logging,
		middleware.Database(db, queries),
		middleware.Caching,
		middleware.SecurityHeaders,
		middleware.Timeout(15 * time.Second),
	)

	server := http.Server{
		Addr:    fmt.Sprintf("0.0.0.0:%d", port),
		Handler: stack(router),
		ReadHeaderTimeout: time.Minute * 1,
	}

	slog.Info("Server starting frfr no cap 💯", "port", port, "time", time.Now().Local())

	// handle the server and its errors
	go func() {
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			slog.Error("HTTP server error", "error", err.Error())
		}
		slog.Info("Stopped serving of new connections")
	}()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	// wait for the signal to be called
	<-sigChan

	// add a grace time for all the background jobs to finish in before getting forced off
	shutdownCtx, shutdownRelease := context.WithTimeout(context.Background(), 10 * time.Second)
	defer shutdownRelease()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("Error shutting down HTTP server", "error", err.Error())
	}

	slog.Info("Graceful shutdown of the server completed")
}
