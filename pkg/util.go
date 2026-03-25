package pkg

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
)

// GenerateID returns a cryptographically random 32-character hex string suitable for use as a unique identifier.
func GenerateID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// SanitizeInput trims whitespace and escapes HTML angle brackets in the given string.
func SanitizeInput(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	return s
}
