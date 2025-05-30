package handlers

import (
	"log/slog"
	"net/http"

	database "github.com/sakuexe/taurudesign/db/generated"
	"github.com/sakuexe/taurudesign/internal/email"
	"github.com/sakuexe/taurudesign/internal/httperrors"
	"github.com/sakuexe/taurudesign/internal/middleware"
	"github.com/sakuexe/taurudesign/internal/templates/contact"
	_ "modernc.org/sqlite"
)

func ContactEmailHandler(w http.ResponseWriter, r *http.Request) error {
	formData := contact.ContactFormData{}

	formData.Errors = validateFormData(r)

	formData.Email = r.PostFormValue("email")
	formData.Message = r.PostFormValue("message")

	if len(formData.Errors) > 0 {
		component := contact.Form(&formData)
		return httperrors.NewHttpError(http.StatusUnprocessableEntity, "", "", component)
	}

	slog.Info("Contact form request recieved", "email", formData.Email, "message", formData.Message)

	queries, ok := r.Context().Value(middleware.QueriesContextKey).(*database.Queries)
	if !ok {
		formData.Errors = append(formData.Errors, "Could not get a connection to the database")
		component := contact.Form(&formData)
		return httperrors.NewHttpError(http.StatusUnprocessableEntity, "", "", component)
	}

	dbError := queries.AddContactSubmission(r.Context(), database.AddContactSubmissionParams{
		Email:   formData.Email,
		Message: formData.Message,
	})

	// log the errors if they happen, but do not stop
	if dbError != nil {
		slog.Error("error saving form submission to database", "error", dbError.Error())
	}

	emailError := email.SendEmail(
		"Yhteydenotto taurudesign.com nettisivuilta",
		formData.Message,
		formData.Email,
	)
	if emailError != nil {
		slog.Error("error sending email", "error", emailError.Error())
	}

	// if the submission could not be saved AND the email failed,
	// only then show an error to the user
	if emailError != nil && dbError != nil {
		formData.Errors = append(formData.Errors, "Ei voitu lähettää yhteydenottoa, kokeile uudestaan.")
		component := contact.Form(&formData)
		return httperrors.NewHttpError(http.StatusServiceUnavailable, "", "", component)
	}

	component := contact.FormSuccess()
	return component.Render(r.Context(), w)
}

// validates if the given post request has the required fields (for contact form)
// if it does not returns a list of errors if found
func validateFormData(r *http.Request) []string {
	var errors []string = nil

	err := r.ParseForm(); if err != nil {
		slog.Error("could not parse contact email's form data", "error", err.Error())
		errors = append(errors, "yhteydenottolomakkeen tietoja ei voitu prosessoida")
	}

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
	if r.PostFormValue("message") == "" {
		errors = append(errors, "Viesti on pakollinen")
		slog.Debug("No message found from request", "PostForm", r.PostForm)
	}

	return errors
}
