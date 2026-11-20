package canonical_test

import (
	"testing"

	"github.com/mindforge/backend/internal/contentpipeline/canonical"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const noDelimiterMD = `kind: lesson
title: "no frontmatter here"
`

func TestSplitFrontmatter_MissingDelimiter(t *testing.T) {
	_, _, err := canonical.SplitFrontmatter([]byte(noDelimiterMD))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "does not start with")
}

func TestSplitFrontmatter_MissingClosingDelimiter(t *testing.T) {
	_, _, err := canonical.SplitFrontmatter([]byte("---\nkind: lesson\n"))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "closing")
}

func TestID(t *testing.T) {
	const key = "k8s/workloads/deployment/lab"
	labID := canonical.ID(key, "lab")
	tests := []struct {
		name  string
		other string
		equal bool
	}{
		{"deterministic", canonical.ID(key, "lab"), true},
		{"task suffix differs", canonical.ID(key, "task:t1"), false},
		{"version suffix differs", canonical.ID(key, "version"), false},
		{"different id key differs", canonical.ID("k8s/workloads/daemonset/lab", "lab"), false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if tc.equal {
				assert.Equal(t, labID, tc.other)
			} else {
				assert.NotEqual(t, labID, tc.other)
			}
		})
	}
	assert.NotEqual(t, canonical.ID(key, "task:t1"), canonical.ID(key, "version"))
}
