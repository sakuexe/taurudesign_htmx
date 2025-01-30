package handlers

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/sakuexe/taurudesign/internal/security"
	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/contact"
	"github.com/sakuexe/taurudesign/internal/templates/index"
	"github.com/sakuexe/taurudesign/internal/templates/services"
)

func IndexHandler(writer http.ResponseWriter, request *http.Request) {
	layoutData := templates.LayoutData{}
	layoutData.New("Homepage", "Taurudesign Oy", "3D-tulostusta joustavasti")

	pageData := index.IndexData{}
	pageData.BenefitCards = []index.BenefitCard{
		{
			Heading: "Prototyyppien valmistus",
			Subheading: `3D-tulostus mahdollistaa erittäin nopean sekä edullisen
      prototyyppien valmistuksen. Tämä auttaa kehitysprosessia tekemällä 
      testaamisesta ja suunnittelusta tehokkaampaa sekä konkreettisempaa.`,
		},
		{
			Heading: "Kustannus-tehokkuus",
			Subheading: `3D-tulostus on muita valmistustekniikkoja halvempi.
      Tämä tekee siitä hyvän myös yksityishenkilöille, yrityksien lisäksi.`,
		},
		{
			Heading: "Suunnitteluvapaus ja luovuus",
			Subheading: `3D-tulostus mahdollistaa erittäin monimutkaisten ja 
      uniikkien tuotteiden valmistuksen. Jos tarpeeseesi ei löydy osaa
      tai muuta vastaavaa tuotetta, harkitse 3D-tulostusta.`,
		},
	}

	component := index.Index(&layoutData, &pageData)
	component.Render(request.Context(), writer)
}

func ServicesHandler(writer http.ResponseWriter, request *http.Request) {
	layoutData := templates.LayoutData{}
	layoutData.New("Services", "Palvelumme", "Taurudesign Oy")

	pageData := services.ServicesData{}
	pageData.ServiceCards = []services.ServiceCard{
		{
			ImageSrc: "static/images/placeholder-icon.svg",
			Heading:  "3D-tulostus",
			BodyText: `Löytyykö sinulta 3D-malli jonka haluat tulostaa? Meiltä on
      mahdollista saada tulostukset monella eri materiaalilla helposti ja
      nopeasti.`,
		},
		{
			ImageSrc: "static/images/placeholder-icon.svg",
			Heading:  "3D-mallinnus",
			BodyText: `Onko sinulla idea jonka haluat toteuttaa? Et tarvitse aikaisempaa
      kokemusta 3D-tulostuksesta sillä me autamme toteuttamaan ideasi!`,
		},
		{
			ImageSrc: "static/images/placeholder-icon.svg",
			Heading:  "Piirrustustyöt",
			BodyText: `Tarvitsetko apua tekemään ideastasi konkreettinen piirros? 
      Suunnittelemme työsi ja jätämme tulostuksen/jatkotyön sinulle.`,
		},
		{
			ImageSrc: "static/images/placeholder-icon.svg",
			Heading:  "Freelance",
			BodyText: `Tarvitseeko yrityksesi apuja kiireiseen sesonkiin? Etsitkö
      erityisosaamista prototyyppeihin tai osaksi kehityksen prosessia? Ota
      meihin yhteyttä!`,
		},
	}

	pageData.FreelancePoints = []services.FreelancePoint{
		{
			Emoji: "🤝",
			Text:  "Henkilökohtaista apua",
		},
		{
			Emoji: "✨",
			Text:  "Helppo tapa prototyypeille",
		},
		{
			Emoji: "🪙",
			Text:  "Halvempaa kuin omien laitteiden ja osaajien hankinta",
		},
		{
			Emoji: "🇫🇮",
			Text:  "Tuet kotimaista yhteistyötä",
		},
	}

	component := services.Index(&layoutData, &pageData)
	component.Render(request.Context(), writer)
}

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

  csrf, err := security.GenerateCsrfToken(32) // 32 bytes == 256 bits
  if err != nil {
		writer.WriteHeader(500)
    // TODO: make a 500 error page and redirect this to there
    writer.Write([]byte("csrf token generation is fucked"))
    return
  }

  pageData.CsrfToken = csrf
  encryptedCsrf, err := security.EncryptCsrfToken(csrf)
  if err != nil {
    // TODO: make a 500 error page and redirect this to there
    slog.Error("Could not encrypt csrf token", "error", err)
    writer.Write([]byte("csrf token generation is fucked"))
    return
  }

  csrfTokenCookie := http.Cookie{
    Name: "csrftoken",
    Value: encryptedCsrf,
    HttpOnly: false,
    Expires: time.Now().Add(12 * time.Hour),
    SameSite: http.SameSiteLaxMode,
  }
  http.SetCookie(writer, &csrfTokenCookie)

	component := contact.Index(&layoutData, &pageData)
	component.Render(request.Context(), writer)
}

