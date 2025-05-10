package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/sakuexe/taurudesign/internal/files"
	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/privacy"
)

func PrivacyHandler(w http.ResponseWriter, r *http.Request) {
	layoutData := templates.LayoutData{}
	layoutData.Title = "Tietosuojaseloste"
	layoutData.HeroText.Header = "Tietosuojaseloste"

	// get the last modified date of the templ file
	parsedTime, err := time.Parse(time.RFC3339, files.GetPageModTime("privacy"))
	if err != nil {
		slog.Error("could not parse time from page mod time, using time.Now()", "error", err.Error(), "timestamp", files.GetPageModTime("privacy"))
		parsedTime = time.Now()
	}
	layoutData.HeroText.Subheader = fmt.Sprintf("Päivitety: %s", parsedTime.Local().Format("02.01.2006"))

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
