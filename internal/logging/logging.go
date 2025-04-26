package logging

import (
	"log/slog"
	"os"
)

// sets the default slogger for the application
// this way new loggers dont need to be created before logging
// example: slog.Warn("message", "key", "value")
func SetupLogger() {
	_, isDev := os.LookupEnv("DEVELOPMENT")

	var logger *slog.Logger

	if isDev {
		logger = setDevLogger()
	} else {
		logger = setProdLogger()
	}

	slog.SetDefault(logger)
}

// returns a logger for development usage
func setDevLogger() *slog.Logger {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	return logger
}

// returns a logger for production use
func setProdLogger() *slog.Logger {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	return logger
}
