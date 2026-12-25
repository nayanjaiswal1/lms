package assessment

import (
	"slices"

	"github.com/nayanjaiswal1/kit/authtoken"
)

const (
	sessionTokenBytes = 16

	sessionTokenHashLen = 64
)

func storedSessionTokens(token string) []string {
	stored := []string{authtoken.Hash(token)}
	if len(token) != sessionTokenHashLen {
		stored = append(stored, token)
	}
	return stored
}

func sessionTokenMatches(stored, token string) bool {
	return slices.Contains(storedSessionTokens(token), stored)
}
