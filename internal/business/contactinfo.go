package business

type SocialMediaLink struct {
	Label string
	Link  string
	Tag   string
}

const (
	Address = "Valtakatu 7, 05800 Hyvinkää"
	Email   = "taurudesign@gmail.com"
	Id      = "3296219-1"
)

var SocialMedias = []SocialMediaLink{
	{
		"Linkedin",
		"https://www.linkedin.com/company/taurudesign",
		"company/taurudesign",
	},
	{
		"Instagram",
		"https://www.instagram.com/taurudesign/",
		"@taurudesign",
	},
}
