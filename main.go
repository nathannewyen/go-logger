package main

import (
	"github.com/nathannewyen/go-logger/logger"
)

func main() {
	// Example 1: Basic logging with global logger
	logger.Info("Application started")
	logger.Debug("This is a debug message")
	logger.Warn("This is a warning")
	logger.Error("This is an error")

	// Example 2: Create custom logger
	customLogger := logger.New()
	customLogger.SetLevel(logger.DebugLevel)
	customLogger.Info("Custom logger initialized")

	// Example 3: Structured logging with fields
	logger.WithField("user_id", 12345).Info("User logged in")

	logger.WithFields(map[string]interface{}{
		"request_id": "abc-123",
		"method":     "GET",
		"path":       "/api/users",
	}).Info("Request received")

	// Example 4: JSON formatter
	jsonLogger := logger.New()
	jsonLogger.SetFormatter(logger.NewJSONFormatter())
	jsonLogger.WithField("service", "api").Info("JSON formatted log")

	// Example 5: Colored text output
	textFormatter := logger.NewTextFormatter()
	textFormatter.DisableColors = false
	colorLogger := logger.New()
	colorLogger.SetFormatter(textFormatter)
	colorLogger.SetLevel(logger.DebugLevel)

	colorLogger.Debug("Debug level")
	colorLogger.Info("Info level")
	colorLogger.Warn("Warning level")
	colorLogger.Error("Error level")

	// Example 6: Chained field logging
	requestLogger := logger.WithField("request_id", "xyz-789")
	requestLogger.Info("Processing request")
	requestLogger.WithField("duration_ms", 150).Info("Request completed")

	logger.Info("Examples completed")
}
