package logger

// Formatter defines the interface for formatting log entries
type Formatter interface {
	Format(entry *Entry) ([]byte, error)
}
