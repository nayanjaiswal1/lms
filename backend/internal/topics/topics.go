package topics

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	StatusNew        = "new"
	StatusLearning   = "learning"
	StatusGap        = "gap"
	StatusStuck      = "stuck"
	StatusTaught     = "taught"
	StatusFixed      = "fixed"
	StatusKnown      = "known"
	StatusMastered   = "mastered"
	StatusSuppressed = "suppressed"
)

var ErrNotFound = errors.New("topics: not found")

var Statuses = []string{StatusNew, StatusLearning, StatusGap, StatusStuck, StatusTaught, StatusFixed, StatusKnown, StatusMastered, StatusSuppressed}

var doneStatuses = []string{StatusTaught, StatusFixed, StatusKnown, StatusMastered}

const doneList = `('taught', 'fixed', 'known', 'mastered')`

func Valid(status string) bool {
	for _, s := range Statuses {
		if s == status {
			return true
		}
	}
	return false
}

func IsDone(status string) bool {
	for _, s := range doneStatuses {
		if s == status {
			return true
		}
	}
	return false
}

func IsSolved(status string) bool { return IsDone(status) || status == StatusGap }

func DoneSQL(alias string) string {
	return `COALESCE(` + alias + `.status IN ` + doneList + `, false)`
}

func SolvedSQL(alias string) string {
	return `COALESCE(` + alias + `.status IN ('taught', 'fixed', 'known', 'mastered', 'gap'), false)`
}

const (
	SourcePath     = "path"
	SourceQuestion = "question"
	KindNote       = "note"
	PathNoteFP     = "path-note"
	noteTitle      = "Notes"
	maxTitleRunes  = 120
)

func QuestionNoteFP(questionID string) string { return "question-note:" + questionID }

func PathNoteSQL(userExpr, keyExpr string) string {
	return `(SELECT n.body FROM concept_sections n WHERE n.user_id = ` + userExpr + ` AND n.concept_key = ` + keyExpr +
		` AND n.fingerprint = '` + PathNoteFP + `')`
}

type DB interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func SetStarred(ctx context.Context, db DB, userID, key string, starred bool) error {
	if _, err := db.Exec(ctx,
		`INSERT INTO user_topics (user_id, topic_key, starred) VALUES ($1, $2, $3)
		 ON CONFLICT (user_id, topic_key) DO UPDATE SET starred = EXCLUDED.starred, updated_at = now()`,
		userID, key, starred); err != nil {
		return fmt.Errorf("topics: set starred: %w", err)
	}
	return nil
}

func SetState(ctx context.Context, db DB, userID, key, status string, solvedAt *time.Time, noRevision bool) error {
	if !Valid(status) {
		return fmt.Errorf("topics: set state: unknown status %q", status)
	}
	if _, err := db.Exec(ctx,
		`INSERT INTO user_topics (user_id, topic_key, status, solved_at, no_revision) VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (user_id, topic_key) DO UPDATE SET
		   status = EXCLUDED.status, solved_at = EXCLUDED.solved_at, no_revision = EXCLUDED.no_revision, updated_at = now()`,
		userID, key, status, solvedAt, noRevision); err != nil {
		return fmt.Errorf("topics: set state: %w", err)
	}
	return nil
}

func SetSubject(ctx context.Context, db DB, userID string, keys []string, subject string) error {
	if len(keys) == 0 || strings.TrimSpace(subject) == "" {
		return nil
	}
	if _, err := db.Exec(ctx,
		`INSERT INTO user_topics (user_id, topic_key, subject) SELECT $1, k, $3 FROM unnest($2::text[]) k
		 ON CONFLICT (user_id, topic_key) DO UPDATE SET subject = EXCLUDED.subject, updated_at = now()
		  WHERE user_topics.subject IS DISTINCT FROM EXCLUDED.subject`,
		userID, keys, subject); err != nil {
		return fmt.Errorf("topics: set subject: %w", err)
	}
	return nil
}

const fromPointsSQL = `
INSERT INTO user_topics (user_id, topic_key, status, solved_at)
SELECT $1, $2, d.status, CASE WHEN d.status IN ` + doneList + ` THEN now() END
  FROM (SELECT CASE
                 WHEN bool_or(status = 'stuck') THEN 'stuck'
                 WHEN bool_or(status = 'gap') THEN 'gap'
                 WHEN bool_and(status = 'mastered') THEN 'mastered'
                 WHEN bool_and(status IN ` + doneList + `) THEN 'known'
                 WHEN bool_or(status <> 'new') THEN 'learning'
               END AS status
          FROM user_concept_state WHERE user_id = $1 AND concept_key = $2 AND status <> 'suppressed') d
 WHERE d.status IS NOT NULL
ON CONFLICT (user_id, topic_key) DO UPDATE SET
  status = CASE WHEN EXCLUDED.status = 'learning' AND user_topics.status IN ` + doneList + `
                THEN user_topics.status ELSE EXCLUDED.status END,
  solved_at = CASE WHEN EXCLUDED.status IN ` + doneList + ` THEN COALESCE(user_topics.solved_at, EXCLUDED.solved_at)
                   ELSE user_topics.solved_at END,
  updated_at = now()
 WHERE user_topics.status IS DISTINCT FROM EXCLUDED.status OR user_topics.solved_at IS NULL`

func SyncFromPoints(ctx context.Context, db DB, userID, key string) error {
	if _, err := db.Exec(ctx, fromPointsSQL, userID, key); err != nil {
		return fmt.Errorf("topics: sync from points: %w", err)
	}
	return nil
}

func SaveNote(ctx context.Context, db DB, userID, key, pathID, body string) error {
	body = strings.TrimSpace(body)
	if body == "" {
		if _, err := db.Exec(ctx,
			`DELETE FROM concept_sections WHERE user_id = $1 AND concept_key = $2 AND fingerprint = $3`,
			userID, key, PathNoteFP); err != nil {
			return fmt.Errorf("topics: clear note: %w", err)
		}
		return nil
	}
	return writeNote(ctx, db, userID, key, pathID, body, true)
}

func AddNoteIfAbsent(ctx context.Context, db DB, userID, key, pathID, body string) error {
	if strings.TrimSpace(body) == "" {
		return nil
	}
	return writeNote(ctx, db, userID, key, pathID, strings.TrimSpace(body), false)
}

func writeNote(ctx context.Context, db DB, userID, key, pathID, body string, overwrite bool) error {
	conflict := `DO NOTHING`
	if overwrite {
		conflict = `DO UPDATE SET body = EXCLUDED.body, path_id = COALESCE(concept_sections.path_id, EXCLUDED.path_id), updated_at = now()`
	}
	var subject string
	if err := db.QueryRow(ctx,
		`WITH home AS (
		   SELECT pi.path_id, left(COALESCE(NULLIF(pi.group_path[1], ''), NULLIF(pi.category, ''), NULLIF(p.category, '')), 200) AS subject
		     FROM path_items pi JOIN paths p ON p.id = pi.path_id AND p.deleted_at IS NULL
		     LEFT JOIN user_paths up ON up.path_id = pi.path_id AND up.user_id = $1
		    WHERE pi.topic_key = $2 AND (pi.path_id::text = $4 OR up.user_id IS NOT NULL)
		    ORDER BY pi.path_id::text = $4 DESC, up.added_at NULLS LAST LIMIT 1
		 ), subj AS (
		   SELECT COALESCE(
		     (SELECT NULLIF(subject, '') FROM user_topics WHERE user_id = $1 AND topic_key = $2),
		     (SELECT subject FROM concept_sections WHERE user_id = $1 AND concept_key = $2 ORDER BY updated_at DESC LIMIT 1),
		     (SELECT subject FROM home), 'General') AS subject
		 ), ins AS (
		   INSERT INTO concept_sections (user_id, subject, concept_key, kind, title, body, fingerprint, source, position, path_id)
		   SELECT $1, s.subject, $2, '`+KindNote+`', '`+noteTitle+`', $3, '`+PathNoteFP+`', '`+SourcePath+`',
		          (SELECT COALESCE(max(position) + 1, 0) FROM concept_sections WHERE user_id = $1 AND concept_key = $2),
		          (SELECT path_id FROM home)
		     FROM subj s
		   ON CONFLICT (user_id, concept_key, fingerprint) `+conflict+`
		 )
		 SELECT subject FROM subj`,
		userID, key, body, pathID).Scan(&subject); err != nil {
		return fmt.Errorf("topics: save note: %w", err)
	}
	return SetSubject(ctx, db, userID, []string{key}, subject)
}

func SaveQuestionNote(ctx context.Context, db DB, userID, questionID, body string) error {
	body = strings.TrimSpace(body)
	if body == "" {
		if _, err := db.Exec(ctx,
			`DELETE FROM concept_sections s USING learning_questions q
			  WHERE q.id = $2 AND q.user_id = $1 AND s.user_id = q.user_id AND s.concept_key = q.concept_key AND s.fingerprint = $3`,
			userID, questionID, QuestionNoteFP(questionID)); err != nil {
			return fmt.Errorf("topics: clear question note: %w", err)
		}
		return nil
	}
	tag, err := db.Exec(ctx,
		`WITH q AS (SELECT id, user_id, concept_key, left(title, `+fmt.Sprint(maxTitleRunes)+`) AS title FROM learning_questions WHERE id = $2 AND user_id = $1),
		 link AS (
		   INSERT INTO concept_links (user_id, concept_key, ref_type, ref_id, source)
		   SELECT user_id, concept_key, 'question', id, 'manual' FROM q ON CONFLICT DO NOTHING
		 )
		 INSERT INTO concept_sections (user_id, subject, concept_key, kind, title, body, fingerprint, source, position)
		 SELECT q.user_id,
		        COALESCE((SELECT NULLIF(subject, '') FROM user_topics WHERE user_id = q.user_id AND topic_key = q.concept_key),
		                 (SELECT subject FROM concept_sections WHERE user_id = q.user_id AND concept_key = q.concept_key ORDER BY updated_at DESC LIMIT 1),
		                 (SELECT cluster_key FROM user_concept_state WHERE user_id = q.user_id AND concept_key = q.concept_key ORDER BY ref LIMIT 1),
		                 'General'),
		        q.concept_key, '`+KindNote+`', q.title, $3, $4, '`+SourceQuestion+`',
		        (SELECT COALESCE(max(position) + 1, 0) FROM concept_sections WHERE user_id = q.user_id AND concept_key = q.concept_key)
		   FROM q
		 ON CONFLICT (user_id, concept_key, fingerprint) DO UPDATE SET body = EXCLUDED.body, updated_at = now()`,
		userID, questionID, body, QuestionNoteFP(questionID))
	if err != nil {
		return fmt.Errorf("topics: save question note: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func QuestionNoteSQL(alias string) string {
	return `COALESCE((SELECT n.body FROM concept_sections n WHERE n.user_id = ` + alias + `.user_id AND n.concept_key = ` + alias +
		`.concept_key AND n.fingerprint = 'question-note:' || ` + alias + `.id::text), '')`
}
