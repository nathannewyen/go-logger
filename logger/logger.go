package logger

import (
	"os"
	"sync"
)

// Logger is the main logging struct
type Logger struct {
	level      Level
	formatter  Formatter
	writer     Writer
	fields     map[string]interface{}
	mutex      sync.Mutex
}

// New creates a new logger with default settings
func New() *Logger {
	return &Logger{
		level:     InfoLevel,
		formatter: NewTextFormatter(),
		writer:    NewConsoleWriter(),
		fields:    make(map[string]interface{}),
	}
}

// SetLevel sets the minimum log level
func (logger *Logger) SetLevel(level Level) {
	logger.mutex.Lock()
	defer logger.mutex.Unlock()
	logger.level = level
}

// SetFormatter sets the log formatter
func (logger *Logger) SetFormatter(formatter Formatter) {
	logger.mutex.Lock()
	defer logger.mutex.Unlock()
	logger.formatter = formatter
}

// SetWriter sets the log writer
func (logger *Logger) SetWriter(writer Writer) {
	logger.mutex.Lock()
	defer logger.mutex.Unlock()
	logger.writer = writer
}

// WithField creates a new logger with an additional field
func (logger *Logger) WithField(key string, value interface{}) *Logger {
	newLogger := logger.clone()
	newLogger.fields[key] = value
	return newLogger
}

// WithFields creates a new logger with additional fields
func (logger *Logger) WithFields(fields map[string]interface{}) *Logger {
	newLogger := logger.clone()
	for key, value := range fields {
		newLogger.fields[key] = value
	}
	return newLogger
}

// clone creates a copy of the logger
func (logger *Logger) clone() *Logger {
	newFields := make(map[string]interface{})
	for key, value := range logger.fields {
		newFields[key] = value
	}

	return &Logger{
		level:     logger.level,
		formatter: logger.formatter,
		writer:    logger.writer,
		fields:    newFields,
	}
}

// log writes a log entry
func (logger *Logger) log(level Level, message string) {
	if level < logger.level {
		return
	}

	entry := NewEntry(logger, level, message)
	for key, value := range logger.fields {
		entry.Fields[key] = value
	}

	formatted, err := logger.formatter.Format(entry)
	if err != nil {
		return
	}

	logger.mutex.Lock()
	defer logger.mutex.Unlock()
	logger.writer.Write(formatted)

	if level == FatalLevel {
		os.Exit(1)
	}
}
