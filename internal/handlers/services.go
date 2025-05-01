package handlers

import (
    "net/http"

    "github.com/sakuexe/taurudesign/internal/templates"
    "github.com/sakuexe/taurudesign/internal/templates/services"
)

var Materials = map[string]services.Material{
    "pbt": {
        Name:       "PBT-muovi",
        PriceCents: 299,
    },
    "abs": {
        Name:       "ABS-muovi",
        PriceCents: 599,
    },
    "pvc": {
        Name:       "PVC-muovi",
        PriceCents: 849,
    },
}

func ServicesHandler(w http.ResponseWriter, r *http.Request) {
    layoutData := templates.LayoutData{}
    layoutData.New("Services", "Palvelumme", "Taurudesign Oy")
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
		CanIndex: true,
		CanFollow: true,
		PageUrl: "https://taurudesign.com/services",
	}

    pageData := services.ServicesData{}
    pageData.ServiceCards = []services.ServiceCard{
        {
            ImageSrc: "static/images/placeholder-icon.svg",
			// TODO: reimagine the wording of this (keep the service)
            Heading:  "3D-tulostus palvelu",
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
			// TODO: improve the second sentence
            BodyText: `Tarvitsetko mallistasi teknisen piiroksen jatkojalostusta varten? 
            Me pystymme tuottamaan sinulle yksityiskohtaisen.`,
        },
        {
            ImageSrc: "static/images/placeholder-icon.svg",
            Heading:  "Freelance",
			// TODO: rewrite this in a way that includes enterprise solutions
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

    // default values for the calculator
    pageData.Calculator.WorkType = services.WorkTypeFull
    pageData.Calculator.Materials = Materials
    pageData.Calculator.ChosenMaterial = "pbt"
    pageData.Calculator.PriceCents = calculatePrice(&pageData.Calculator)

    component := services.Index(&layoutData, &pageData)
    component.Render(r.Context(), w)
}

func CalculatorHandler(w http.ResponseWriter, r *http.Request) {
    calculator := GetCalculatorData(r)
    calculator.PriceCents = calculatePrice(&calculator)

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

func calculatePrice(calculator *services.CalculatorData) int {
    var basePrice int
    if calculator.WorkType == services.WorkTypeFull {
        basePrice = 2599
    }
    if calculator.WorkType == services.WorkTypePrint {
        basePrice = 1299
    }
    if calculator.WorkType == services.WorkTypeDesign {
        basePrice = 5499
        return basePrice
    }

    materialPrice := 0
    material, ok := Materials[calculator.ChosenMaterial]
    if ok {
        materialPrice = material.PriceCents
    }

    return basePrice + materialPrice
}
