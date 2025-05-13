package handlers

import (
	"net/http"

	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/services"
)

func ServicesHandler(w http.ResponseWriter, r *http.Request) {
	layoutData := templates.LayoutData{}
	layoutData.New("Palvelut", "Palvelumme", "Taurudesign Oy")
	layoutData.ShowCta = true
	layoutData.Seo = templates.SeoMetadata{
		Description: "Taurudesign tarjoaa asiakkailleen laadukkaita " +
			"ja -mallinnuspalveluja. Erikoistumme 3D-mallien toteuttamiseen " +
			"ja räätälöimme ratkaisuja tarpeidesi mukaan. Ota yhteyttä, " +
			"jos tarvitset apua tai olet kiinnostunut siitä miten 3D-tulostus " +
			"voisi auttaa sinua.",
		Keywords: []string{
			"Taurudesign",
			"3D-tulostus",
			"3D-tulostuspalvelu",
			"3D-mallinnus",
			"3D-printterit",
			"Freelance",
		},
		CanIndex:  true,
		CanFollow: true,
		PageUrl:   "https://taurudesign.com/services",
	}

	component := services.Index(&layoutData)
	component.Render(r.Context(), w)
}
