package dashboard

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/sakuexe/taurudesign/internal/business"
	"github.com/sakuexe/taurudesign/internal/httperrors"
	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/dashboard/pricing"
)

func PricingPageHandler(w http.ResponseWriter, r *http.Request) error {
	layoutData := templates.LayoutData{}
	layoutData.Title = "Hinnastot"
	layoutData.ShowCta = true
	layoutData.HeroText.Header = "Hinnasto"
	layoutData.HeroText.Subheader = "Hallintapaneeli"
	layoutData.Seo = templates.SeoMetadata{
		CanIndex: false,
		CanFollow: false,
		PageUrl: "/dashboard/pricing/",
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second * 10)
	prices, err := business.Queries.GetPrices(ctx)
	cancel()
	if err != nil {
		return httperrors.NewHttpError(http.StatusInternalServerError, err.Error(), "connection to database failed", nil)
	}

	component := pricing.Index(&layoutData, &prices)
	return component.Render(r.Context(), w)
}

func ServiceCardHandler(w http.ResponseWriter, r *http.Request) error {
	serviceID := r.PathValue("service")

	ctx, cancel := business.GetDefaultContext()
	defer cancel()

	servicePricing, err := business.Queries.GetPrice(ctx, serviceID)
	if err != nil {
		return httperrors.NewHttpError(
			http.StatusServiceUnavailable,
			err.Error(),
			fmt.Sprintf("could not fetch price for service %s", serviceID),
			pricing.ServiceCardError("Tietoja ei voitu päivittää tietokantaan"),
		)
	}

	time.Sleep(time.Second * 3)

	component := pricing.ServiceCard(&servicePricing)
	return component.Render(r.Context(), w)
}
