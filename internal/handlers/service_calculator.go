package handlers

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/sakuexe/taurudesign/internal/business"
	"github.com/sakuexe/taurudesign/internal/httperrors"
	"github.com/sakuexe/taurudesign/internal/templates/services"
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

	ctx, cancel := business.GetDefaultContext()
	defer cancel()

	serviceEntries, err := business.Queries.GetServices(ctx); if err != nil {
		return httperrors.NewHttpError(
			http.StatusServiceUnavailable,
			err.Error(),
			"could not fetch services from the database",
			nil,
		)
	}

	component := services.PricingCards(&serviceEntries, calculator.material.PriceToEuros(), calculator.alvIncluded)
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
