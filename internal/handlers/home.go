package handlers

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/sakuexe/taurudesign/internal/templates/index"
	"github.com/sakuexe/taurudesign/internal/templates/services"
)

func IndexHandler(writer http.ResponseWriter, request *http.Request) {
  pageData := index.IndexData{}
  pageData.Layout.New("Homepage", "Taurudesign Oy", "3D-tulostusta joustavasti")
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

	component := index.Index(&pageData)
	component.Render(request.Context(), writer)
}

func ServicesHandler(writer http.ResponseWriter, request *http.Request) {
  pageData := services.ServicesData{}
  pageData.Layout.New("Services", "Palvelumme", "Taurudesign Oy")

	component := services.Index(&pageData)
	component.Render(request.Context(), writer)
}

func WorkHandler(writer http.ResponseWriter, request *http.Request) {
	id := request.PathValue("id") // get the variable from url
  slog.Info("hitting work handler", "work", id)
	fmt.Fprintf(writer, "Fetched work with id: %v\n", id)
}
