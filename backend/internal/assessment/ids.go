package assessment

import (
	"crypto/rand"
	"encoding/hex"
)

func newID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "id-unavailable"
	}
	return hex.EncodeToString(buf)
}

func shortID() string {
	return newID()[:8]
}
