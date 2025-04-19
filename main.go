package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"embed"

	"github.com/sakuexe/taurudesign/internal/handlers"
	"github.com/sakuexe/taurudesign/internal/middleware"
	database "github.com/sakuexe/taurudesign/internal/queries"
	_ "modernc.org/sqlite"
)

// embed the static files into memory of the compiled program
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

	// set the default logger to use JSON formatting
	// this way new loggers dont need to be created before logging
	// example: slog.Warn("message", "key", "value")
	slogOptions := slog.HandlerOptions{}
	var logger *slog.Logger
	_, isDev := os.LookupEnv("DEVELOPMENT")
	if isDev {
		// development logging
		slogOptions.Level = slog.LevelDebug
		logger = slog.New(slog.NewTextHandler(os.Stdout, &slogOptions))
	} else {
		// production logging
		slogOptions.Level = slog.LevelInfo
		os.Mkdir("logs", 0770) // user and group has full permissions, others none
		logFile, err := os.Create("logs/logs.json")
		if err != nil {
			slog.Error("Could not create a logs file in logs/logs.json", "error", err.Error())
		}
		logger = slog.New(slog.NewJSONHandler(logFile, &slogOptions))
	}

	slog.SetDefault(logger)

	router := http.NewServeMux()
	fs := http.FileServerFS(staticDirectory)

	router.Handle("GET /static/", fs)

	// basic routes
	router.HandleFunc("GET /{$}", handlers.IndexHandler)
	router.HandleFunc("GET /services", handlers.ServicesHandler)
	router.HandleFunc("POST /services", handlers.CalculatorHandler)
	router.Handle("GET /contact", middleware.Authenticate(http.HandlerFunc(handlers.ContactHandler)))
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

	router.HandleFunc("GET /sitemap.xml", handlers.SitemapHandler)
	router.HandleFunc("GET /robots.txt", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./static/robots.txt")
	})

	// handle 404 errors
	router.HandleFunc("/", handlers.NotFoundHandler)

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
	)

	server := http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: stack(router),
	}

	slog.Info("Server started", "port", port)
	err := server.ListenAndServe()
	if err != nil {
		slog.Error("Server failed", "error", err.Error())
	}
}
