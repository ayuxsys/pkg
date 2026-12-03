package log

import (
	"io"
	"os"
)

// SetErrOutputFile configures the error logger to write to both stderr and the specified file.
// It returns a cleanup function to close the file.
func SetErrOutputFile(path string) func() {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		Err.Fatalf("failed to open error log file %q: %v", path, err)
	}

	Err.SetOutput(io.MultiWriter(os.Stderr, StripANSIWriter{file}))

	return func() { file.Close() }
}
