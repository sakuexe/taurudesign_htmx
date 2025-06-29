package handlers

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	database "github.com/sakuexe/taurudesign/db/generated"
	"github.com/sakuexe/taurudesign/internal/business"
	"github.com/sakuexe/taurudesign/internal/httperrors"
	"github.com/sakuexe/taurudesign/internal/middleware"
	"github.com/sakuexe/taurudesign/internal/templates/services"
	_ "modernc.org/sqlite"
)

type calculatorInputs struct {
	alvIncluded bool
	material    business.Material
}

func CalculatorHandler(w http.ResponseWriter, r *http.Request) error {
	calculator, err := ParseCalculatorData(r)
	if err != nil {
		slog.Error("Error while parsing calculator data", "error", err.Error())
		return httperrors.NewHttpError(http.StatusUnprocessableEntity, err.Error(), "Arvoa ei voitu laskea", nil)
	}

	queries, ok := r.Context().Value(middleware.QueriesContextKey).(*database.Queries)
	if !ok {
		return httperrors.NewHttpError(
			http.StatusInternalServerError,
			"Could not get queries object from http.Request.Context during calculator handler",
			"Yhteyttä tietokantaan ei saatu",
			nil)
	}

	designPrice, err := queries.GetPrice(r.Context(), string(business.ServiceTypeDesign))
	if err != nil {
		return httperrors.NewHttpError(http.StatusInternalServerError, err.Error(), "Hintaa ei saatu haettua", nil)
	}
	printingPrice, err := queries.GetPrice(r.Context(), string(business.ServiceTypePrinting))
	if err != nil {
		return httperrors.NewHttpError(http.StatusInternalServerError, err.Error(), "Hintaa ei saatu haettua", nil)
	}
	modelingPrice, err := queries.GetPrice(r.Context(), string(business.ServiceTypeModeling))
	if err != nil {
		return httperrors.NewHttpError(http.StatusInternalServerError, err.Error(), "Hintaa ei saatu haettua", nil)
	}

	pageData := services.PricingCardsContent{
		Design: services.CardContent{
			Heading:         "Suunnittelu ja mallinnus",
			Price:           business.PriceToEuros(designPrice.PriceCents, calculator.alvIncluded),
			SalePrice:       business.PriceToEuros(designPrice.SalePriceCents, calculator.alvIncluded),
			AdditionalPrice: 0,
			Comparisons: []services.ComparisonItem{
				{Name: "Suunnittelu ja mallinnus", IsIncluded: true},
				{Name: "Tulostus", IsIncluded: false},
				{Name: "Fyysinen toimitus", IsIncluded: false},
			},
		},

		Printing: services.CardContent{
			Heading:         "3D-tulostuspalvelu",
			Price:           business.PriceToEuros(printingPrice.PriceCents, calculator.alvIncluded),
			SalePrice:       business.PriceToEuros(printingPrice.SalePriceCents, calculator.alvIncluded),
			AdditionalPrice: calculator.material.PriceToEuros(),
			Comparisons: []services.ComparisonItem{
				{Name: "Suunnittelu ja mallinnus", IsIncluded: false},
				{Name: "Tulostus", IsIncluded: true},
				{Name: "Fyysinen toimitus", IsIncluded: true},
			},
		},

		Modeling: services.CardContent{
			Heading:         "3D-mallinnus",
			Price:           business.PriceToEuros(modelingPrice.PriceCents, calculator.alvIncluded),
			SalePrice:       business.PriceToEuros(modelingPrice.SalePriceCents, calculator.alvIncluded),
			AdditionalPrice: calculator.material.PriceToEuros(),
			Comparisons: []services.ComparisonItem{
				{Name: "Suunnittelu ja mallinnus", IsIncluded: true},
				{Name: "Tulostus", IsIncluded: true},
				{Name: "Fyysinen toimitus", IsIncluded: true},
			},
		},
	}

	component := services.PricingCards(&pageData)
	return component.Render(r.Context(), w)
}

func ParseCalculatorData(r *http.Request) (calculatorInputs, error) {
	inputs := calculatorInputs{}
	if !validateCalculatorData(r) {
		return inputs, errors.New("calculator data was invalid")
	}

	inputs.alvIncluded = r.PostFormValue("alv-included") != ""

	wantedMaterial := r.PostFormValue("material")
	for _, material := range business.AvailableMaterials {
		if material.Name == wantedMaterial {
			inputs.material = material
			continue
		}
	}
	if inputs.material.Name == "" {
		return calculatorInputs{}, fmt.Errorf("could not get material %s", wantedMaterial)
	}

	return inputs, nil
}

func validateCalculatorData(r *http.Request) bool {
	err := r.ParseForm()
	if err != nil {
		slog.Error("could not parse calculator form data", "error", err.Error())
		return false
	}

	// the honeypots for the bots
	if r.PostFormValue("honeypot") != "" {
		slog.Info("honeypot was hit, expecting a bot and terminating request")
		return false
	}
	if r.PostFormValue("phonenumber") != "" {
		slog.Info("phonenumber (honeypot #2) was hit, expecting a bot and terminating request")
		return false
	}

	return true
}
