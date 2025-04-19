package handlers

import "net/http"

func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(404)
    w.Write([]byte("404 - Page not found, you fucking goof"))
}
