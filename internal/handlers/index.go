package handlers

import (
	"errors"
	"net/http"

	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/index"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) error {
	layoutData := templates.LayoutData{}
	layoutData.Title = "Kotisivu"
	layoutData.ShowCta = true
	layoutData.ShowHero = true
	layoutData.Seo = templates.SeoMetadata{
		Description: "Taurudesign on suomalainen 3D-tulostusyritys " +
		"joka tekee 3D-tulostuksesta helpompaa ja saavutettavampaa " +
		"Kolmen hengen tiimimme tarjoaa asiantuntevaa palvelua ja laadukkaita " +
		"tulostuksia projektiin kuin projektiin.",
		Keywords: []string{
			"Taurudesign",
			"3D-tulostus",
			"3D-tulostuspalvelu",
			"3D-mallinnus",
			"3D-printterit",
			"Suomi",
		},
		CanIndex: true,
		CanFollow: true,
		PageUrl: "",
	}

	return errors.New("something went fucky wucky")

	pageData := index.IndexData{}
	pageData.BenefitCards = []index.BenefitCard{
		{
			Heading: "Prototyyppien valmistus",
			Subheading: `3D-tulostus mahdollistaa erittäin nopean sekä edullisen
            prototyyppien valmistuksen. Tämä auttaa kehitysprosessia tekemällä 
            testaamisesta ja suunnittelusta tehokkaampaa sekä konkreettisempaa.`,
		},
		{
			Heading: "Kustannustehokkuus",
			Subheading: `3D-tulostus on muita valmistustekniikkoja halvempi.
            Korjaamalla rikki menneitä osia, vältät uuden ostamisen ja säästät
			lompakon lisäksi myös luontoa.`,
		},
		{
			Heading: "Suunnitteluvapaus ja luovuus",
			Subheading: `3D-tulostus mahdollistaa erittäin monimutkaisten ja 
            uniikkien tuotteiden valmistuksen. Jos tarpeeseesi ei löydy osaa
            tai muuta vastaavaa tuotetta, harkitse 3D-tulostusta.`,
		},
	}

	component := index.Index(&layoutData, &pageData)
	return component.Render(r.Context(), w)
}
