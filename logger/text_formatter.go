package logger

import (
	"fmt"
	"sort"
	"strings"
)

// TextFormatter formats log entries as plain text
type TextFormatter struct {
	TimestampFormat string
	DisableColors   bool
	DisableTimestamp bool
}

// NewTextFormatter creates a new text formatter with defaults
func NewTextFormatter() *TextFormatter {
	return &TextFormatter{
		TimestampFormat: "2006-01-02 15:04:05",
		DisableColors:   false,
		DisableTimestamp: false,
	}
}

// Format formats the entry as a text string
func (formatter *TextFormatter) Format(entry *Entry) ([]byte, error) {
	var builder strings.Builder

	// Add timestamp
	if !formatter.DisableTimestamp {
		timestamp := entry.Timestamp.Format(formatter.TimestampFormat)
		builder.WriteString(timestamp)
		builder.WriteString(" ")
	}

	// Add level with optional color
	levelText := formatter.formatLevel(entry.Level)
	builder.WriteString(levelText)
	builder.WriteString(" ")

	// Add message
	builder.WriteString(entry.Message)

	// Add fields
	if len(entry.Fields) > 0 {
		builder.WriteString(" ")
		builder.WriteString(formatter.formatFields(entry.Fields))
	}

	builder.WriteString("\n")

	return []byte(builder.String()), nil
}

// formatLevel returns the level string with optional color
func (formatter *TextFormatter) formatLevel(level Level) string {
	levelStr := fmt.Sprintf("[%s]", level.String())

	if formatter.DisableColors {
		return levelStr
	}

	// ANSI color codes
	switch level {
	case DebugLevel:
		return "\033[36m" + levelStr + "\033[0m" // Cyan
	case InfoLevel:
		return "\033[32m" + levelStr + "\033[0m" // Green
	case WarnLevel:
		return "\033[33m" + levelStr + "\033[0m" // Yellow
	case ErrorLevel:
		return "\033[31m" + levelStr + "\033[0m" // Red
	case FatalLevel:
		return "\033[35m" + levelStr + "\033[0m" // Magenta
	default:
		return levelStr
	}
}

// formatFields formats the fields as key=value pairs
func (formatter *TextFormatter) formatFields(fields map[string]interface{}) string {
	// Sort keys for consistent output
	keys := make([]string, 0, len(fields))
	for key := range fields {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	pairs := make([]string, 0, len(fields))
	for _, key := range keys {
		value := fields[key]
		pairs = append(pairs, fmt.Sprintf("%s=%v", key, value))
	}

	return strings.Join(pairs, " ")
}
