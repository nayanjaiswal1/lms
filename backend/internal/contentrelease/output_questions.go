package contentrelease

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/contentpipeline/canonical"
)

func outputQuestionsOf(raw []byte) ([]canonical.OutputQuestion, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	return canonical.ParseOutputQuestions(raw)
}

func replaceOutputQuestions(ctx context.Context, tx pgx.Tx, orgID, courseID, ns string, qs []canonical.OutputQuestion) error {
	keys := make([]string, len(qs))
	for i, q := range qs {
		keys[i] = q.IDKey
	}
	if _, err := tx.Exec(ctx, `DELETE FROM course_output_questions WHERE course_id = $1 AND NOT (stable_key = ANY($2))`, courseID, keys); err != nil {
		return fmt.Errorf("contentrelease.Activate: prune output questions: %w", err)
	}
	if len(qs) == 0 {
		return nil
	}
	b := &pgx.Batch{}
	for i, q := range qs {
		opts, err := json.Marshal(q.Options)
		if err != nil {
			return fmt.Errorf("contentrelease.Activate: output question %s options: %w", q.IDKey, err)
		}
		b.Queue(`INSERT INTO course_output_questions
			(id, course_id, org_id, stable_key, position, topic, language, difficulty, prompt, code, expected_output, options, explanation)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
			ON CONFLICT (course_id, stable_key) DO UPDATE SET position = EXCLUDED.position, topic = EXCLUDED.topic,
				language = EXCLUDED.language, difficulty = EXCLUDED.difficulty, prompt = EXCLUDED.prompt, code = EXCLUDED.code,
				expected_output = EXCLUDED.expected_output, options = EXCLUDED.options, explanation = EXCLUDED.explanation, updated_at = now()`,
			canonical.ID(ns+q.IDKey, "output_question"), courseID, orgID, q.IDKey, i, q.Topic, q.Language, q.Difficulty,
			q.Prompt, q.Code, canonical.NormalizeOutput(q.Output), opts, q.Explanation)
	}
	if err := tx.SendBatch(ctx, b).Close(); err != nil {
		return fmt.Errorf("contentrelease.Activate: upsert output questions: %w", err)
	}
	return nil
}
