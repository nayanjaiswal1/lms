package paths

import "testing"

func TestTopicTag(t *testing.T) {
	lc := "https://leetcode.com/problems/Two-Sum/description/"
	other := "https://example.com/x"
	cases := []struct {
		title string
		url   *string
		want  string
	}{
		{"1. Two Sum (LeetCode)", &lc, "two-sum"},
		{"Two Sum", nil, "two-sum"},
		{"Two Sum", &other, "two-sum"},
	}
	for _, c := range cases {
		if got := TopicTag(c.title, c.url); got != c.want {
			t.Errorf("TopicTag(%q) = %q, want %q", c.title, got, c.want)
		}
	}
}
