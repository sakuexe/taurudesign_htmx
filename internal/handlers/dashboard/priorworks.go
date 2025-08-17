package dashboard

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	database "github.com/sakuexe/taurudesign/db/generated"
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

func PriorWorkCardHandler(w http.ResponseWriter, r *http.Request) error {
	rawId := r.PathValue("id")
	workID, err := strconv.Atoi(rawId)
	if err != nil {
		return err
	}

	ctx, cancel := business.GetDefaultContext()
	defer cancel()

	updatedWork, parseErr := parsePriorWorkForm(r)
	if len(parseErr) > 0 {
		updatedWork.WorkID = int64(workID)
		return httperrors.NewHttpError(
			http.StatusUnprocessableEntity,
			"errors found during the parsing of the prior work card's form",
			"could not parse the form",
			works.WorkCard(updatedWork, parseErr),
		)
	}

	savedWork, err := business.Queries.UpdateWork(ctx, database.UpdateWorkParams{
		Name:        updatedWork.Name,
		Price:       updatedWork.Price,
		Description: updatedWork.Description,
		WorkID:      int64(workID),
	})
	if err != nil {
		return httperrors.NewHttpError(
			http.StatusServiceUnavailable,
			err.Error(),
			fmt.Sprintf("could not update service information %s (id: %d)", updatedWork.Name, workID),
			works.WorkCardError("Tietoja ei voitu päivittää tietokantaan"),
		)
	}

	component := works.WorkCard(&savedWork, map[string]string{})
	return component.Render(r.Context(), w)
}

func parsePriorWorkForm(r *http.Request) (*database.Work, map[string]string) {
	errors := map[string]string{}

	err := r.ParseForm()
	if err != nil {
		errors["other"] = "Lomaketta ei voitu parsia"
		return nil, errors
	}

	newWork := database.Work{}

	newName := r.PostFormValue("name")
	if newName == "" {
		errors["name"] = "Nimi ei voi olla tyhjä"
	} else {
		newWork.Name = newName
	}

	priceEuros, err := strconv.ParseFloat(r.PostFormValue("price"), 64)
	if err != nil {
		slog.Warn(
			"price in euros could not be parsed, not updating it", 
			"error", err.Error(), 
			"price", r.PostFormValue("price"),
		)
		errors["price"] = "Hinta ei ollut desimaali muodossa"
	} else {
		newWork.Price = sql.NullFloat64{Valid: true, Float64: priceEuros}
	}

	if newWork.Price.Float64 < 0 {
		newWork.Price.Float64 = 0
		errors["price"] = "Hinta ei voi olla alle 0 euroa"
	}
	
	newDescription := r.PostFormValue("description")
	newWork.Description = newDescription

	return &newWork, errors
}
