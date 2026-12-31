package file

import (
	"embed"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// CopyEmbededDir copies an embedded directory and its contents
// to the specified destination directory while preserving the
// original directory structure.
//
// embeded is the embedded filesystem containing the source directory.
// root is the path of the directory to copy within embeded.
// destDir is the destination directory where the contents are copied.
//
// It walks through the embedded directory recursively, creates
// corresponding directories in the destination, and copies files.
func CopyEmbededDir(embeded embed.FS, root, destDir string) error {
	return fs.WalkDir(embeded, root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		destFile := filepath.Join(destDir, path)

		// preserve the directory structure in the output folder
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(destDir, path), 0755)
		}

		// Copy files
		return CopyEmbededFile(embeded, path, destFile)
	})
}

// CopyEmbededFile copies a single file from an embedded filesystem
// to the specified destination path.
//
// embeded is the embedded filesystem containing the source file.
// src is the path of the file within embeded.
// dest is the destination path where the file is copied.
func CopyEmbededFile(embeded embed.FS, src, dest string) error {
	sf, err := embeded.Open(src)
	if err != nil {
		return err
	}
	defer sf.Close()

	df, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer df.Close()

	_, err = io.Copy(df, sf)

	return err
}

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
