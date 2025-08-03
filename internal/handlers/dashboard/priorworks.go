package dashboard

import (
	"context"
	"net/http"
	"time"

	"github.com/sakuexe/taurudesign/internal/business"
	"github.com/sakuexe/taurudesign/internal/httperrors"
	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/dashboard/works"
)

func PriorWorksDashboardHandler(w http.ResponseWriter, r *http.Request) error {
	layoutData := templates.LayoutData{}
	layoutData.Title = "Aiemmat työt"
	layoutData.ShowCta = true
	layoutData.HeroText.Header = "Aiemmat työt"
	layoutData.HeroText.Subheader = "Hallintapaneeli"
	layoutData.Seo = templates.SeoMetadata{
		CanIndex:  false,
		CanFollow: false,
		PageUrl:   "/dashboard/works/",
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	serviceEntries, err := business.Queries.GetWorks(ctx)
	cancel()
	if err != nil {
		return httperrors.NewHttpError(http.StatusInternalServerError, err.Error(), "connection to database failed", nil)
	}

	component := works.Index(&layoutData, &serviceEntries)
	return component.Render(r.Context(), w)
}
