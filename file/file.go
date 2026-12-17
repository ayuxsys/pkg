package file

import (
	"bufio"
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"

	"github.com/ayuxsys/pkg/log"
)

func MustWriteSecret(path string, secret []byte) {
	if err := WriteSecret(path, secret); err != nil {
		panic(err)
	}
	log.Info.Println("saved", path)
}

// WriteSecret writes a secret to the provided path
// the written file can only be viewed or changed by the owner
func WriteSecret(path string, secret []byte) error {
	return os.WriteFile(path, secret, 0600)
}

func MustWrite(name string, data []byte) {
	if err := os.WriteFile(name, data, 0644); err != nil {
		panic(err)
	}
	log.Info.Println("saved", name)
}

// GenerateTempFilePaths generates temporary file paths from the given patterns
// and returns them along with a cleanup function.
// The first "*" in each pattern is replaced with a random string.
// The cleanup function removes all generated files.
func GenerateTempFilePaths(patterns ...string) ([]string, func()) {
	filePaths := []string{}
	cleanup := func() {
		for _, filePath := range filePaths {
			os.Remove(filePath)
		}
	}
	for _, pattern := range patterns {
		file := strings.Replace(pattern, "*", rand.Text(), 1)
		filePaths = append(filePaths, file)
	}
	return filePaths, cleanup
}

// TempFileWithPattern returns a temporary file path and a cleanup function.
// pattern is the name of filename to create if pattern includes a “*”, it's replaced by a random string.
func TempFileWithPattern(pattern string) (string, func()) {
	file := filepath.Join(
		os.TempDir(),
		strings.Replace(pattern, "*", rand.Text(), 1),
	)
	return file, func() { os.Remove(file) }
}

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
