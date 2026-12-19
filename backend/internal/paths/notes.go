package paths

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/srs"
	"github.com/mindforge/backend/internal/topics"
	"github.com/mindforge/backend/internal/wiki"
)

var emptyNote = json.RawMessage(`{}`)

func noteDoc(markdown string) json.RawMessage {
	if strings.TrimSpace(markdown) == "" {
		return emptyNote
	}
	doc, err := wiki.MarkdownToTipTap(markdown)
	if err != nil {
		slog.Warn("paths: note markdown to tiptap", "error", err)
		return emptyNote
	}
	return doc
}

func noteMarkdown(notes json.RawMessage) (string, error) {
	var doc struct {
		Content []json.RawMessage `json:"content"`
	}
	if err := json.Unmarshal(notes, &doc); err != nil {
		return "", fmt.Errorf("paths: read note: %w", err)
	}
	if len(doc.Content) == 0 {
		return "", nil
	}
	md, err := wiki.TipTapToMarkdown(notes)
	if err != nil {
		return "", fmt.Errorf("paths: note to markdown: %w", err)
	}
	return md, nil
}

func deleteTopicState(ctx context.Context, tx pgx.Tx, keys []string) error {
	if _, err := tx.Exec(ctx, `DELETE FROM user_topics WHERE topic_key = ANY($1)`, keys); err != nil {
		return fmt.Errorf("paths: delete topic progress: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`DELETE FROM concept_sections WHERE concept_key = ANY($1) AND fingerprint = $2`, keys, topics.PathNoteFP); err != nil {
		return fmt.Errorf("paths: delete topic notes: %w", err)
	}
	if err := srs.DeleteTopics(ctx, tx, keys); err != nil {
		return fmt.Errorf("paths: delete topic progress: %w", err)
	}
	return nil
}
