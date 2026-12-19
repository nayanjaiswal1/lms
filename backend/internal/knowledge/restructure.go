package knowledge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/mindforge/backend/internal/topics"
)

const undoWindow = 15 * time.Minute

// undoDepth is how many restructures a user can step back through.
const undoDepth = 5

const (
	OpRenameSubject = "rename_subject"
	OpRenameTopic   = "rename_topic"
	OpMoveTopic     = "move_topic"
	OpDeleteTopic   = "delete_topic"
)

type Restructure struct {
	Op        string `json:"op"`
	Subject   string `json:"subject"`
	Topic     string `json:"topic"`
	ToSubject string `json:"to_subject"`
	ToTopic   string `json:"to_topic"`
}

type Restructured struct {
	Label   string `json:"label"`
	Merged  int    `json:"merged"`
	Changed int    `json:"changed"`
}

type snapshotTable struct {
	key, table, where string
}

var snapshotTables = []snapshotTable{
	{"ucs", "user_concept_state", "user_id = $1 AND concept_key = ANY($2)"},
	{"attempts", "concept_attempts", "user_id = $1 AND concept_key = ANY($2)"},
	{"questions", "learning_questions", "user_id = $1 AND concept_key = ANY($2)"},
	{"sections", "concept_sections", "user_id = $1 AND concept_key = ANY($2)"},
	{"links", "concept_links", "user_id = $1 AND concept_key = ANY($2)"},
	{"srs", "srs_items", "user_id = $1 AND subject_type = 'point' AND EXISTS (SELECT 1 FROM unnest($2::text[]) c WHERE starts_with(subject_id, c || '/') AND strpos(substr(subject_id, length(c) + 2), '/') = 0)"},
	{"qattempts", "learning_question_attempts", "user_id = $1 AND question_id IN (SELECT id FROM learning_questions WHERE user_id = $1 AND concept_key = ANY($2))"},
	{"jdq", "learning_jd_questions", "question_id IN (SELECT id FROM learning_questions WHERE user_id = $1 AND concept_key = ANY($2))"},
}

const learnPathID = `(SELECT id FROM paths WHERE slug = 'learn-with-ai-' || replace($1::text, '-', ''))`

func (r Restructure) validate() error {
	for _, v := range []string{r.Subject, r.Topic, r.ToSubject, r.ToTopic} {
		if utf8.RuneCountInString(strings.TrimSpace(v)) > MaxConceptRunes {
			return fmt.Errorf("%w: names take %d characters", ErrInvalid, MaxConceptRunes)
		}
	}
	if err := checkTopicName(r.ToTopic); err != nil {
		return err
	}
	need := map[string][]string{
		OpRenameSubject: {r.Subject, r.ToSubject},
		OpRenameTopic:   {r.Topic, r.ToTopic},
		OpMoveTopic:     {r.Topic, r.ToSubject},
		OpDeleteTopic:   {r.Topic},
	}
	fields, ok := need[r.Op]
	if !ok {
		return fmt.Errorf("%w: unknown op %q", ErrInvalid, r.Op)
	}
	for _, v := range fields {
		if strings.TrimSpace(v) == "" {
			return fmt.Errorf("%w: %s needs a name", ErrInvalid, r.Op)
		}
	}
	return nil
}

func (s *Service) Restructure(ctx context.Context, userID string, req Restructure) (Restructured, error) {
	var out Restructured
	if userID == "" {
		return out, fmt.Errorf("%w: user required", ErrInvalid)
	}
	if err := req.validate(); err != nil {
		return out, err
	}
	req.Subject, req.Topic = strings.TrimSpace(req.Subject), strings.TrimSpace(req.Topic)
	req.ToSubject, req.ToTopic = strings.TrimSpace(req.ToSubject), strings.TrimSpace(req.ToTopic)
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var err error
		out, err = s.restructureIn(ctx, tx, userID, req)
		return err
	})
	if err != nil {
		return Restructured{}, fmt.Errorf("knowledge restructure: %w", err)
	}
	return out, nil
}

func (s *Service) restructureIn(ctx context.Context, tx pgx.Tx, userID string, req Restructure) (Restructured, error) {
	var out Restructured
	var concepts []string
	switch req.Op {
	case OpRenameSubject:
		rows, err := tx.Query(ctx,
			`SELECT concept_key FROM user_concept_state WHERE user_id = $1 AND cluster_key = $2
			 UNION SELECT concept_key FROM concept_sections WHERE user_id = $1 AND subject = $2`, userID, req.Subject)
		if err != nil {
			return out, fmt.Errorf("subject topics: %w", err)
		}
		if concepts, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			return out, fmt.Errorf("subject topics: %w", err)
		}
	default:
		concepts = []string{req.Topic}
		if req.Op == OpRenameTopic {
			concepts = append(concepts, req.ToTopic)
		}
	}
	if len(concepts) == 0 {
		return out, fmt.Errorf("%w: nothing under that name", ErrNotFound)
	}
	sort.Strings(concepts) // same order as UndoRestructure, so two operations cannot deadlock
	for _, c := range concepts {
		if err := lockConcept(ctx, tx, userID, c); err != nil {
			return out, err
		}
	}
	if err := s.saveUndo(ctx, tx, userID, req.Op, concepts); err != nil {
		return out, err
	}
	switch req.Op {
	case OpRenameSubject:
		out.Label = fmt.Sprintf("Renamed %s to %s", req.Subject, req.ToSubject)
		out.Changed = len(concepts)
		return out, s.setSubject(ctx, tx, userID, concepts, req.Subject, req.ToSubject)
	case OpMoveTopic:
		out.Label = fmt.Sprintf("Moved %s to %s", req.Topic, req.ToSubject)
		out.Changed = 1
		return out, s.setSubject(ctx, tx, userID, concepts, "", req.ToSubject)
	case OpDeleteTopic:
		out.Label = "Deleted " + req.Topic
		out.Changed = 1
		return out, s.deleteTopic(ctx, tx, userID, req.Topic)
	}
	return s.renameTopic(ctx, tx, userID, req)
}

func (s *Service) setSubject(ctx context.Context, tx pgx.Tx, userID string, concepts []string, from, to string) error {
	for _, q := range []string{
		`UPDATE user_concept_state SET cluster_key = $3, version = version + 1, updated_at = now()
		  WHERE user_id = $1 AND concept_key = ANY($2) AND cluster_key <> $3 AND ($4 = '' OR cluster_key = $4)`,
		`UPDATE concept_sections SET subject = $3
		  WHERE user_id = $1 AND concept_key = ANY($2) AND subject <> $3 AND ($4 = '' OR subject = $4)`,
	} {
		if _, err := tx.Exec(ctx, q, userID, concepts, to, from); err != nil {
			return fmt.Errorf("set subject: %w", err)
		}
	}
	if _, err := tx.Exec(ctx,
		`UPDATE path_items SET group_path = ARRAY[left($3, 200)] WHERE path_id = `+learnPathID+` AND topic_key = ANY($2)`,
		userID, concepts, to); err != nil {
		return fmt.Errorf("set subject: path: %w", err)
	}
	return topics.SetSubject(ctx, tx, userID, concepts, to)
}

func (s *Service) renameTopic(ctx context.Context, tx pgx.Tx, userID string, req Restructure) (Restructured, error) {
	out := Restructured{Label: fmt.Sprintf("Renamed %s to %s", req.Topic, req.ToTopic)}
	if req.Topic == req.ToTopic {
		return out, fmt.Errorf("%w: same name", ErrInvalid)
	}
	var subject string
	if err := tx.QueryRow(ctx,
		`SELECT COALESCE((SELECT cluster_key FROM user_concept_state WHERE user_id = $1 AND concept_key = $2 LIMIT 1),
		                 (SELECT subject FROM concept_sections WHERE user_id = $1 AND concept_key = $2 LIMIT 1), '')`,
		userID, req.Topic).Scan(&subject); err != nil || subject == "" {
		return out, fmt.Errorf("%w: no topic %q", ErrNotFound, req.Topic)
	}
	rows, err := tx.Query(ctx, `SELECT ref FROM user_concept_state WHERE user_id = $1 AND concept_key = $2 ORDER BY ref`, userID, req.Topic)
	if err != nil {
		return out, fmt.Errorf("topic points: %w", err)
	}
	refs, err := pgx.CollectRows(rows, pgx.RowTo[int])
	if err != nil {
		return out, fmt.Errorf("topic points: %w", err)
	}
	if len(refs) > 0 {
		moves := make([]Move, len(refs))
		for i, ref := range refs {
			moves[i] = Move{Ref: ref, Concept: req.ToTopic}
		}
		done, err := s.organizeIn(ctx, tx, userID, moves)
		if err != nil {
			return out, err
		}
		out.Merged, out.Changed = done.Merged, done.Changed
	}
	if err := s.repo.followConcept(ctx, tx, userID, req.Topic, req.ToTopic); err != nil {
		return out, err
	}
	for _, q := range []string{
		`DELETE FROM concept_sections WHERE user_id = $1 AND concept_key = $2`,
		`DELETE FROM concept_links WHERE user_id = $1 AND concept_key = $2`,
	} {
		if _, err := tx.Exec(ctx, q, userID, req.Topic); err != nil {
			return out, fmt.Errorf("drop duplicates: %w", err)
		}
	}
	home := subject
	if err := tx.QueryRow(ctx,
		`SELECT COALESCE((SELECT cluster_key FROM user_concept_state WHERE user_id = $1 AND concept_key = $2 LIMIT 1),
		                 (SELECT subject FROM concept_sections WHERE user_id = $1 AND concept_key = $2 LIMIT 1), $3)`,
		userID, req.ToTopic, subject).Scan(&home); err != nil {
		return out, fmt.Errorf("target subject: %w", err)
	}
	if err := s.setSubject(ctx, tx, userID, []string{req.ToTopic}, "", home); err != nil {
		return out, err
	}
	return out, s.repointPath(ctx, tx, userID, req.Topic, req.ToTopic, home)
}

func (s *Service) repointPath(ctx context.Context, tx pgx.Tx, userID, from, to, subject string) error {
	if _, err := tx.Exec(ctx,
		`DELETE FROM path_items WHERE path_id = `+learnPathID+` AND topic_key = $2
		   AND EXISTS (SELECT 1 FROM path_items WHERE path_id = `+learnPathID+` AND topic_key = $3)`, userID, from, to); err != nil {
		return fmt.Errorf("repoint path: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE path_items SET topic_key = $3, title = $3, group_path = ARRAY[left($4, 200)]
		  WHERE path_id = `+learnPathID+` AND topic_key = $2`, userID, from, to, subject); err != nil {
		return fmt.Errorf("repoint path: %w", err)
	}
	return nil
}

func (s *Service) deleteTopic(ctx context.Context, tx pgx.Tx, userID, topic string) error {
	for _, q := range []string{
		`DELETE FROM srs_items WHERE user_id = $1 AND subject_type = 'point' AND starts_with(subject_id, $2 || '/') AND strpos(substr(subject_id, length($2) + 2), '/') = 0`,
		`DELETE FROM learning_questions WHERE user_id = $1 AND concept_key = $2`,
		`DELETE FROM concept_attempts WHERE user_id = $1 AND concept_key = $2`,
		`DELETE FROM concept_links WHERE user_id = $1 AND concept_key = $2`,
		`DELETE FROM concept_sections WHERE user_id = $1 AND concept_key = $2`,
		`DELETE FROM user_concept_state WHERE user_id = $1 AND concept_key = $2`,
		`DELETE FROM path_items WHERE path_id = ` + learnPathID + ` AND topic_key = $2`,
	} {
		if _, err := tx.Exec(ctx, q, userID, topic); err != nil {
			return fmt.Errorf("delete topic: %w", err)
		}
	}
	return nil
}

func (s *Service) saveUndo(ctx context.Context, tx pgx.Tx, userID, label string, concepts []string) error {
	parts := make([]string, 0, len(snapshotTables)+1)
	for _, t := range snapshotTables {
		parts = append(parts, fmt.Sprintf(
			`'%s', COALESCE((SELECT jsonb_agg(to_jsonb(t)) FROM %s t WHERE %s), '[]'::jsonb)`, t.key, t.table, t.where))
	}
	parts = append(parts, `'items', COALESCE((SELECT jsonb_agg(to_jsonb(t)) FROM path_items t
		WHERE path_id = `+learnPathID+` AND topic_key = ANY($2)), '[]'::jsonb)`)
	if _, err := tx.Exec(ctx,
		`INSERT INTO notebook_undo (user_id, label, concepts, snapshot, created_at)
		 SELECT $1, $3, $2, jsonb_build_object(`+strings.Join(parts, ",")+`), now()`,
		userID, concepts, label); err != nil {
		return fmt.Errorf("save undo: %w", err)
	}
	// Keep a short stack: the newest undoDepth snapshots per user.
	if _, err := tx.Exec(ctx,
		`DELETE FROM notebook_undo WHERE user_id = $1 AND id NOT IN
		   (SELECT id FROM notebook_undo WHERE user_id = $1 ORDER BY created_at DESC, id DESC LIMIT $2)`,
		userID, undoDepth); err != nil {
		return fmt.Errorf("trim undo: %w", err)
	}
	return nil
}

func (s *Service) UndoRestructure(ctx context.Context, userID string) (string, error) {
	var label string
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var concepts []string
		var snap json.RawMessage
		var undoID int64
		var at time.Time
		err := tx.QueryRow(ctx, `SELECT id, label, concepts, snapshot, created_at FROM notebook_undo
			WHERE user_id = $1 ORDER BY created_at DESC, id DESC LIMIT 1 FOR UPDATE`, userID).
			Scan(&undoID, &label, &concepts, &snap, &at)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && time.Since(at) > undoWindow) {
			return fmt.Errorf("%w: nothing to undo", ErrNotFound)
		}
		if err != nil {
			return fmt.Errorf("load undo: %w", err)
		}
		for _, c := range concepts {
			if err := lockConcept(ctx, tx, userID, c); err != nil {
				return err
			}
		}
		var edited bool
		if err := tx.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM user_concept_state WHERE user_id = $1 AND concept_key = ANY($2) AND updated_at > $3)
			     OR EXISTS (SELECT 1 FROM concept_sections WHERE user_id = $1 AND concept_key = ANY($2) AND updated_at > $3)
			     OR EXISTS (SELECT 1 FROM learning_questions WHERE user_id = $1 AND concept_key = ANY($2) AND updated_at > $3)`,
			userID, concepts, at).Scan(&edited); err != nil {
			return fmt.Errorf("check edits: %w", err)
		}
		if edited {
			return fmt.Errorf("%w: notes changed after the restructure, undo would lose those edits", ErrInvalid)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO path_items SELECT * FROM jsonb_populate_recordset(NULL::path_items, $1::jsonb -> 'items')
			 ON CONFLICT (id) DO UPDATE SET topic_key = EXCLUDED.topic_key, title = EXCLUDED.title, group_path = EXCLUDED.group_path`, snap); err != nil {
			return fmt.Errorf("restore path items: %w", err)
		}
		for i := len(snapshotTables) - 1; i >= 0; i-- {
			t := snapshotTables[i]
			if _, err := tx.Exec(ctx, fmt.Sprintf(`DELETE FROM %s WHERE %s`, t.table, t.where), userID, concepts); err != nil {
				return fmt.Errorf("clear %s: %w", t.table, err)
			}
		}
		for _, t := range snapshotTables {
			if _, err := tx.Exec(ctx,
				fmt.Sprintf(`INSERT INTO %s SELECT * FROM jsonb_populate_recordset(NULL::%s, $1::jsonb -> '%s')`, t.table, t.table, t.key), snap); err != nil {
				return fmt.Errorf("restore %s: %w", t.table, err)
			}
		}
		_, err = tx.Exec(ctx, `DELETE FROM notebook_undo WHERE id = $1`, undoID)
		return err
	})
	if err != nil {
		return "", fmt.Errorf("knowledge undo: %w", err)
	}
	return label, nil
}
