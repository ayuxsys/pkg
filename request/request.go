package request

import (
	"fmt"
	"io"
	"net/http"
)

// MustBodyString fetches the provided url, reads and returns the body as string
// it panics if an error is occured while fetching the response
func MustGetBodyString(url string) string {
	body, err := SimpleGet(url)
	if err != nil {
		panic(err)
	}
	return string(body)
}

// GetBodyString fetches the provided url, reads and returns the body as string
func GetBodyString(url string) (string, error) {
	body, err := SimpleGet(url)
	return string(body), err
}

// MustGet fetches the provided url, reads and returns the body as byte
// it panics if an error is occured while fetching the response
func MustGet(url string) []byte {
	body, err := SimpleGet(url)
	if err != nil {
		panic(err)
	}
	return body
}

// SimpleGet fetches the provided url, reads and returns the body as byte or an error
func SimpleGet(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error while reading response body 'io.ReadAll': %v", err)
	}

	return body, nil
}
