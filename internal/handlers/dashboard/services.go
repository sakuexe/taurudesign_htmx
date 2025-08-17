package dashboard

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"

	database "github.com/sakuexe/taurudesign/db/generated"
	"github.com/sakuexe/taurudesign/internal/business"
	"github.com/sakuexe/taurudesign/internal/httperrors"
	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/dashboard/services"
)

func ServiceDashboardHandler(w http.ResponseWriter, r *http.Request) error {
	layoutData := templates.LayoutData{}
	layoutData.Title = "Hinnastot"
	layoutData.ShowCta = true
	layoutData.HeroText.Header = "Hinnasto"
	layoutData.HeroText.Subheader = "Hallintapaneeli"
	layoutData.Seo = templates.SeoMetadata{
		CanIndex:  false,
		CanFollow: false,
		PageUrl:   "/dashboard/services/",
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	serviceEntries, err := business.Queries.GetServices(ctx)
	cancel()
	if err != nil {
		return httperrors.NewHttpError(http.StatusInternalServerError, err.Error(), "connection to database failed", nil)
	}

	component := services.Index(&layoutData, &serviceEntries)
	return component.Render(r.Context(), w)
}

func ServiceCardHandler(w http.ResponseWriter, r *http.Request) error {
	rawId := r.PathValue("id")
	serviceID, err := strconv.Atoi(rawId)
	if err != nil {
		return err
	}

	ctx, cancel := business.GetDefaultContext()
	defer cancel()

	currentService, err := business.Queries.GetService(ctx, int64(serviceID))
	if err != nil {
		return httperrors.NewHttpError(
			http.StatusServiceUnavailable,
			err.Error(),
			fmt.Sprintf("could not fetch service information %d", serviceID),
			services.ServiceCardError("Tietoja ei voitu hakea tietokannasta"),
		)
	}

	updatedService, parseErrors := parseServiceForm(r)
	if err != nil {
		updatedService.ServiceID = int64(serviceID)
		return httperrors.NewHttpError(
			http.StatusBadRequest,
			err.Error(),
			"could not parse the form",
			services.ServiceCard(updatedService, parseErrors),
		)
	}

	err = business.Queries.UpdateService(ctx, database.UpdateServiceParams{
		Name:           updatedService.Name,
		PriceCents:     updatedService.PriceCents,
		SalePriceCents: updatedService.SalePriceCents,
		ServiceID:      int64(serviceID),
	})
	if err != nil {
		return httperrors.NewHttpError(
			http.StatusServiceUnavailable,
			err.Error(),
			fmt.Sprintf("could not update service information %d", serviceID),
			services.ServiceCardError("Tietoja ei voitu päivittää tietokantaan"),
		)
	}

	// update the updated at time for the frontend manually
	// (so we don't need to refetch the whole thing just for that)
	updatedService.UpdatedAt = sql.NullTime{Time: time.Now(), Valid: true}
	updatedService.ServiceID = currentService.ServiceID

	component := services.ServiceCard(updatedService, map[string]string{})
	return component.Render(r.Context(), w)
}

func parseServiceForm(r *http.Request) (*database.Service, map[string]string) {
	errors := map[string]string{}
	err := r.ParseForm(); if err != nil {
		errors["other"] = "Lomaketta ei voitu parsia"
		return nil, errors
	}
	newService := database.Service{}

	newName := r.PostFormValue("name")
	if newName == "" {
		errors["name"] = "Nimi ei voi olla tyhjä"
	} else {
		newService.Name = newName
	}

	priceEuros, err := strconv.ParseFloat(r.PostFormValue("price"), 32)
	priceCents := math.Round(float64(priceEuros) * 100)

	if err != nil {
		slog.Warn(
			"price in euros could not be parsed, not updating it", 
			"error", err.Error(), 
			"price", r.PostFormValue("price"),
		)
		errors["price"] = "Hinta ei ollut desimaali muodossa"
	} else {
		newService.PriceCents = int64(priceCents)
	}

	if newService.PriceCents < 0 {
		errors["price"] = "Hinta ei voi olla alle 0 euroa"
	}

	salePriceEuros, err := strconv.ParseFloat(r.PostFormValue("sale-price"), 32)
	salePriceCents := math.Round(float64(salePriceEuros) * 100)

	if err != nil {
		slog.Warn(
			"price in euros could not be parsed, not updating it", 
			"error", err.Error(), 
			"price", r.PostFormValue("sale-price"),
		)
		errors["price"] = "Hintaa ei saatua muutettua tallennettavaan muotoon"
	} else {
		newService.SalePriceCents = int64(salePriceCents)
	}

	if newService.SalePriceCents < 0 {
		errors["sale-price"] = "Alennushinta ei voi olla alle 0 euroa"
	}

	return &newService, errors
}
