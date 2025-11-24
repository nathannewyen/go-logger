package logger

import (
	"io"
	"os"
)

// Writer defines the interface for writing log output
type Writer interface {
	Write(data []byte) (int, error)
	Close() error
}

// ConsoleWriter writes logs to stdout or stderr
type ConsoleWriter struct {
	Output io.Writer
}

// NewConsoleWriter creates a writer that outputs to stdout
func NewConsoleWriter() *ConsoleWriter {
	return &ConsoleWriter{
		Output: os.Stdout,
	}
}

// NewStderrWriter creates a writer that outputs to stderr
func NewStderrWriter() *ConsoleWriter {
	return &ConsoleWriter{
		Output: os.Stderr,
	}
}

// Write writes the data to the console
func (writer *ConsoleWriter) Write(data []byte) (int, error) {
	return writer.Output.Write(data)
}

// Close is a no-op for console writer
func (writer *ConsoleWriter) Close() error {
	return nil
}
