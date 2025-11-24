package logger

import (
	"time"
)

// Entry represents a single log entry
type Entry struct {
	Level     Level
	Message   string
	Timestamp time.Time
	Fields    map[string]interface{}
	Logger    *Logger
}

// NewEntry creates a new log entry
func NewEntry(logger *Logger, level Level, message string) *Entry {
	return &Entry{
		Level:     level,
		Message:   message,
		Timestamp: time.Now(),
		Fields:    make(map[string]interface{}),
		Logger:    logger,
	}
}

// WithField adds a single field to the entry
func (entry *Entry) WithField(key string, value interface{}) *Entry {
	entry.Fields[key] = value
	return entry
}

// WithFields adds multiple fields to the entry
func (entry *Entry) WithFields(fields map[string]interface{}) *Entry {
	for key, value := range fields {
		entry.Fields[key] = value
	}
	return entry
}

// WithError adds an error field to the entry
func (entry *Entry) WithError(err error) *Entry {
	if err != nil {
		entry.Fields["error"] = err.Error()
	}
	return entry
}
