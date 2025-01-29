package handlers

import (
	"html"
	"log/slog"
	"net/http"
	"time"

	"github.com/sakuexe/taurudesign/internal/templates/contact"
)

// TODO: include a csrf check here
func EmailSendHandler(w http.ResponseWriter, r *http.Request) {
	formData := contact.ContactFormData{}

	r.ParseForm()
  formData.Errors = validateFormData(r)

	formData.Email = html.EscapeString(r.PostFormValue("email"))
	formData.Message = html.EscapeString(r.PostFormValue("message"))

	if len(formData.Errors) > 0 {
		w.WriteHeader(422)
		component := contact.Form(&formData)
		component.Render(r.Context(), w)
		return
	}

	slog.Info("Contact form request recieved", "email", formData.Email, "message", formData.Message)

	// TODO: remove this before production
	time.Sleep(3 * time.Second)

	component := contact.FormSuccess()
	component.Render(r.Context(), w)
}

// validates if the given post request has the required fields (for contact form)
// if it does not returns a list of errors if found
func validateFormData(r *http.Request) []string {
  var errors []string = nil

	// check for honeypot
	// (it will only be filled by bots and bad actors, because it is hidden)
  if (r.PostFormValue("honeypot") != "") {
    errors = append(errors, "Virheellinen pyyntö")
		slog.Info("Honeypot was filled inside the request", "PostForm", r.PostForm)
  }
  if (r.PostFormValue("email") == "") {
    errors = append(errors, "Sähköposti on pakollinen")
		slog.Debug("No email found from reques.", "PostForm", r.PostForm)
  }
  if (r.PostFormValue("message") == "") {
    errors = append(errors, "Viesti on pakollinen")
		slog.Debug("No message found from request", "PostForm", r.PostForm)
  }

  return errors
}
