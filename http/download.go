package http

import (
	"io"
	"net/http"
	"os"
)

// DownloadWithGet downloads a file with GET method and saves it to a file it panics if any error occurs.
//
// url is the url of the file to download
// path is the path of the file to save
func DownloadWithGet(url string, path string) {
	resp, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	err = os.WriteFile(path, body, 0644)
	if err != nil {
		panic(err)
	}
}
