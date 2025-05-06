package business

type Material struct {
	Name       string
	PriceCents int
}

var AvailableMaterials = []Material{
	{
		Name:       "PLA-muovi",
		PriceCents: 49,
	},
	{
		Name:       "PETG-muovi",
		PriceCents: 109,
	},
	{
		Name:       "ABS-muovi",
		PriceCents: 129,
	},
	{
		Name:       "Erikoismateriaalit",
		PriceCents: 1299,
	},
}

func (m Material) PriceToEuros() float64 {
	return float64(m.PriceCents) / 100
}
