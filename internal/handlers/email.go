package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/sakuexe/taurudesign/internal/templates/contact"
)

func EmailSendHandler(w http.ResponseWriter, r *http.Request) {
	formData := contact.ContactFormData{}

	r.ParseForm()
	fmt.Println(r.PostForm)

	// check for honeypot
	// (it will only be filled by bots and bad actors, because it is hidden)
	honeypot, ok := r.PostForm["honeypot"]
	if ok && len(honeypot) != 0 && honeypot[0] != "" {
		slog.Warn("Honeypot was hit in the contact form", "PostForm", r.PostForm)
		formData.Errors = append(formData.Errors, "Virheelliset tiedot annettu")
	}

	email, ok := r.PostForm["email"]
	if !ok || email[0] == "" {
		slog.Debug("No email found from request.", "PostForm", r.PostForm)
		formData.Errors = append(formData.Errors, "Sähköposti on pakollinen")
	}

	message, ok := r.PostForm["message"]
	if !ok || message[0] == "" {
		slog.Debug("No message found from request.", "PostForm", r.PostForm)
		formData.Errors = append(formData.Errors, "Viesti on pakollinen")
	}

	formData.Email = email[0]
	formData.Message = message[0]

	if len(formData.Errors) > 0 {
		w.WriteHeader(422)
		component := contact.Form(&formData)
		component.Render(r.Context(), w)
		return
	}

	slog.Info("Form request recieved", "email", email, "message", message)

	// TODO: remove this before production
	time.Sleep(3 * time.Second)

	component := contact.FormSuccess()
	component.Render(r.Context(), w)
}
