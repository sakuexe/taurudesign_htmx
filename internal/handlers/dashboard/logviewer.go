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
	Level LogLevel
	RawQuery string
}

func LogViewer(w http.ResponseWriter, r *http.Request) error {
	entries := dashboard.LogEntries{}

	err := r.ParseForm(); if err != nil {
		entries.ErrorMessage = err.Error()
		component := dashboard.LogViewer(entries)
		return component.Render(r.Context(), w)
	}

	filters := LogFilters{
		Level: LogLevel(r.FormValue("level")),
		RawQuery: r.FormValue("query"),
	}

	if filters.Level == "" {
		filters.Level = LogInfo
	}

	fmt.Println(filters)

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
		slog.Error("could not get glob of files", "error", err.Error(), "glob", "logs/*.json")
		return nil, err
	}
	
	args := []string{
		"-s",
		fmt.Sprintf("sort_by(.time) | reverse | map(select(.level == \"%s\"))", filters.Level),
	}

	// in the future if we need more freedom, we can make this base query more open
	if filters.RawQuery != "" {
		args = []string{
			"-s",
			fmt.Sprintf("sort_by(.time) | reverse | map(select(%s))", filters.RawQuery),
		}
	}

	// add the files that should be queried
	args = append(args, files...)

	// in prod, use the jq binary found in root
	command := "/jq"
	_, isDevMode := os.LookupEnv("DEVELOPMENT"); if isDevMode {
		command = "jq"
	}

	cmd := exec.Command(command, args...) // #nosec G204

	output, err := cmd.Output()
	if err != nil {
		slog.Error("could not run command", "error", err.Error(), "command", fmt.Sprintf("jq %v", args))
		return nil, err
	}

	var logOutput []map[string]any
	err = json.Unmarshal(output, &logOutput)
	if err != nil {
		slog.Error("could not parse logs json", "error", err.Error())
		return nil, err
	}

	if len(logOutput) == 0 {
		return nil, fmt.Errorf("No logs were found with current filters")
	}

	// make the time more human readable
	for _, log := range logOutput {
		timeString, ok := log["time"].(string)
		if !ok {
			slog.Error("log does not have time attribute", "log", log)
			continue
		}
		logTime, err := time.Parse(time.RFC3339Nano, timeString)
		if err != nil {
			slog.Error("could not parse log's time", "error", err.Error(), "time", timeString)
			continue
		}
		log["time"] = logTime.Local().Format(business.TimeFormat)
	}

	return logOutput, nil
}
