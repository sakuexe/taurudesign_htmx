package business

type Material struct {
	Name       string
	PriceCents int
}

var AvailableMaterials = []Material{
	{
		Name:       "PLA-muovi",
		PriceCents: 99,
	},
	{
		Name:       "PETG-muovi",
		PriceCents: 149,
	},
	{
		Name:       "ABS-muovi",
		PriceCents: 199,
	},
	{
		Name:       "Erikoismateriaalit",
		PriceCents: 1099,
	},
}

func (m Material) PriceToEuros() float64 {
	return float64(m.PriceCents) / 100
}
