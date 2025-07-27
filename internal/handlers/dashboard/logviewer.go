package dashboard

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/sakuexe/taurudesign/internal/business"
	"github.com/sakuexe/taurudesign/internal/templates/dashboard"
)


func LogViewer(w http.ResponseWriter, r *http.Request) error {
	entries := dashboard.LogEntries{}

	err := r.ParseForm()
	if err != nil {
		component := dashboard.LogViewerError(err.Error())
		return component.Render(r.Context(), w)
	}

	currentBlock := 0
	blockQuery := r.URL.Query().Get("block")
	if blockQuery != ""  {
		currentBlock, err = strconv.Atoi(blockQuery)
		if err != nil {
			component := dashboard.LogViewerError(err.Error())
			return component.Render(r.Context(), w)
		}
	}

	filters := dashboard.LogFilters{
		Level:      dashboard.LogLevel(r.FormValue("level")),
		NoRequests: r.FormValue("no-requests") != "",
		RawQuery:   r.FormValue("query"),
		NthBlock:   currentBlock,
	}

	if filters.Level == "" {
		filters.Level = dashboard.LogInfo
	}

	logs, err := readLogs(&filters)
	if err != nil {
		component := dashboard.LogViewerError(err.Error())
		return component.Render(r.Context(), w)
	}
	if len(logs) == 0 {
		return nil
	}

	entries.Logs = logs
	entries.FiltersUsed = &filters
	component := dashboard.LogViewer(entries)
	return component.Render(r.Context(), w)
}

// reads the logs from the ./logs directory.
// uses JQ to do this, since it is good and fast
func readLogs(filters *dashboard.LogFilters) ([]map[string]any, error) {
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

	// limit the results, so that not all are fetched at once
	blockSize := 20 // how many logs fetched at once
	query += fmt.Sprintf(" | .[%d:%d]", filters.NthBlock * blockSize, filters.NthBlock + 1 * blockSize)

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

		finnishTime := business.ConvertToFinnishTime(logTime)

		log["time"] = finnishTime.Format(business.TimeFormat)
	}

	return logOutput, nil
}
