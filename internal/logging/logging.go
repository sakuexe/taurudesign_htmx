package logging

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path"
)

const LogDirectory = "logs"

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
	logFile, err := createLogFile()
	if err != nil {
		slog.Error("Error creating log file, using stdin instead",
			"error", err.Error(),
			"path", "logs")
		panic("Could not create a development logging file...")
	}

	multiWriter := io.MultiWriter(os.Stdout, logFile)

	logger := slog.New(slog.NewJSONHandler(multiWriter, &slog.HandlerOptions{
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

	logFile, err := createLogFile()
	if err != nil {
		slog.Error("Error creating log file, using stdin instead",
			"error", err.Error(),
			"path", path.Join(cwd, "logs"))
		panic("Could not create a production logger...")
	}

	logger := slog.New(slog.NewJSONHandler(logFile, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	return logger
}

func createLogFile() (*os.File, error) {
	logDirInfo, err := os.Stat(LogDirectory)
	if err != nil {
		slog.Info("No log directory was found, creating it", "path", LogDirectory)
		// user and group has full permissions, others none
		err := os.Mkdir(LogDirectory, 0750); if err != nil {
			return nil, err
		}
	}

	if logDirInfo != nil && !logDirInfo.IsDir() {
		return nil, errors.New("logs directory is not a directory")
	}

	// give all of the replicas their own log files
	hostname, err := os.Hostname()
	if err != nil {
		return nil, err
	}

	logPath := path.Join(LogDirectory, fmt.Sprintf("%s.json", hostname))

	// Open in append mode
	logFile, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600) // #nosec G304
	if err != nil {
		slog.Error("error while opening log file", "error", err.Error())
		return nil, err
	}
	return logFile, nil
}
