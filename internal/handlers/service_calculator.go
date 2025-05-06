package handlers

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/sakuexe/taurudesign/internal/business"
	"github.com/sakuexe/taurudesign/internal/templates/services"
)

type calculatorInputs struct {
	isEnterprise bool
	alvIncluded  bool
	material     business.Material
}

func CalculatorHandler(w http.ResponseWriter, r *http.Request) {
	calculator, err := ParseCalculatorData(r)
	if err != nil {
		slog.Error("Error while parsing calculator data", "error", err.Error())
		http.Error(w, "Bad request: Arvoa ei voitu laskea", 422)
		return
	}

	designPrice := business.ServicePrices[business.Design]
	printingPrice := business.ServicePrices[business.Printing]
	modelingPrice := business.ServicePrices[business.Modeling]

	pageData := services.PricingCardsContent{
		Design: services.CardContent{
			Heading:         "Suunnittelu ja mallinnus",
			Price:           designPrice.PriceToEuros(calculator.alvIncluded),
			SalePrice:       designPrice.SaleToEuros(calculator.alvIncluded),
			AdditionalPrice: 0,
			Comparisons: []services.ComparisonItem{
				{Name: "Suunnittelu ja mallinnus", IsIncluded: true},
				{Name: "Tulostus", IsIncluded: false},
				{Name: "Fyysinen toimitus", IsIncluded: false},
			},
		},

		Printing: services.CardContent{
			Heading:         "3D-tulostuspalvelu",
			Price:           printingPrice.PriceToEuros(calculator.alvIncluded),
			SalePrice:       printingPrice.SaleToEuros(calculator.alvIncluded),
			AdditionalPrice: calculator.material.PriceToEuros(),
			Comparisons: []services.ComparisonItem{
				{Name: "Suunnittelu ja mallinnus", IsIncluded: false},
				{Name: "Tulostus", IsIncluded: true},
				{Name: "Fyysinen toimitus", IsIncluded: true},
			},
		},

		Modeling: services.CardContent{
			Heading:         "3D-mallinnus",
			Price:           modelingPrice.PriceToEuros(calculator.alvIncluded),
			SalePrice:       modelingPrice.SaleToEuros(calculator.alvIncluded),
			AdditionalPrice: calculator.material.PriceToEuros(),
			Comparisons: []services.ComparisonItem{
				{Name: "Suunnittelu ja mallinnus", IsIncluded: true},
				{Name: "Tulostus", IsIncluded: true},
				{Name: "Fyysinen toimitus", IsIncluded: true},
			},
		},
	}

	component := services.PricingCards(&pageData)
	component.Render(r.Context(), w)
}

func ParseCalculatorData(r *http.Request) (calculatorInputs, error) {
	inputs := calculatorInputs{}
	if !validateCalculatorData(r) {
		return inputs, errors.New("Calculator data was invalid")
	}

	inputs.isEnterprise = r.PostFormValue("is-enterprise") != ""
	inputs.alvIncluded = r.PostFormValue("alv-included") != ""

	wantedMaterial := r.PostFormValue("material")
	for _, material := range business.AvailableMaterials {
		if material.Name == wantedMaterial {
			inputs.material = material
			continue
		}
	}
	if inputs.material.Name == "" {
		return calculatorInputs{}, errors.New(fmt.Sprintf("could not get material %s", wantedMaterial))
	}

	return inputs, nil
}

func validateCalculatorData(r *http.Request) bool {
	r.ParseForm()

	// the honeypots for the bots
	if (r.PostFormValue("honeypot") != "") {
		slog.Info("honeypot was hit, expecting a bot and terminating request")
		return false
	}
	if (r.PostFormValue("phonenumber") != "") {
		slog.Info("phonenumber (honeypot #2) was hit, expecting a bot and terminating request")
		return false
	}

	return true
}
