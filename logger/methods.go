package logger

import "fmt"

// Debug logs a debug message
func (logger *Logger) Debug(message string) {
	logger.log(DebugLevel, message)
}

// Debugf logs a formatted debug message
func (logger *Logger) Debugf(format string, args ...interface{}) {
	logger.log(DebugLevel, fmt.Sprintf(format, args...))
}

// Info logs an info message
func (logger *Logger) Info(message string) {
	logger.log(InfoLevel, message)
}

// Infof logs a formatted info message
func (logger *Logger) Infof(format string, args ...interface{}) {
	logger.log(InfoLevel, fmt.Sprintf(format, args...))
}

// Warn logs a warning message
func (logger *Logger) Warn(message string) {
	logger.log(WarnLevel, message)
}

// Warnf logs a formatted warning message
func (logger *Logger) Warnf(format string, args ...interface{}) {
	logger.log(WarnLevel, fmt.Sprintf(format, args...))
}

// Error logs an error message
func (logger *Logger) Error(message string) {
	logger.log(ErrorLevel, message)
}

// Errorf logs a formatted error message
func (logger *Logger) Errorf(format string, args ...interface{}) {
	logger.log(ErrorLevel, fmt.Sprintf(format, args...))
}

// Fatal logs a fatal message and exits
func (logger *Logger) Fatal(message string) {
	logger.log(FatalLevel, message)
}

// Fatalf logs a formatted fatal message and exits
func (logger *Logger) Fatalf(format string, args ...interface{}) {
	logger.log(FatalLevel, fmt.Sprintf(format, args...))
}
