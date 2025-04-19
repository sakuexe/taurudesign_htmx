package handlers

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	workpage "github.com/sakuexe/taurudesign/internal/templates/work_page"
)

func PriorWorkEmailHandler(w http.ResponseWriter, r *http.Request) {
	formData := workpage.InterestFormData{}
	r.ParseForm()

  // get all the form values, so that the user does not lose any
  // input data between requests
	formData.Id, formData.Errors = validateWorkEmailForm(r)
	formData.CsrfToken = r.PostFormValue("csrftoken")
	formData.Email = r.PostFormValue("email")

  // early return if errors are found
	if len(formData.Errors) > 0 {
		w.WriteHeader(422)
		component := workpage.InterestForm(&formData)
		component.Render(r.Context(), w)
		return
	}

  time.Sleep(3 * time.Second)

	component := workpage.SuccessForm()
	component.Render(r.Context(), w)
}

// validates if the given post request has the required fields (for contact form)
// if it does not returns a list of errors if found
func validateWorkEmailForm(r *http.Request) (int, []string) {
	var errors []string = nil

	// check for honeypot
	// (it will only be filled by bots and bad actors, because it is hidden)
	if r.PostFormValue("honeypot") != "" {
		errors = append(errors, "Virheellinen pyyntö")
		slog.Warn("'honeypot' was filled inside request to /email/work")
	}

	if r.PostFormValue("id") == "" {
		errors = append(errors, "Virheellinen pyyntö")
		slog.Warn("'id' not given inside request to /email/work")
	}

	if r.PostFormValue("email") == "" {
		errors = append(errors, "Sähköposti on pakollinen")
		slog.Debug("No 'email' found in request.", "PostForm", r.PostForm)
	}

	id, err := strconv.Atoi(r.PostFormValue("id"))
	if err != nil {
		errors = append(errors, "Työn id:ssä on virhe")
		slog.Debug("Could not convert 'id' to int.", "id", r.PostFormValue("id"))
	}

	return id, errors
}
