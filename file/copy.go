package file

import (
	"io"
	"os"
)

// MustCopy copies a source file to destination
// it panics if any error is occured during copy
func MustCopy(src, dst string) {
	if err := Copy(src, dst); err != nil {
		panic(err)
	}
}

// Copy copies a source file to destination
func Copy(src, dst string) error {
	sf, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sf.Close()

	df, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer df.Close()

	_, err = io.Copy(df, sf)

	return err
}
