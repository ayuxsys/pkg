package slice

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
