package handlers

import (
    "net/http"

    "github.com/sakuexe/taurudesign/internal/security"
    "github.com/sakuexe/taurudesign/internal/templates"
    "github.com/sakuexe/taurudesign/internal/templates/contact"
)

func ContactHandler(writer http.ResponseWriter, request *http.Request) {
    layoutData := templates.LayoutData{}
    layoutData.New("Contact", "Yhteystiedot", "Taurudesign Oy")
    layoutData.ShowCta = true;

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

    csrfToken, err := security.GetCsrfToken(writer)
    if err != nil {
        http.Error(writer, err.Error(), 500)
    }
    pageData.CsrfToken = csrfToken

    component := contact.Index(&layoutData, &pageData)
    component.Render(request.Context(), writer)
}
