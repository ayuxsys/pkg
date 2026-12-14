package slice

import (
	"bytes"
	"strconv"
)

// MergeBytes concatenates multiple byte slices into a single byte slice.
func MergeBytes(data ...[]byte) []byte {
	var merged bytes.Buffer
	for _, d := range data {
		merged.Write(d)
	}

	return merged.Bytes()
}

// DeDupe removes duplicate entries from a slice and returns the new unique slice
func DeDupe[T comparable](slice []T) (out []T) {
	seen := make(map[T]struct{})

	for _, v := range slice {
		if _, exists := seen[v]; exists {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}

	return
}

// IntToString converts an int slice to string slice
func IntToString(s []int) []string {
	result := make([]string, len(s))
	for _, i := range s {
		result = append(result, strconv.Itoa(i))
	}
	return result
}
