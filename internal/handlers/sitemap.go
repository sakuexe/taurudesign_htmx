package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	database "github.com/sakuexe/taurudesign/db/generated"
	"github.com/sakuexe/taurudesign/internal/business"
	"github.com/sakuexe/taurudesign/internal/files"
	"github.com/sakuexe/taurudesign/internal/httperrors"
	"github.com/sakuexe/taurudesign/internal/middleware"
	"github.com/sakuexe/taurudesign/internal/templates/seo"
)

var TemplateModTime string // injected at build

func SitemapHandler(w http.ResponseWriter, r *http.Request) error {
	sitemapEntries := []seo.SitemapEntry{}

	// static pages
	sitemapEntries = append(sitemapEntries, seo.SitemapEntry{
		Url: business.WebsiteUrl,
		Priority: 1.0,
		ChangeFrequency: seo.ChangesYearly,
		LastModified: files.GetPageModTime("index"),
	})
	sitemapEntries = append(sitemapEntries, seo.SitemapEntry{
		Url: business.WebsiteUrl + "/services",
		Priority: 0.75,
		ChangeFrequency: seo.ChangesMonthly,
		LastModified: files.GetPageModTime("services"),
	})
	sitemapEntries = append(sitemapEntries, seo.SitemapEntry{
		Url: business.WebsiteUrl + "/works/",
		Priority: 0.75,
		ChangeFrequency: seo.ChangesMonthly,
		LastModified: files.GetPageModTime("works"),
	})
	sitemapEntries = append(sitemapEntries, seo.SitemapEntry{
		Url: business.WebsiteUrl + "/contact",
		Priority: 0.75,
		ChangeFrequency: seo.ChangesYearly,
		LastModified: files.GetPageModTime("contact"),
	})
	sitemapEntries = append(sitemapEntries, seo.SitemapEntry{
		Url: business.WebsiteUrl + "/privacy-policy",
		Priority: 0.25,
		ChangeFrequency: seo.ChangesYearly,
		LastModified: files.GetPageModTime("privacy"),
	})

	// add the dynamic pages
    queries, ok := r.Context().Value(middleware.QueriesContextKey).(*database.Queries)
	if (!ok) {
		return httperrors.NewHttpError(http.StatusUnprocessableEntity, "Could not get db queries from context", "", nil)
	}
	worksEntries := getWorksPageEntries(r.Context(), queries)
	sitemapEntries = append(sitemapEntries, worksEntries...)

	w.Header().Set("Content-Type", "application/xml")

    component := seo.Sitemap(&sitemapEntries)
    return component.Render(r.Context(), w)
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
			Url: fmt.Sprintf("%s/works/%d", business.WebsiteUrl, work.WorkID),
			Priority: 0.5,
			ChangeFrequency: seo.ChangesMonthly,
			LastModified: work.UpdatedAt.Time.Local().Format(time.RFC3339),
		})
	}

	return workPageEntries
}
