package file

import (
	"bufio"
	"crypto/rand"
	"os"
	"path/filepath"
)

// TempFilePath returns a temporary file path and a cleanup function.
func TempFilePath() (string, func()) {
	tmpFile := filepath.Join(os.TempDir(), rand.Text())
	return tmpFile, func() { os.Remove(tmpFile) }
}

// MustPathToSlice reads newline-separated lines from a file path and returns them as a slice of strings.
// It panics if an error occurs while reading the file.
func MustPathToSlice(path string) []string {
	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	return MustToSlice(file)
}

// MustToSlice reads newline-separated lines from an os.File and returns them as a slice of strings.
// It panics if an error occurs while scanning the file.
func MustToSlice(file *os.File) []string {
	scanner := bufio.NewScanner(file)

	var out []string
	for scanner.Scan() {
		line := scanner.Text()
		if line != "" {
			out = append(out, line)
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return out
}
