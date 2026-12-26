package legal

import (
	"time"

	"github.com/mindforge/backend/internal/auth"
)

const (
	DocTerms   = "terms"
	DocPrivacy = "privacy"
)

var validDocTypes = map[string]struct{}{
	DocTerms:   {},
	DocPrivacy: {},
}

func IsValidDocType(docType string) bool {
	_, ok := validDocTypes[docType]
	return ok
}

func CurrentVersion(docType string) string {
	if !IsValidDocType(docType) {
		return ""
	}
	return auth.LegalVersion
}

var AllDocTypes = []string{DocTerms, DocPrivacy}

type Acceptance struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	DocType    string    `json:"doc_type"`
	Version    string    `json:"version"`
	IP         *string   `json:"ip,omitempty"`
	AcceptedAt time.Time `json:"accepted_at"`
}
