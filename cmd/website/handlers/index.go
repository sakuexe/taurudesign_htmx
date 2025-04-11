package handlers

import (
    "net/http"

    "github.com/sakuexe/taurudesign/internal/templates"
    "github.com/sakuexe/taurudesign/internal/templates/index"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
    layoutData := templates.LayoutData{}
    layoutData.New("Homepage", "Taurudesign Oy", "3D-tulostusta joustavasti")
    layoutData.ShowCta = true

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
    component.Render(r.Context(), w)
}
