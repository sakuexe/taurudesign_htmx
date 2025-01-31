package handlers

import (
	"net/http"

	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/services"
)


var Materials = []services.Material{
	{
    Name: "pbt",
    FriendlyName: "PBT-muovi",
  },
	{
    Name: "abs",
    FriendlyName: "ABS-muovi",
  },
	{
    Name: "pvc",
    FriendlyName: "PVC-muovi",
  },
}

func ServicesHandler(w http.ResponseWriter, r *http.Request) {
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

  pageData.Calculator.Materials = Materials
	component := services.Index(&layoutData, &pageData)
	component.Render(r.Context(), w)
}

func CalculatorHandler(w http.ResponseWriter, r *http.Request) {
	calculator := GetCalculatorData(r)

	component := services.CalculatorForm(&calculator)
	component.Render(r.Context(), w)
}

func GetCalculatorData(r *http.Request) services.CalculatorData {
	calculator := services.CalculatorData{}
	calculator.Materials = Materials
	r.ParseForm()

	workType := r.PostFormValue("work-type")
	if workType == string(services.WorkTypeFull) {
		calculator.WorkType = services.WorkTypeFull
	}
	if workType == string(services.WorkTypePrint) {
		calculator.WorkType = services.WorkTypePrint
	}
	if workType == string(services.WorkTypeDesign) {
		calculator.WorkType = services.WorkTypeDesign
	}
	calculator.ChosenMaterial = r.PostFormValue("material")

	return calculator
}
