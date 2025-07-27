package httperrors

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/a-h/templ"
	"github.com/sakuexe/taurudesign/internal/templates/errorpages"
)

type HttpError struct {
	StatusCode       int
	TechnicalMessage string // message for logging
	FriendlyMessage  string // message for the user
	Component        templ.Component
}

func (e *HttpError) Error() string {
	return e.TechnicalMessage
}

func NewHttpError(statusCode int, message string, friendlyMessage string, component templ.Component,) *HttpError {
	if friendlyMessage == "" && statusCode != http.StatusNotFound {
		friendlyMessage = DefaultServerErrorMessage
	} else if friendlyMessage == "" && statusCode == http.StatusNotFound {
		friendlyMessage = DefaultNotFoundErrorMessage
	}

	return &HttpError{
		StatusCode:       statusCode,
		TechnicalMessage: message,
		FriendlyMessage:  friendlyMessage,
		Component:        component,
	}
}

const (
	DefaultServerErrorMessage = "Palvelimella tapahtui virhe..."
	DefaultNotFoundErrorMessage = "Sivua ei löytynyt tai sitä ei ole olemassa"
)

// converts a handler that returns an error into a normal handlerfunc
// that can be passed to a route
func ErrorHandler(h func(w http.ResponseWriter, r *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := h(w, r)

		// no errors happened
		if err == nil {
			return
		}

		var httpErr *HttpError

		// error is not a http error
		if !errors.As(err, &httpErr) {
			slog.Error("Handler returned error", "error", err.Error(), "status", http.StatusInternalServerError, "path", r.URL.Path)

			// the default the status code is 500
			w.WriteHeader(http.StatusInternalServerError)

			// render the server error page
			component := errorpages.ServerError(http.StatusInternalServerError, DefaultServerErrorMessage)
			err = component.Render(r.Context(), w)
			if err != nil {
				slog.Error("could not render the component", "err", err.Error(), "component", "ServerError")
			}
			return
		}

		// only log errors where there is a message to be logged
		if httpErr.TechnicalMessage != "" {
			slog.Error("error from handler", "err", err.Error(), "status", httpErr.StatusCode, "path", r.URL.Path)
		}

		// handle expected 404 pages
		if httpErr.Component == nil && httpErr.StatusCode == http.StatusNotFound {
			httpErr.Component = errorpages.NotFound(httpErr.FriendlyMessage)
			return
		}

		if httpErr.Component == nil {
			httpErr.Component = errorpages.ServerError(httpErr.StatusCode, httpErr.FriendlyMessage)
		}

		w.WriteHeader(httpErr.StatusCode)

		err = httpErr.Component.Render(r.Context(), w)
		if err != nil {
			slog.Error("could not render the component", "err", err.Error(), "component", httpErr.Component)
		}
	}
}
