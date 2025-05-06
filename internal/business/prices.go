package business

import "math"

type ServiceType string

type ServicePrice struct {
	HourlyRateCents     int
	SalePriceCents       int
}

const (
	Design        ServiceType = "design"
	Printing      ServiceType = "printing"
	Modeling      ServiceType = "modeling"
	alvPercentage             = 25.5
)

var ServicePrices = map[ServiceType]ServicePrice{
	Design:   {1599,  0},
	Printing: {2599, 2199},
	Modeling: {3499, 0},
}

func excludeAlv(priceWithAlv int) float64 {
	alvMultiplier := 1 + (alvPercentage / 100)
	return math.Round(float64(priceWithAlv) / alvMultiplier)
}

func (p ServicePrice) PriceToEuros(alvIncluded bool) float64 {
	if !alvIncluded {
		return excludeAlv(p.HourlyRateCents) / 100
	}

	return float64(p.HourlyRateCents) / 100
}

func (p ServicePrice) SaleToEuros(alvIncluded bool) float64 {
	if !alvIncluded {
		return excludeAlv(p.SalePriceCents) / 100
	}

	return float64(p.SalePriceCents) / 100
}
