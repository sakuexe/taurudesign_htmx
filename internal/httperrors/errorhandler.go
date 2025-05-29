package httperrors

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/a-h/templ"
	"github.com/sakuexe/taurudesign/internal/templates/errorpages"
)

type HttpError struct {
	StatusCode int
	Message    string
	Component  templ.Component
}

func (e *HttpError) Error() string {
	return e.Message
}

func NewHttpError(statusCode int, message string, component templ.Component) *HttpError {
	return &HttpError{
		StatusCode: statusCode,
		Message: message,
		Component: component,
	}
}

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
			slog.Error("Handler returned error", "error", err.Error(), "status", http.StatusInternalServerError)

			// the default the status code is 500
			w.WriteHeader(http.StatusInternalServerError)

			// render the server error page
			component := errorpages.ServerError(httpErr.StatusCode)
			err = component.Render(r.Context(), w); if err != nil {
				slog.Error("could not render the component", "err", err.Error(), "component", "ServerError")
			}
			return
		}

		if httpErr.Component == nil {
			httpErr.Component = errorpages.ServerError(httpErr.StatusCode)
		}

		w.WriteHeader(httpErr.StatusCode)
		slog.Error("error from handler", "err", err.Error(), "status", httpErr.StatusCode, "path", r.URL.Path)

		err = httpErr.Component.Render(r.Context(), w); if err != nil {
			slog.Error("could not render the component", "err", err.Error(), "component", httpErr.Component)
		}
	}
}
