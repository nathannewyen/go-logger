package logger

import (
	"context"
)

// contextKey is the key type for storing logger in context
type contextKey struct{}

// loggerContextKey is the key used to store logger in context
var loggerContextKey = contextKey{}

// WithContext returns a new context with the logger attached
func (logger *Logger) WithContext(ctx context.Context) context.Context {
	return context.WithValue(ctx, loggerContextKey, logger)
}

// FromContext retrieves the logger from context
// Returns the global logger if none is found
func FromContext(ctx context.Context) *Logger {
	logger, ok := ctx.Value(loggerContextKey).(*Logger)
	if !ok {
		return globalLogger
	}
	return logger
}

// ContextDebug logs a debug message using logger from context
func ContextDebug(ctx context.Context, message string) {
	FromContext(ctx).Debug(message)
}

// ContextInfo logs an info message using logger from context
func ContextInfo(ctx context.Context, message string) {
	FromContext(ctx).Info(message)
}

// ContextWarn logs a warning message using logger from context
func ContextWarn(ctx context.Context, message string) {
	FromContext(ctx).Warn(message)
}

// ContextError logs an error message using logger from context
func ContextError(ctx context.Context, message string) {
	FromContext(ctx).Error(message)
}
