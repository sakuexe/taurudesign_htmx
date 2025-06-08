package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/sakuexe/taurudesign/internal/business"
	"github.com/sakuexe/taurudesign/internal/files"
	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/privacy"
)

func PrivacyHandler(w http.ResponseWriter, r *http.Request) error {
	layoutData := templates.LayoutData{}
	layoutData.Title = "Tietosuojaseloste"
	layoutData.HeroText.Header = "Tietosuojaseloste"

	// get the last modified date of the templ file
	parsedTime, err := time.Parse(time.RFC3339, files.GetPageModTime("privacy"))
	if err != nil {
		slog.Error("could not parse time from page mod time, using time.Now()", "error", err.Error(), "timestamp", files.GetPageModTime("privacy"))
		parsedTime = time.Now()
	}
	layoutData.HeroText.Subheader = fmt.Sprintf("Päivitety: %s", business.ConvertToFinnishTime(parsedTime).Format("02.01.2006"))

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
		PageUrl: "/privacy-policy",
	}

	component := privacy.Index(&layoutData)
	return component.Render(r.Context(), w)
}
