package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// RotatingFileWriter writes logs with automatic file rotation
type RotatingFileWriter struct {
	basePath     string
	maxSize      int64
	maxAge       int
	currentFile  *os.File
	currentSize  int64
	mutex        sync.Mutex
}

// NewRotatingFileWriter creates a new rotating file writer
// maxSize is in bytes, maxAge is in days
func NewRotatingFileWriter(basePath string, maxSize int64, maxAge int) (*RotatingFileWriter, error) {
	writer := &RotatingFileWriter{
		basePath: basePath,
		maxSize:  maxSize,
		maxAge:   maxAge,
	}

	err := writer.openNewFile()
	if err != nil {
		return nil, err
	}

	return writer, nil
}

// Write writes data and rotates if necessary
func (writer *RotatingFileWriter) Write(data []byte) (int, error) {
	writer.mutex.Lock()
	defer writer.mutex.Unlock()

	// Check if rotation is needed
	if writer.currentSize+int64(len(data)) > writer.maxSize {
		err := writer.rotate()
		if err != nil {
			return 0, err
		}
	}

	written, err := writer.currentFile.Write(data)
	if err != nil {
		return written, err
	}

	writer.currentSize += int64(written)
	return written, nil
}

// Close closes the current file
func (writer *RotatingFileWriter) Close() error {
	writer.mutex.Lock()
	defer writer.mutex.Unlock()

	if writer.currentFile != nil {
		return writer.currentFile.Close()
	}
	return nil
}

// rotate closes current file and opens a new one
func (writer *RotatingFileWriter) rotate() error {
	if writer.currentFile != nil {
		writer.currentFile.Close()
	}

	// Rename current file with timestamp
	timestamp := time.Now().Format("20060102-150405")
	dir := filepath.Dir(writer.basePath)
	ext := filepath.Ext(writer.basePath)
	base := filepath.Base(writer.basePath)
	nameWithoutExt := base[:len(base)-len(ext)]

	rotatedName := filepath.Join(dir, fmt.Sprintf("%s-%s%s", nameWithoutExt, timestamp, ext))
	os.Rename(writer.basePath, rotatedName)

	// Clean old files
	writer.cleanOldFiles()

	return writer.openNewFile()
}

// openNewFile opens a new log file
func (writer *RotatingFileWriter) openNewFile() error {
	file, err := os.OpenFile(writer.basePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}

	info, err := file.Stat()
	if err != nil {
		file.Close()
		return err
	}

	writer.currentFile = file
	writer.currentSize = info.Size()
	return nil
}

// cleanOldFiles removes files older than maxAge days
func (writer *RotatingFileWriter) cleanOldFiles() {
	dir := filepath.Dir(writer.basePath)
	cutoff := time.Now().AddDate(0, 0, -writer.maxAge)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		if info.ModTime().Before(cutoff) {
			os.Remove(filepath.Join(dir, entry.Name()))
		}
	}
}
