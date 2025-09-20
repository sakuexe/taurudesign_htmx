package handlers

import (
	"net/http"

	"github.com/sakuexe/taurudesign/internal/httperrors"
	"github.com/sakuexe/taurudesign/internal/security"
	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/components"
	"github.com/sakuexe/taurudesign/internal/templates/contact"
)

func ContactHandler(writer http.ResponseWriter, request *http.Request) error {
	layoutData := templates.LayoutData{}
	layoutData.New("Yhteystiedot", "Yhteystiedot", "Taurudesign Oy")
	layoutData.ShowCta = false
	layoutData.Seo = templates.SeoMetadata{
		Description: "Heräsikö kiinnostus? Ota yhteyttä asiantuntevaan " +
			"tiimiimme! Olemme valmiita vastaamaan heränneisiin kysymyksiin " +
			"ja auttamaan sinua päättämään toteutustapa. Pyydä tarjousta rohkeasti!",
		Keywords: []string{
			"Taurudesign",
			"Yhteydentto",
			"Kotimainen",
			"Suomalainen",
			"Sähköposti",
		},
		CanIndex:  true,
		CanFollow: true,
		PageUrl:   "/contact",
	}

	pageData := contact.ContactData{}
	pageData.StaffCards = []contact.StaffCard{
		{
			Name:     "Jere Tauru",
			ImageUrl: "/static/images/staff/jere.webp",
			Title:    "Toimitusjohtaja, Kone- ja tuotantotekniikka",
			Links: map[components.IconType]string{
				components.IconTypeEmail:     "mailto:taurujere@gmail.com",
				components.IconTypeLinkedin:  "https://www.linkedin.com/in/jere-tauru-85bb11220/",
				components.IconTypeInstagram: "https://www.instagram.com/jeretauru/",
			},
		},
		{
			Name:     "Tom Kuitunen",
			ImageUrl: "/static/images/staff/tom.webp",
			Title:    "Projektipäällikkö, Kone- ja tuotantotekniikka",
			Links: map[components.IconType]string{
				components.IconTypeEmail:    "mailto:tomkuitunen02@gmail.com",
				components.IconTypeLinkedin: "https://www.linkedin.com/in/tom-kuitunen-9560ab29a/",
			},
		},
		{
			Name:     "Saku Karttunen",
			ImageUrl: "/static/images/staff/saku.webp",
			Title:    "Teknologia ja viestintä, Tieto ja viestintätekniikan insinööri",
			Links: map[components.IconType]string{
				components.IconTypeEmail:    "mailto:saku.karttunen@gmail.com",
				components.IconTypeLinkedin: "https://www.linkedin.com/in/sakukarttunen/",
				components.IconTypeWebsite:  "https://sakukarttunen.com/",
			},
		},
	}

	err := security.SetCsrfToken(&writer)
	if err != nil {
		return httperrors.NewHttpError(http.StatusInternalServerError, err.Error(), "", nil)
	}

	component := contact.Index(&layoutData, &pageData)
	return component.Render(request.Context(), writer)
}
