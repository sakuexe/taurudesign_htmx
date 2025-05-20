package handlers

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/sakuexe/taurudesign/internal/business"
)

var blacklist = []string{
	"GPTBot",
	"Google-Extended",
	"CCBot",
	"PerplexityBot",
	"anthropic-ai",
	"Claude-Web",
	"ClaudeBot",
}

var blockedEndpoints = []string{
	"/login",
	"/dashboard",
	"/secrets",
}

// handles the generation and serving of the robots.txt file
func RobotsTxtHandler(w http.ResponseWriter, r *http.Request) {
	robotsTxt := renderBlacklist()
	robotsTxt += renderBlockedEndpoints()

	sitemapLine := fmt.Sprintf("Sitemap: %s/sitemap.xml", business.WebsiteUrl)
	robotsTxt += sitemapLine

	w.Header().Set("Content-Type", "text/plain")
	_, err := w.Write([]byte(robotsTxt))

	if err != nil {
		slog.Error("could not write robots.txt response", "error", err.Error())
		RenderServerError(w, r)
		return
	}
}

// render the bot blacklist into a valid robots.txt format
func renderBlacklist() string {
	var result string
	for _, item := range blacklist {
		result += fmt.Sprintf("User-agent: %s\nDisallow: /\n", item)
	}
	return result
}

// render the disallowed endpoints into a valid robots.txt format
func renderBlockedEndpoints() string {
	result := "User-agent: *\n"
	for _, endpoint := range blockedEndpoints {
		result += fmt.Sprintf("Disallow: %s\n", endpoint)
	}
	return result
}
