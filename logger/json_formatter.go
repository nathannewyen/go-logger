package logger

import (
	"encoding/json"
)

// JSONFormatter formats log entries as JSON
type JSONFormatter struct {
	TimestampFormat string
	PrettyPrint     bool
}

// NewJSONFormatter creates a new JSON formatter with defaults
func NewJSONFormatter() *JSONFormatter {
	return &JSONFormatter{
		TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
		PrettyPrint:     false,
	}
}

// Format formats the entry as a JSON string
func (formatter *JSONFormatter) Format(entry *Entry) ([]byte, error) {
	// Build the JSON object
	logData := make(map[string]interface{})

	logData["timestamp"] = entry.Timestamp.Format(formatter.TimestampFormat)
	logData["level"] = entry.Level.String()
	logData["message"] = entry.Message

	// Add all fields
	for key, value := range entry.Fields {
		logData[key] = value
	}

	var jsonBytes []byte
	var err error

	if formatter.PrettyPrint {
		jsonBytes, err = json.MarshalIndent(logData, "", "  ")
	} else {
		jsonBytes, err = json.Marshal(logData)
	}

	if err != nil {
		return nil, err
	}

	// Add newline
	jsonBytes = append(jsonBytes, '\n')

	return jsonBytes, nil
}
