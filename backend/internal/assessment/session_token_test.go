package assessment

import (
	"testing"

	"github.com/nayanjaiswal1/kit/authtoken"
	"github.com/stretchr/testify/require"
)

func TestSessionTokenMatches(t *testing.T) {
	token := authtoken.RandomHex(sessionTokenBytes)
	hash := authtoken.Hash(token)
	require.True(t, sessionTokenMatches(hash, token))
	require.True(t, sessionTokenMatches(token, token), "an attempt started before hashing keeps working")
	require.False(t, sessionTokenMatches(hash, hash), "a leaked hash is not a credential")
	require.False(t, sessionTokenMatches(hash, "other"))
}
