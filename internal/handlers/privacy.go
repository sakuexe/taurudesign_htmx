package handlers

import (
	"net/http"

	"github.com/sakuexe/taurudesign/internal/files"
	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/privacy"
)

func PrivacyHandler(w http.ResponseWriter, r *http.Request) {
	layoutData := templates.LayoutData{}
	layoutData.Title = "Tietosuojaseloste"
	layoutData.HeroText.Header = "Tietosuojaseloste"
	layoutData.HeroText.Subheader = files.GetPageModTime("privacy")
	layoutData.ShowCta = true
	layoutData.Seo = templates.SeoMetadata{
		Description: "Mihin Taurudesign käyttää tietojasi? " +
		"Lue kaikki tarvittava tältä sivulta!",
		Keywords: []string{
			"Taurudesign",
			"3D-tulostus",
			"GDPR",
			"Tietosuoja",
			"EU",
		},
		CanIndex: true,
		CanFollow: true,
		PageUrl: "https://taurudesign.com/privacy-policy",
	}

	component := privacy.Index(&layoutData)
	component.Render(r.Context(), w)
}
