package logger

import (
	"os"
	"sync"
)

// FileWriter writes logs to a file
type FileWriter struct {
	filePath string
	file     *os.File
	mutex    sync.Mutex
}

// NewFileWriter creates a new file writer
func NewFileWriter(filePath string) (*FileWriter, error) {
	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, err
	}

	return &FileWriter{
		filePath: filePath,
		file:     file,
	}, nil
}

// Write writes data to the file
func (writer *FileWriter) Write(data []byte) (int, error) {
	writer.mutex.Lock()
	defer writer.mutex.Unlock()

	return writer.file.Write(data)
}

// Close closes the file
func (writer *FileWriter) Close() error {
	writer.mutex.Lock()
	defer writer.mutex.Unlock()

	if writer.file != nil {
		return writer.file.Close()
	}
	return nil
}

// Rotate closes the current file and opens a new one
func (writer *FileWriter) Rotate() error {
	writer.mutex.Lock()
	defer writer.mutex.Unlock()

	if writer.file != nil {
		writer.file.Close()
	}

	file, err := os.OpenFile(writer.filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}

	writer.file = file
	return nil
}
