package files

import (
	"log/slog"
	"strings"
)

var (
	RawModTimesList string // gets injected at build time
	templateModTimes map[string]string
)

func GetPageModTime(pageName string) string {
	if len(templateModTimes) == 0 {
		parseModTimesList()
	}
	timeString, ok := templateModTimes[pageName]
	if !ok {
		slog.Error("could not fetch mod time for template directory", "templateDir", pageName, "map", templateModTimes)
		return ""
	}
	return timeString
}

func parseModTimesList() {
	slog.Debug("raw data", "data", RawModTimesList)
	for line := range strings.Lines(RawModTimesList) {
		elements := strings.Split(line, " ")
		if len(elements) == 0 {
			slog.Error("could parse modtime and filename", "line", line)
			continue
		}
		if len(elements) < 2 {
			slog.Error("line did not have two space seperated elements", "line", line)
		}

		templateModTimes[elements[1]] = elements[0]
	 }
}
