package handlers

import (
	"io"
	"log/slog"
	"net/http"

	"github.com/sakuexe/taurudesign/internal/files"
)

func RobotsTxtHandler(w http.ResponseWriter, r *http.Request) {
	robotsFile, err := files.StaticDirectory.Open("robots.txt")

	if err != nil {
		slog.Error("could not get the robots.txt file from static dir", "error", err.Error())
		NotFoundHandler(w, r)
		return
	}

	robotsBody, err := io.ReadAll(robotsFile)
	if err != nil {
		slog.Error("could not read robots.txt", "error", err.Error())
		RenderServerError(w, r)
		return
	}

	slog.Info("robots content", "content", robotsBody)

	w.Header().Set("Content-Type", "text/plain")
	_, err = w.Write(robotsBody)

	if err != nil {
		slog.Error("could not write robots file for the response", "error", err.Error())
		RenderServerError(w, r)
		return
	}
}
