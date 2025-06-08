package dashboard

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"
	// include timezone data in the build,
	// so that we dont need to rely on the container's
	// timezone data (non existent on scratch images)
	_ "time/tzdata" 

	"github.com/sakuexe/taurudesign/internal/business"
	"github.com/sakuexe/taurudesign/internal/templates/dashboard"
)

type LogLevel string

const (
	LogDebug LogLevel = "DEBUG"
	LogInfo  LogLevel = "INFO"
	LogWarn  LogLevel = "WARN"
	LogError LogLevel = "ERROR"
)

type LogFilters struct {
	Level      LogLevel
	NoRequests bool
	RawQuery   string
}

func LogViewer(w http.ResponseWriter, r *http.Request) error {
	entries := dashboard.LogEntries{}

	err := r.ParseForm()
	if err != nil {
		entries.ErrorMessage = err.Error()
		component := dashboard.LogViewer(entries)
		return component.Render(r.Context(), w)
	}

	filters := LogFilters{
		Level:    LogLevel(r.FormValue("level")),
		NoRequests: r.FormValue("no-requests") != "",
		RawQuery: r.FormValue("query"),
	}

	if filters.Level == "" {
		filters.Level = LogInfo
	}

	logs, err := readLogs(&filters)
	if err != nil {
		entries.ErrorMessage = err.Error()
		component := dashboard.LogViewer(entries)
		return component.Render(r.Context(), w)
	}

	entries.Logs = logs
	component := dashboard.LogViewer(entries)
	return component.Render(r.Context(), w)
}

// reads the logs from the ./logs directory.
// uses JQ to do this, since it is good and fast
func readLogs(filters *LogFilters) ([]map[string]any, error) {
	files, err := filepath.Glob("logs/*.json")
	if err != nil {
		return nil, fmt.Errorf("[%s] could not get glob of files: %s", err.Error(), "logs/*.json")
	}

	// create the query, one filter at a time
	query := "sort_by(.time) | reverse"
	query += fmt.Sprintf(" | map(select(.level == \"%s\"))", filters.Level)
	// in the future if we need more freedom, we can make this base query more open
	if filters.RawQuery != "" {
		query += fmt.Sprintf(" | map(select(%s))", filters.RawQuery)
	}
	// filter out the request based ones
	if filters.NoRequests {
		query += " | map(select(.msg | sub(\"^[^a-zA-Z]*\"; \"\") | startswith(\"Request\") | not))"
	}

	// in prod, use the jq binary found in root
	command := "/jq"
	_, isDevMode := os.LookupEnv("DEVELOPMENT")
	if isDevMode {
		command = "jq"
	}

	// create the args for the command
	args := append([]string{"-s", query}, files...)

	cmd := exec.Command(command, args...) // #nosec G204
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("status:\n%s\nerror message:\n%s\ncommand:\njq %s", err.Error(), cmd.Stderr, args)
	}

	var logOutput []map[string]any
	err = json.Unmarshal(output, &logOutput)
	if err != nil {
		slog.Error("could not parse logs json", "error", err.Error())
		return nil, err
	}

	// make the time more human readable
	for _, log := range logOutput {
		timeString, ok := log["time"].(string)
		if !ok {
			return nil, fmt.Errorf("log does not have time attribute: %s", log)
		}

		logTime, err := time.Parse(time.RFC3339Nano, timeString)
		if err != nil {
			return nil, fmt.Errorf("[%s] could not parse log's time: %s", err.Error(), timeString)
		}

		finland, err := time.LoadLocation("Europe/Helsinki")
		if err != nil {
			return nil, fmt.Errorf("[%s] No finnish location could be loaded: %s", err.Error(), "Europe/Helsinki")
		}

		log["time"] = logTime.In(finland).Format(business.TimeFormat)
	}

	return logOutput, nil
}
