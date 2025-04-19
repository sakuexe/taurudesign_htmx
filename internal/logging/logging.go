package logging

import (
	"errors"
	"log/slog"
	"os"
	"path"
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
	cwd, err := os.Getwd()
	if err != nil {
		cwd = "."
	}

	logFile, err := createLogFile("logs")
	if err != nil {
		slog.Error("Error creating log file, using stdin instead",
			"error", err.Error(),
			"path", path.Join(cwd, "logs"))
		return slog.New(slog.NewJSONHandler(os.Stdin, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}))
	}

	logger := slog.New(slog.NewJSONHandler(logFile, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	return logger
}

func createLogFile(logDir string) (*os.File, error) {
	logFileName := "logs.json"

	logDirInfo, err := os.Stat(logDir)
	if err != nil {
		slog.Info("No log directory was found, creating it", "path", logDir)
		// user and group has full permissions, others none
		err := os.Mkdir(logDir, 0770); if err != nil {
			return nil, err
		}
	}

	if logDirInfo != nil && !logDirInfo.IsDir() {
		return nil, errors.New("Logs directory is not a directory")
	}

	logPath := path.Join(logDir, logFileName)
	logFile, err := os.Create(logPath)
	if err != nil {
		return nil, err
	}

	return logFile, nil
}
