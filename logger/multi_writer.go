package logger

// MultiWriter writes to multiple writers simultaneously
type MultiWriter struct {
	writers []Writer
}

// NewMultiWriter creates a writer that outputs to multiple destinations
func NewMultiWriter(writers ...Writer) *MultiWriter {
	return &MultiWriter{
		writers: writers,
	}
}

// Write writes data to all underlying writers
func (multiWriter *MultiWriter) Write(data []byte) (int, error) {
	var lastError error
	bytesWritten := 0

	for _, writer := range multiWriter.writers {
		written, err := writer.Write(data)
		if err != nil {
			lastError = err
		}
		if written > bytesWritten {
			bytesWritten = written
		}
	}

	return bytesWritten, lastError
}

// Close closes all underlying writers
func (multiWriter *MultiWriter) Close() error {
	var lastError error

	for _, writer := range multiWriter.writers {
		err := writer.Close()
		if err != nil {
			lastError = err
		}
	}

	return lastError
}

// AddWriter adds a new writer to the multi-writer
func (multiWriter *MultiWriter) AddWriter(writer Writer) {
	multiWriter.writers = append(multiWriter.writers, writer)
}
