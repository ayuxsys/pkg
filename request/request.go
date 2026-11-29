package request

import (
	"fmt"
	"io"
	"net/http"
)

// MustGet fetches the provided url, reads and returns the body as string
// it panics if an error is occured while fetching the response
func MustGet(url string) string {
	body, err := SimpleGet(url)
	if err != nil {
		panic(err)
	}
	return body
}

// SimpleGet fetches the provided url, reads and returns the body as string or an error
func SimpleGet(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("error while reading response body 'io.ReadAll': %v", err)
	}

	return string(body), nil
}
