package handlers

import (
	"net/http"
	"time"

	"github.com/sakuexe/taurudesign/internal/security"
	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/contact"
)

func ContactHandler(writer http.ResponseWriter, request *http.Request) {
	layoutData := templates.LayoutData{}
	layoutData.New("Contact", "Yhteystiedot", "Taurudesign Oy")

	pageData := contact.ContactData{}
	pageData.ContactCards = []contact.ContactCard{
		{
			Title:    "Sähköposti",
			ImageSrc: "/static/images/icons/email.svg",
			ContactInfo: []contact.ContactLink{
				{
					Text: "taurudesign@gmail.com",
					Link: "",
				},
			},
		},
		{
			Title:    "Y-tunnus",
			ImageSrc: "/static/images/icons/id.svg",
			ContactInfo: []contact.ContactLink{
				{
					Text: "3296219-1",
					Link: "",
				},
			},
		},
		{
			Title:    "Sosiaalinen media",
			ImageSrc: "/static/images/icons/instagram.svg",
			ContactInfo: []contact.ContactLink{
				{
					Text: "Instagram: @taurudesign",
					Link: "https://www.instagram.com/taurudesign/",
				},
				{
					Text: "Facebook: Taurudesign",
					Link: "https://www.facebook.com/taurudesign",
				},
			},
		},
	}

	pageData.StaffCards = []contact.StaffCard{
		{
			Name:  "Jere Tauru",
			Title: "Toimitusjohtaja, Kone- ja tuotantotekniikka",
			Links: []string{
				"mailto:jeretauru@gmail.com",
				"https://www.linkedin.com/in/jere-tauru-85bb11220/",
				"https://www.instagram.com/jeretauru/",
			},
		},
		{
			Name:  "Tom Kuitunen",
			Title: "Projektipäällikkö, Kone- ja tuotantotekniikka",
			Links: []string{
				"mailto:tomkuitunen02@gmail.com",
				"https://www.linkedin.com/in/tom-kuitunen-9560ab29a/",
			},
		},
		{
			Name:  "Saku Karttunen",
			Title: "Teknologia ja viestintä, Tieto ja viestintätekniikan insinööri",
			Links: []string{
				"mailto:saku.karttunen@gmail.com",
				"https://www.linkedin.com/in/sakukarttunen/",
				"https://sakukarttunen.com/",
			},
		},
	}

  csrf, err := security.GenerateCsrfToken()
  if err != nil {
		writer.WriteHeader(500)
    // TODO: make a 500 error page and redirect this to there
    writer.Write([]byte("csrf token generation is fucked"))
    return
  }

  pageData.CsrfToken = csrf
  csrfTokenCookie := http.Cookie{
    Name: "csrftoken",
    Value: csrf,
    HttpOnly: false,
    Expires: time.Now().Add(12 * time.Hour),
    SameSite: http.SameSiteLaxMode,
  }
  http.SetCookie(writer, &csrfTokenCookie)

	component := contact.Index(&layoutData, &pageData)
	component.Render(request.Context(), writer)
}

