package util

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Logger provides structured logging
type Logger struct {
	verbose bool
	quiet   bool
}

// NewLogger creates a new logger
func NewLogger(verbose, quiet bool) *Logger {
	return &Logger{
		verbose: verbose,
		quiet:   quiet,
	}
}

// Log prints a message if not in quiet mode
func (l *Logger) Log(format string, args ...interface{}) {
	if !l.quiet {
		fmt.Printf(format, args...)
	}
}

// Verbose prints a message only in verbose mode
func (l *Logger) Verbose(format string, args ...interface{}) {
	if l.verbose && !l.quiet {
		fmt.Printf(format, args...)
	}
}

// Error prints an error message
func (l *Logger) Error(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, format, args...)
}

// Clock provides time utilities
type Clock struct{}

// Now returns current time
func (c *Clock) Now() time.Time {
	return time.Now()
}

// Since returns duration since start time
func (c *Clock) Since(start time.Time) time.Duration {
	return time.Since(start)
}

// FileSystem provides file operations
type FileSystem struct{}

// Exists checks if a file exists
func (fs *FileSystem) Exists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}

// MkdirAll creates directories recursively
func (fs *FileSystem) MkdirAll(path string) error {
	return os.MkdirAll(path, 0755)
}

// WriteFile writes content to a file
func (fs *FileSystem) WriteFile(path string, content []byte) error {
	return os.WriteFile(path, content, 0644)
}

// ReadFile reads content from a file
func (fs *FileSystem) ReadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// Path utilities
func CleanPath(path string) string {
	return filepath.Clean(path)
}

func JoinPath(elem ...string) string {
	return filepath.Join(elem...)
}

func BaseName(path string) string {
	return filepath.Base(path)
}

func DirName(path string) string {
	return filepath.Dir(path)
}

func ExtName(path string) string {
	return filepath.Ext(path)
}
