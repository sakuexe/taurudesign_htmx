package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/sakuexe/taurudesign/internal/middleware"
	database "github.com/sakuexe/taurudesign/internal/queries"
	"github.com/sakuexe/taurudesign/internal/templates/seo"
)

func SitemapHandler(w http.ResponseWriter, r *http.Request) {
	sitemapEntries := []seo.SitemapEntry{}

	// static pages
	sitemapEntries = append(sitemapEntries, seo.SitemapEntry{
		Url: "https://taurudesign.com",
		Priority: 1.0,
		ChangeFrequency: seo.ChangesYearly,
		LastModified: getLastModified("index"),
	})
	sitemapEntries = append(sitemapEntries, seo.SitemapEntry{
		Url: "https://taurudesign.com/services",
		Priority: 0.75,
		ChangeFrequency: seo.ChangesMonthly,
		LastModified: getLastModified("services"),
	})
	sitemapEntries = append(sitemapEntries, seo.SitemapEntry{
		Url: "https://taurudesign.com/works/",
		Priority: 0.75,
		ChangeFrequency: seo.ChangesMonthly,
		LastModified: getLastModified("works"),
	})
	sitemapEntries = append(sitemapEntries, seo.SitemapEntry{
		Url: "https://taurudesign.com/contact",
		Priority: 0.75,
		ChangeFrequency: seo.ChangesYearly,
		LastModified: getLastModified("contact"),
	})

	// add the dynamic pages
    queries, ok := r.Context().Value(middleware.QueriesContextKey).(*database.Queries)
	if (!ok) {
		slog.Error("Could not get db queries from context")
	}
	worksEntries := getWorksPageEntries(r.Context(), queries)
	sitemapEntries = append(sitemapEntries, worksEntries...)

	w.Header().Set("Content-Type", "application/xml")

    component := seo.Sitemap(&sitemapEntries)
    component.Render(r.Context(), w)
}

// returns a sitemap entry slice filled with works pages entries
func getWorksPageEntries(ctx context.Context, queries *database.Queries) []seo.SitemapEntry {
	works, err := queries.GetWorks(ctx)
	workPageEntries := []seo.SitemapEntry{}
	if err != nil {
		slog.Error("Could not get count of works", "error", err.Error())
		return workPageEntries
	}

	for _, work := range works {
		workPageEntries = append(workPageEntries, seo.SitemapEntry{
			Url: fmt.Sprintf("https://taurudesign.com/works/%d", work.Workid),
			Priority: 0.5,
			ChangeFrequency: seo.ChangesMonthly,
			LastModified: work.Updatedat.Time,
		})
	}

	return workPageEntries
}

// returns the last modified time of the given file or folder path.
// uses the internal/templates/ folder as the root
func getLastModified(path string) time.Time {
	templateRoot, err := os.OpenRoot("internal/templates/")
	if err != nil {
		slog.Error("Could not open the templates root", "error", err.Error())
	}

	info, err := templateRoot.Stat(path)
	if err != nil {
		slog.Warn(
			"Error getting file information for path, returning current time",
			"error", err.Error(),
			"path", path)
		return time.Now()
	}

	return info.ModTime()
}
