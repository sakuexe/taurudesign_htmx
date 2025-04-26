package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/sakuexe/taurudesign/internal/auth"
	"github.com/sakuexe/taurudesign/internal/middleware"
	database "github.com/sakuexe/taurudesign/internal/queries"
	"github.com/sakuexe/taurudesign/internal/security"
	"github.com/sakuexe/taurudesign/internal/templates"
	"github.com/sakuexe/taurudesign/internal/templates/login"
	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

func LoginPageHandler(w http.ResponseWriter, r *http.Request) {
    layoutData := templates.LayoutData{}
    layoutData.New("Login", "Hallintapaneeli", "Kirjaudu sisään")
	errorMessage := ""

    err := security.SetCsrfToken(&w)
    if err != nil {
        http.Error(w, err.Error(), 500)
		return
    }

	if r.URL.Query().Get("error") == "internalservererror" {
		errorMessage = "An error occured server side"
	}

    component := login.Login(&layoutData, errorMessage)
    component.Render(r.Context(), w)
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
    formData := login.LoginFormData{}

    r.ParseForm()
    formData.Errors = validateLoginFormData(r)

    formData.Username = r.PostFormValue("username")
    formData.Password = r.PostFormValue("password")

    if len(formData.Errors) > 0 {
        w.WriteHeader(http.StatusUnprocessableEntity)
        component := login.LoginForm(&formData)
        component.Render(r.Context(), w)
        return
    }

    queries, ok := r.Context().Value(middleware.QueriesContextKey).(*database.Queries)
    if !ok {
        slog.Error("Could not get queries object from http.Request.Context")
        formData.Errors = append(formData.Errors, "Internal server error while prepairing database query")
        component := login.LoginForm(&formData)
        component.Render(r.Context(), w)
        return
    }

    slog.Info("Login request recieved", "email", formData.Username, "password", formData.Password)

    currentUser, err := queries.GetUser(r.Context(), formData.Username)
    if err != nil {
        slog.Error(fmt.Sprintf("Could not fetch user '%s' from database", formData.Username), "error", err, "reason", "username")
        formData.Errors = append(formData.Errors, "Username/password is invalid")
        component := login.LoginForm(&formData)
        w.WriteHeader(http.StatusUnauthorized)
        component.Render(r.Context(), w)
        return
    }

    passwordMatchError := bcrypt.CompareHashAndPassword([]byte(currentUser.Password), []byte(formData.Password))
    if passwordMatchError != nil {
        slog.Error(
            "Passwords do not match",
            "error", passwordMatchError.Error(),
            "username", formData.Username,
            "password", formData.Password)
        formData.Errors = append(formData.Errors, "Username/password is invalid")
        component := login.LoginForm(&formData)
        w.WriteHeader(http.StatusUnauthorized)
        component.Render(r.Context(), w)
        return
    }

	stringId := strconv.Itoa(int(currentUser.UserID))
    token, err := auth.GenerateJWT(stringId, currentUser.IsAdmin)
    if err != nil {
        slog.Error("Error while generating JWT token", "error", err.Error())
        formData.Errors = append(formData.Errors, "Could not generate an authentication token")
        component := login.LoginForm(&formData)
        w.WriteHeader(http.StatusInternalServerError)
        component.Render(r.Context(), w)
        return
    }

    auth.SetJWT(&w, token)

	// redirect back to the page that the user came from
	// uses hx-val in the frontend to pass the query string to the request
	// https://htmx.org/attributes/hx-vals/
	redirect := r.PostFormValue("redirect")
	if (redirect == "") {
		// if no redirect query is set, use the dashboard route as default
		redirect = "/dashboard/"
	}

	w.Header().Set("HX-Redirect", redirect) // make htmx do a full page redirect
    http.Redirect(w, r, redirect, http.StatusNoContent)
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
