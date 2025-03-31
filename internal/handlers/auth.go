package handlers

import (
	"log/slog"
	"net/http"

	"github.com/sakuexe/taurudesign/internal/security"
	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/auth"
)

func LoginPageHandler(w http.ResponseWriter, r *http.Request) {
    layoutData := templates.LayoutData{}
    layoutData.New("Login", "Hallintapaneeli", "Kirjaudu sisään")

    csrfToken, err := security.GetCsrfToken(w)
    if err != nil {
        http.Error(w, err.Error(), 500)
    }

    component := auth.Login(&layoutData, csrfToken)
    component.Render(r.Context(), w)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
    formData := auth.LoginFormData{}

    r.ParseForm()
    formData.Errors = validateLoginFormData(r)

    formData.Email = r.PostFormValue("email")
    formData.Password = r.PostFormValue("password")
    formData.CsrfToken = r.PostFormValue("csrftoken")

    if len(formData.Errors) > 0 {
        w.WriteHeader(422)
        component := auth.LoginForm(&formData)
        component.Render(r.Context(), w)
        return
    }

    slog.Info("Login request recieved", "email", formData.Email, "password", formData.Password)

    component := auth.LoginForm(&formData)
    component.Render(r.Context(), w)
}

// validates if the given post request has the required fields (for contact form)
// if it does not returns a list of errors if found
func validateLoginFormData(r *http.Request) []string {
    var errors []string = nil

    // check for honeypot
    // (it will only be filled by bots and bad actors, because it is hidden)
    if r.PostFormValue("honeypot") != "" {
        errors = append(errors, "Virheellinen pyyntö")
        slog.Info("Honeypot was filled inside the request", "PostForm", r.PostForm)
    }
    if r.PostFormValue("email") == "" {
        errors = append(errors, "Sähköposti on pakollinen")
        slog.Debug("No email found from reques.", "PostForm", r.PostForm)
    }
    if r.PostFormValue("password") == "" {
        errors = append(errors, "Salasana on pakollinen")
        slog.Debug("No message found from request", "PostForm", r.PostForm)
    }

    // TODO: add auth login logic here

    return errors
}
