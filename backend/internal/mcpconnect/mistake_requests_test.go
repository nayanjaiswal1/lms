package mcpconnect

import "testing"

func TestMistakeRequests(t *testing.T) {
	batch, err := mistakeRequests(map[string]any{
		"topic_tag": "climbing-stairs",
		"mistakes": []any{
			map[string]any{"category": "a", "sub_topic": "b", "original_text": "c", "corrected_text": "d"},
			map[string]any{"category": "e", "sub_topic": "f", "original_text": "g", "corrected_text": "h", "topic_tag": "two-sum"},
		},
	})
	if err != nil || len(batch) != 2 || *batch[0].TopicTag != "climbing-stairs" || *batch[1].TopicTag != "two-sum" || batch[1].Category != "e" {
		t.Fatalf("batch = %+v, err = %v", batch, err)
	}

	single, err := mistakeRequests(map[string]any{"category": "a", "sub_topic": "b", "original_text": "c", "corrected_text": "d"})
	if err != nil || len(single) != 1 || single[0].CorrectedText != "d" {
		t.Fatalf("single = %+v, err = %v", single, err)
	}

	if _, err := mistakeRequests(map[string]any{"mistakes": []any{map[string]any{"category": "a"}}}); err == nil {
		t.Fatal("incomplete item must be rejected")
	}
}
