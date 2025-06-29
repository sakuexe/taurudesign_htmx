package business

import "math"

type ServiceType string

const (
	ServiceTypeDesign   ServiceType = "Design"
	ServiceTypePrinting ServiceType = "Printing"
	ServiceTypeModeling ServiceType = "Modeling"
	alvPercentage                   = 25.5
)

func excludeAlv(priceWithAlv int64) float64 {
	alvMultiplier := 1 + (alvPercentage / 100)
	return math.Round(float64(priceWithAlv) / alvMultiplier)
}

// convert the price in cents to euros with or without alv
func PriceToEuros(priceCents int64, alvIncluded bool) float64 {
	if !alvIncluded {
		return excludeAlv(priceCents) / 100
	}

	return float64(priceCents) / 100
}
