package business

import "math"

type ServiceType string

type ServicePrice struct {
	HourlyPriceCents int
	SalePriceCents   int
}

const (
	Design ServiceType = "design"
	Printing ServiceType = "printing"
	Modeling ServiceType = "modeling"
	alvPercentage = 25.5
)

var ServicePrices = map[ServiceType]ServicePrice{
	Design: {3299, 0},
	Printing: {2599, 2299},
	Modeling: {2599, 0},
}

func excludeAlv(priceWithAlv int) float64 {
	alvMultiplier := 1 + (alvPercentage / 100)
	return math.Round(float64(priceWithAlv) / alvMultiplier)
}

func (p ServicePrice) PriceToEuros(alvIncluded bool) float64 {
	if !alvIncluded {
		 return excludeAlv(p.HourlyPriceCents) / 100
	}

	return float64(p.HourlyPriceCents) / 100
}

func (p ServicePrice) SaleToEuros(alvIncluded bool) float64 {
	if !alvIncluded {
		return excludeAlv(p.SalePriceCents) / 100
	}

	return float64(p.SalePriceCents) / 100
}
