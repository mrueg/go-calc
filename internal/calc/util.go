package calc

import (
	"bytes"
	"strings"
)

// b2i converts a bool to the integers 0 and 1.
func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// tern selects one of two already evaluated values.
func tern[T any](c bool, a, b T) T {
	if c {
		return a
	}
	return b
}

// at returns s[i], or 0 beyond the end of the string.
func at(s string, i int) byte {
	if i >= 0 && i < len(s) {
		return s[i]
	}
	return 0
}

func isdigit(c byte) bool  { return c >= '0' && c <= '9' }
func isxdigit(c byte) bool { return isdigit(c) || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' }

// cstr returns the part of b in front of the first NUL.
func cstr(b []byte) string {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	return string(b)
}

// cutNul returns the part of s in front of the first NUL.
func cutNul(s string) string {
	s, _, _ = strings.Cut(s, "\x00")
	return s
}
