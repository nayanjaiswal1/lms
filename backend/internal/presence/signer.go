package presence

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
)

func (s *Service) issueID() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("presence: issue id: %w", err)
	}
	id := hex.EncodeToString(raw)
	return id + "." + s.tag(id), nil
}

func (s *Service) verifyID(signed string) (string, error) {
	id, tag, ok := strings.Cut(signed, ".")
	if !ok || len(id) != 32 || !hmac.Equal([]byte(tag), []byte(s.tag(id))) {
		return "", ErrBadID
	}
	return id, nil
}

func (s *Service) tag(id string) string {
	m := hmac.New(sha256.New, s.secret)
	m.Write([]byte("presence-id:" + id))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil)[:16])
}
