package codingpractice

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestXPAfterHintsCapsThePenalty(t *testing.T) {
	require.Equal(t, 20, xpAfterHints(20, 0, 10))
	require.Equal(t, 20, xpAfterHints(20, 3, 0))
	require.Equal(t, 16, xpAfterHints(20, 2, 10))
	require.Equal(t, 10, xpAfterHints(20, 9, 10), "never below half")
}
