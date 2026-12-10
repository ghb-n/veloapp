// Package validate holds small shared input validators.
package validate

import "unicode"

// HasControlChars reports whether s contains Unicode control characters.
// If allowNewline is true, '\n' is permitted (multi-line text).
func HasControlChars(s string, allowNewline bool) bool {
	for _, r := range s {
		if !unicode.IsControl(r) {
			continue
		}
		if allowNewline && r == '\n' {
			continue
		}
		return true
	}
	return false
}
