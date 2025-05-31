// includes the handlers for the Taurudesign website
package handlers

import (
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync"

	// "github.com/sakuexe/taurudesign/internal/business"
	database "github.com/sakuexe/taurudesign/db/generated"
	"github.com/sakuexe/taurudesign/internal/business"
	"github.com/sakuexe/taurudesign/internal/middleware"
	_ "modernc.org/sqlite"
)

const FailedUrlsHeader = "TD-Failed-Urls"

// CheckHealthHandler is a hanlder for checking the server and its dependencies
// from a single endpoint
func CheckHealthHandler(w http.ResponseWriter, r *http.Request) {
	// check database connection
	queries, ok := r.Context().Value(middleware.QueriesContextKey).(*database.Queries)
	if !ok {
		slog.Error("Could not get queries object from http.Request.Context during healthcheck")
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	ok = checkDatabaseEntries(queries, r)
	if !ok {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	failedUrls := checkEndpoints()
	if failedUrls != "" {
		w.Header().Add(FailedUrlsHeader, failedUrls)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	// TODO: add more checks
	w.WriteHeader(http.StatusOK)
}

// check database
func checkDatabaseEntries(queries *database.Queries, r *http.Request) bool {
	// check that users are found
	_, err := queries.GetUsers(r.Context())
	if err != nil {
		slog.Error("could not fetch users from the database during healthcheck", "error", err.Error())
		return false
	}

	// check that works are found
	_, err = queries.GetWorks(r.Context())
	if err != nil {
		slog.Error("could not fetch works from the database during healthcheck", "error", err.Error())
		return false
	}

	// check that contact submissions are found
	_, err = queries.GetContactSubmissions(r.Context())
	if err != nil {
		slog.Error("could not fetch contact form submissions from the database during healthcheck", "error", err.Error())
		return false
	}

	return true
}

func checkEndpoints() string {
	endpointsToCheck := []string{
		"/",
		"/services",
		"/works",
		"/contact",
		"/privacy-policy",
		"/sitemap.xml",
		"/robots.txt",
	}

	baseUrl := business.WebsiteUrl
	_, isDev := os.LookupEnv("DEVELOPMENT"); if isDev {
		baseUrl = "http://localhost:8080"
	}

	failedChannel := make(chan string, len(endpointsToCheck))
	var wg sync.WaitGroup

	for _, endpoint := range endpointsToCheck {
		wg.Add(1)
		// do the checking in parallel
		go func(endp string) {
			defer wg.Done()
			url := baseUrl + endpoint
			res, err := http.Get(url) // #nosec G107

			if err != nil {
				slog.Error("could not get a response from endpoint", "error", err.Error(), "url", url)
				failedChannel <- url
			}

			if res != nil && res.StatusCode != http.StatusOK {
				slog.Error("got non 200 reponse from URL", "url", url)
				failedChannel <- url
			}
		}(endpoint)
	}

	wg.Wait()
	close(failedChannel)

	// if we need to get the failed urls, use this
	failedUrls := []string{}
	for url := range failedChannel {
		failedUrls = append(failedUrls, url)
	}

	if (len(failedUrls) == 0) {
		return ""
	}

	return strings.Join(failedUrls, ", ")
}
