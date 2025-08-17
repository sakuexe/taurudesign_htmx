package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sakuexe/taurudesign/assets"
	"github.com/sakuexe/taurudesign/internal/business"
	"github.com/sakuexe/taurudesign/internal/handlers"
	dashboard "github.com/sakuexe/taurudesign/internal/handlers/dashboard"
	"github.com/sakuexe/taurudesign/internal/httperrors"
	"github.com/sakuexe/taurudesign/internal/logging"
	"github.com/sakuexe/taurudesign/internal/middleware"
)

func main() {
	var port int
	flag.IntVar(&port, "p", 8001, "the port used for the web server")
	flag.IntVar(&port, "port", 8001, "the port used for the web server")
	flag.Parse() // remember to parse the flags!

	logging.SetupLogger()

	router := http.NewServeMux()

	fs := http.FileServerFS(assets.StaticDir)
	router.Handle("GET /static/", fs)

	// basic routes
	router.HandleFunc("GET /{$}", httperrors.ErrorHandler(handlers.IndexHandler))
	router.HandleFunc("GET /services", httperrors.ErrorHandler(handlers.ServicesHandler))
	router.HandleFunc("POST /services", httperrors.ErrorHandler(handlers.CalculatorHandler))
	router.HandleFunc("GET /contact", httperrors.ErrorHandler(handlers.ContactHandler))
	router.HandleFunc("GET /privacy-policy", httperrors.ErrorHandler(handlers.PrivacyHandler))
	// example of using on a single handler
	// router.Handle("GET /works/{id}", middleware.Logging(http.HandlerFunc(handlers.WorkHandler)))

	// routes related to prior works
	worksRouter := http.NewServeMux()
	worksRouter.HandleFunc("GET /", httperrors.ErrorHandler(handlers.WorksHandler))
	worksRouter.HandleFunc("GET /thumbnails", httperrors.ErrorHandler(handlers.WorkThumbnailsHandler))
	worksRouter.HandleFunc("GET /additional/{id}", httperrors.ErrorHandler(handlers.AdditionalWorksHandler))
	worksRouter.HandleFunc("GET /{id}", httperrors.ErrorHandler(handlers.WorkPageHandler))
	router.Handle("/works/", http.StripPrefix("/works", worksRouter))

	// routes for email sending (that need csrf tokens but no auth)
	emailRouter := http.NewServeMux()
	emailRouter.HandleFunc("POST /contact", httperrors.ErrorHandler(handlers.ContactEmailHandler))
	emailRouter.HandleFunc("POST /work", httperrors.ErrorHandler(handlers.PriorWorkEmailHandler))
	router.Handle("/email/", http.StripPrefix("/email", middleware.Csrf(emailRouter)))

	// routes for authenticating the user
	router.HandleFunc("GET /login", httperrors.ErrorHandler(handlers.LoginPageHandler))
	router.Handle("POST /login", middleware.Csrf(http.HandlerFunc(httperrors.ErrorHandler(handlers.LoginHandler))))

	// routes for the dashboard
	dashboardRouter := http.NewServeMux()
	dashboardRouter.HandleFunc("GET /", httperrors.ErrorHandler(dashboard.DashboardHandler))
	dashboardRouter.HandleFunc("GET /logviewer", httperrors.ErrorHandler(dashboard.LogViewer))

	// pricing dashboard routes
	servicesRouter := http.NewServeMux()
	servicesRouter.HandleFunc("GET /", httperrors.ErrorHandler(dashboard.ServiceDashboardHandler))
	servicesRouter.HandleFunc("PUT /{id}", httperrors.ErrorHandler(dashboard.ServiceCardHandler))

	// prior works dashboard routes
	priorWorksRouter := http.NewServeMux()
	priorWorksRouter.HandleFunc("GET /", httperrors.ErrorHandler(dashboard.PriorWorksDashboardHandler))
	priorWorksRouter.HandleFunc("PUT /{id}", httperrors.ErrorHandler(dashboard.PriorWorkCardHandler))

	router.Handle("/dashboard/", http.StripPrefix("/dashboard", middleware.Authenticate(dashboardRouter)))
	router.Handle("/dashboard/services/", http.StripPrefix("/dashboard/services", middleware.Authenticate(servicesRouter)))
	router.Handle("/dashboard/works/", http.StripPrefix("/dashboard/works", middleware.Authenticate(priorWorksRouter)))

	// seo specific handlers
	router.HandleFunc("GET /sitemap.xml", httperrors.ErrorHandler(handlers.SitemapHandler))
	router.HandleFunc("GET /robots.txt", httperrors.ErrorHandler(handlers.RobotsTxtHandler))

	// server health checks from a single endpoint
	router.HandleFunc("GET /check-health", handlers.CheckHealthHandler)

	// handle general 404 pages
	router.HandleFunc("/", httperrors.ErrorHandler(func(w http.ResponseWriter, r *http.Request) error {
		return httperrors.NewHttpError(http.StatusNotFound, "", "", nil)
	}))

	// database functions
	business.InitializeDB()
	defer business.DatabaseConnection.Close() // close the db connection after everything is done

	// middlewares to use in all routes
	stack := middleware.CreateStack(
		middleware.Timeout,
		middleware.Logging,
		middleware.GracefulRecover,
		middleware.Caching,
		middleware.SecurityHeaders,
	)

	server := http.Server{
		Addr:              fmt.Sprintf("0.0.0.0:%d", port),
		Handler:           stack(router),
		ReadHeaderTimeout: 30 * time.Second,
	}

	hostname, err := os.Hostname()
	if err != nil {
		slog.Error("Could not get hostname", "error", err.Error())
	}

	slog.Info(
		fmt.Sprintf("🔥 Server %s started", hostname),
		"port", port,
		"time", business.ConvertToFinnishTime(time.Now()))

	_, isDevMode := os.LookupEnv("DEVELOPMENT")
	if isDevMode {
		slog.Info("Development mode in use")
	}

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
	shutdownCtx, shutdownRelease := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownRelease()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("Error shutting down HTTP server", "error", err.Error())
	}

	slog.Info("Graceful shutdown of the server completed", "hostname", hostname)
}
