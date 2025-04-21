package files

import (
	"log/slog"
	"strings"
	"time"
)

var (
	RawModTimesList string // gets injected at build time
	templateModTimes map[string]string = make(map[string]string)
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
	for line := range strings.Lines(RawModTimesList) {
		elements := strings.Split(line, " ")
		if len(elements) == 0 {
			slog.Error("could parse modtime and filename", "line", line)
			continue
		}
		if len(elements) < 2 {
			slog.Error("line did not have two space seperated elements", "line", line)
			continue
		}
		// the layout is the same as the iso format in git log (fetched inside ~/modtimes.sh)
		const layout = "2006-01-0215:04:05-0700"
		parsedTime, err := time.Parse(layout, elements[0])
		if err != nil {
			slog.Error("error parsing time", "error", err.Error(), "timeString", elements[0])
			continue
		}

		templateModTimes[strings.TrimSpace(elements[1])] = parsedTime.Local().Format(time.RFC3339)
	 }
}
