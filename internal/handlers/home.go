package handlers

import (
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"

	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/contact"
	"github.com/sakuexe/taurudesign/internal/templates/index"
	"github.com/sakuexe/taurudesign/internal/templates/services"
	"github.com/sakuexe/taurudesign/internal/templates/works"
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

func WorksHandler(writer http.ResponseWriter, request *http.Request) {
	layoutData := templates.LayoutData{}
	layoutData.New("Works", "Töitämme", "Taurudesign Oy")

	pageData := works.WorksData{}
	// create dummy data
	for index := range 5 {
		imageUrl := ""
		if (rand.IntN(5) < 4) {
			imageUrl = "/static/images/placeholder.png"
		}

		pageData.Thumbnails = append(pageData.Thumbnails, works.WorkThumbnail{
			Id:       index + 1,
			ImageSrc: imageUrl,
			Title:    fmt.Sprintf("Esimerkkituote #%d", index+1),
		})
	}

  pageData.Thumbnails[rand.IntN(5)].Title = "Miljoona makapakaa ja silai etti tiedetteekkee ei voiolla"

	component := works.Index(&layoutData, &pageData)
	component.Render(request.Context(), writer)
}

func ContactHandler(writer http.ResponseWriter, request *http.Request) {
	layoutData := templates.LayoutData{}
	layoutData.New("Contact", "Yhteystiedot", "Taurudesign Oy")

  pageData := contact.ContactData{}
  pageData.ContactCards = []contact.ContactCard{
    {
      Title: "Sähköposti",
      ImageSrc: "/static/images/icons/email.svg",
      ContactInfo: []contact.ContactLink{
        {
          Text: "taurudesign@gmail.com",
          Link: "",
        },
      },
    },
    {
      Title: "Y-tunnus",
      ImageSrc: "/static/images/icons/id.svg",
      ContactInfo: []contact.ContactLink{
        {
          Text: "3296219-1",
          Link: "",
        },
      },
    },
    {
      Title: "Sosiaalinen media",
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
      Name: "Jere Tauru",
      Title: "Toimitusjohtaja, Kone- ja tuotantotekniikka",
      Links: []string{
        "https://www.instagram.com/jeretauru/",
        "https://www.linkedin.com/in/jere-tauru-85bb11220/",
        "mailto:jeretauru@gmail.com",
      },
    },
    {
      Name: "Tom Kuitunen",
      Title: "Projektipäällikkö, Kone- ja tuotantotekniikka",
      Links: []string{
        "mailto:tomkuitunen02@gmail.com",
        "https://www.linkedin.com/in/tom-kuitunen-9560ab29a/",
      },
    },
    {
      Name: "Saku Karttunen",
      Title: "Teknologia ja viestintä, Tieto ja viestintätekniikan insinööri",
      Links: []string{
        "mailto:saku.karttunen@gmail.com",
        "https://www.linkedin.com/in/sakukarttunen/",
        "https://sakukarttunen.com/",
      },
    },
  }

	component := contact.Index(&layoutData, &pageData)
	component.Render(request.Context(), writer)
}

func WorkHandler(writer http.ResponseWriter, request *http.Request) {
	id := request.PathValue("id") // get the variable from url
	slog.Info("hitting work handler", "work", id)
	fmt.Fprintf(writer, "Fetched work with id: %v\n", id)
}
