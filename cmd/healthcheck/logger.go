package main

import (
	"log/slog"
	"os"
	"path/filepath"
)

// this function is vibe coded and it mght be shit,
// but I am tired...
func setupJSONLogger() error {
	// Determine the directory of the running program
	execPath, err := os.Executable()
	if err != nil {
		return err
	}
	execDir := filepath.Dir(execPath)

	// Construct the full path to checks.json
	logFilePath := filepath.Join(execDir, "checks.json")

	// Open the file (create if not exists, append if exists)
	logFile, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return err
	}

	// Create a JSON handler for slog
	jsonHandler := slog.NewJSONHandler(logFile, &slog.HandlerOptions{
		Level: slog.LevelInfo, // Adjust as needed
	})

	// Set the default logger
	slog.SetDefault(slog.New(jsonHandler))

	return nil
}
