package logger

// globalLogger is the default logger instance
var globalLogger = New()

// SetGlobalLevel sets the level for the global logger
func SetGlobalLevel(level Level) {
	globalLogger.SetLevel(level)
}

// SetGlobalFormatter sets the formatter for the global logger
func SetGlobalFormatter(formatter Formatter) {
	globalLogger.SetFormatter(formatter)
}

// SetGlobalWriter sets the writer for the global logger
func SetGlobalWriter(writer Writer) {
	globalLogger.SetWriter(writer)
}

// GetGlobalLogger returns the global logger instance
func GetGlobalLogger() *Logger {
	return globalLogger
}

// Debug logs a debug message using the global logger
func Debug(message string) {
	globalLogger.Debug(message)
}

// Debugf logs a formatted debug message using the global logger
func Debugf(format string, args ...interface{}) {
	globalLogger.Debugf(format, args...)
}

// Info logs an info message using the global logger
func Info(message string) {
	globalLogger.Info(message)
}

// Infof logs a formatted info message using the global logger
func Infof(format string, args ...interface{}) {
	globalLogger.Infof(format, args...)
}

// Warn logs a warning message using the global logger
func Warn(message string) {
	globalLogger.Warn(message)
}

// Warnf logs a formatted warning message using the global logger
func Warnf(format string, args ...interface{}) {
	globalLogger.Warnf(format, args...)
}

// Error logs an error message using the global logger
func Error(message string) {
	globalLogger.Error(message)
}

// Errorf logs a formatted error message using the global logger
func Errorf(format string, args ...interface{}) {
	globalLogger.Errorf(format, args...)
}

// Fatal logs a fatal message using the global logger and exits
func Fatal(message string) {
	globalLogger.Fatal(message)
}

// Fatalf logs a formatted fatal message using the global logger and exits
func Fatalf(format string, args ...interface{}) {
	globalLogger.Fatalf(format, args...)
}

// WithField returns a new logger with the field added
func WithField(key string, value interface{}) *Logger {
	return globalLogger.WithField(key, value)
}

// WithFields returns a new logger with the fields added
func WithFields(fields map[string]interface{}) *Logger {
	return globalLogger.WithFields(fields)
}
