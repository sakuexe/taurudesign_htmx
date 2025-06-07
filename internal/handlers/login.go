package handlers

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	database "github.com/sakuexe/taurudesign/db/generated"
	"github.com/sakuexe/taurudesign/internal/auth"
	"github.com/sakuexe/taurudesign/internal/httperrors"
	"github.com/sakuexe/taurudesign/internal/middleware"
	"github.com/sakuexe/taurudesign/internal/security"
	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/login"
	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

func LoginPageHandler(w http.ResponseWriter, r *http.Request) error {
	layoutData := templates.LayoutData{}
	layoutData.New("Login", "Hallintapaneeli", "Kirjaudu sisään")
	errorMessage := ""

	err := security.SetCsrfToken(&w)
	if err != nil {
		return httperrors.NewHttpError(http.StatusInternalServerError, err.Error(), "", nil)
	}

	if r.URL.Query().Get("error") == "internalservererror" {
		errorMessage = "An error occured server side"
	}

	component := login.Login(&layoutData, errorMessage)
	return component.Render(r.Context(), w)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) error {
	formData := login.LoginFormData{}

	formData.Errors = validateLoginFormData(r)

	formData.Username = strings.TrimSpace(r.PostFormValue("username"))
	formData.Password = strings.TrimSpace(r.PostFormValue("password"))

	if len(formData.Errors) > 0 {
		component := login.LoginForm(&formData)
		return httperrors.NewHttpError(http.StatusUnprocessableEntity, "", "", component)
	}

	queries, ok := r.Context().Value(middleware.QueriesContextKey).(*database.Queries)
	if !ok {
		slog.Error("Could not get queries object from http.Request.Context")
		formData.Errors = append(formData.Errors, "Internal server error while prepairing database query")
		component := login.LoginForm(&formData)
		return httperrors.NewHttpError(http.StatusUnprocessableEntity, "", "", component)
	}

	slog.Debug("Login request recieved", "username", formData.Username, "password", strings.Repeat("*", len(formData.Password)))

	currentUser, err := queries.GetUser(r.Context(), formData.Username)
	if err != nil {
		slog.Warn("Could not fetch user from database", "error", err.Error(), "username", formData.Username)
		formData.Errors = append(formData.Errors, "Username/password is invalid")
		component := login.LoginForm(&formData)
		return httperrors.NewHttpError(http.StatusUnauthorized, "", "", component)
	}

	passwordMatchError := bcrypt.CompareHashAndPassword([]byte(currentUser.Password), []byte(formData.Password))
	if passwordMatchError != nil {
		slog.Warn(
			"Passwords do not match",
			"error", passwordMatchError.Error(),
			"username", formData.Username,
			"password", formData.Password)
		formData.Errors = append(formData.Errors, "Username/password is invalid")
		component := login.LoginForm(&formData)
		return httperrors.NewHttpError(http.StatusUnauthorized, "", "", component)
	}

	stringID := strconv.Itoa(int(currentUser.UserID))
	token, err := auth.GenerateJWT(stringID, currentUser.IsAdmin)
	if err != nil {
		formData.Errors = append(formData.Errors, "Could not generate an authentication token")
		component := login.LoginForm(&formData)
		return httperrors.NewHttpError(http.StatusInternalServerError, err.Error(), "", component)
	}

	auth.SetJWT(&w, token)

	// redirect back to the page that the user came from
	// uses hx-val in the frontend to pass the query string to the request
	// https://htmx.org/attributes/hx-vals/
	redirect := r.PostFormValue("redirect")
	if redirect == "" {
		// if no redirect query is set, use the dashboard route as default
		redirect = "/dashboard/"
	}

	w.Header().Set("HX-Redirect", redirect) // make htmx do a full page redirect
	http.Redirect(w, r, redirect, http.StatusNoContent)
	return nil
}

// validates if the given post request has the required fields (for contact form)
// if it does not returns a list of errors if found
func validateLoginFormData(r *http.Request) []string {
	var errors []string = nil

	err := r.ParseForm(); if err != nil {
		slog.Error("could not parse login form data", "error", err.Error())
		errors = append(errors, "kirjautumispyyntöä ei voitu prosessoida")
	}

	// check for honeypot
	// (it will only be filled by bots and bad actors, because it is hidden)
	if r.PostFormValue("honeypot") != "" {
		errors = append(errors, "Virheellinen pyyntö")
		slog.Info("Honeypot was filled inside the request", "PostForm", r.PostForm)
	}
	if r.PostFormValue("username") == "" {
		errors = append(errors, "Käyttäjätunnus on pakollinen")
		slog.Debug("No username was found from request.", "PostForm", r.PostForm)
	}
	if r.PostFormValue("password") == "" {
		errors = append(errors, "Salasana on pakollinen")
		slog.Debug("No message found from request", "PostForm", r.PostForm)
	}

	return errors
}
