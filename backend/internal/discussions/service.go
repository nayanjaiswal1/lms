package discussions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/notifications"
	"github.com/nayanjaiswal1/kit/pagination"
)

const (
	maxTitle = 200
	minTitle = 5
	maxBody  = 10000
	maxTags  = 5
	maxTag   = 30
)

var (
	ErrNotFound  = errors.New("discussions: not found")
	ErrForbidden = errors.New("discussions: forbidden")
	ErrLocked    = errors.New("discussions: thread is locked")
)

type Viewer struct {
	OrgID, UserID string
	Moderator     bool
}

type Thread struct {
	ID              string    `json:"id"`
	CourseID        string    `json:"course_id"`
	ModuleID        *string   `json:"module_id"`
	ModuleTitle     *string   `json:"module_title"`
	AuthorID        *string   `json:"author_id"`
	AuthorName      string    `json:"author_name"`
	Title           string    `json:"title"`
	Body            string    `json:"body"`
	Tags            []string  `json:"tags"`
	IsPinned        bool      `json:"is_pinned"`
	IsLocked        bool      `json:"is_locked"`
	AcceptedReplyID *string   `json:"accepted_reply_id"`
	LastActivityAt  time.Time `json:"last_activity_at"`
	CreatedAt       time.Time `json:"created_at"`
	Replies         int       `json:"replies"`
	Score           int       `json:"score"`
	MyVote          int       `json:"my_vote"`
	Subscribed      bool      `json:"subscribed"`
}

type Reply struct {
	ID         string    `json:"id"`
	AuthorID   *string   `json:"author_id"`
	AuthorName string    `json:"author_name"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"created_at"`
	Score      int       `json:"score"`
	MyVote     int       `json:"my_vote"`
}

type ThreadInput struct {
	ModuleID *string  `json:"module_id"`
	Title    string   `json:"title"`
	Body     string   `json:"body"`
	Tags     []string `json:"tags"`
}

func validBody(s string) bool {
	n := utf8.RuneCountInString(s)
	return n > 0 && n <= maxBody
}

func (in *ThreadInput) Validate() map[string]string {
	fields := map[string]string{}
	in.Title, in.Body = strings.TrimSpace(in.Title), strings.TrimSpace(in.Body)
	if n := utf8.RuneCountInString(in.Title); n < minTitle || n > maxTitle {
		fields["title"] = "Use 5 to 200 characters."
	}
	if !validBody(in.Body) {
		fields["body"] = "Write up to 10,000 characters."
	}
	tags := []string{}
	for _, t := range in.Tags {
		if t = strings.ToLower(strings.TrimSpace(t)); t != "" {
			tags = append(tags, t)
		}
		if utf8.RuneCountInString(t) > maxTag {
			fields["tags"] = "Keep each tag under 30 characters."
		}
	}
	if len(tags) > maxTags {
		fields["tags"] = "Use up to 5 tags."
	}
	in.Tags = tags
	return fields
}

type Service struct {
	pool  *pgxpool.Pool
	notif *notifications.Service
}

func NewService(pool *pgxpool.Pool, notif *notifications.Service) *Service {
	return &Service{pool: pool, notif: notif}
}

func (s *Service) CourseAccess(ctx context.Context, v Viewer, courseID string) error {
	var exists, enrolled bool
	if err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM courses WHERE id = $1 AND org_id = $2),
		        EXISTS (SELECT 1 FROM enrollments WHERE course_id = $1 AND user_id = $3)`,
		courseID, v.OrgID, v.UserID).Scan(&exists, &enrolled); err != nil {
		return fmt.Errorf("discussions: course access: %w", err)
	}
	switch {
	case !exists:
		return ErrNotFound
	case !enrolled && !v.Moderator:
		return ErrForbidden
	}
	return nil
}

func (s *Service) threadAccess(ctx context.Context, v Viewer, threadID string) error {
	var courseID string
	err := s.pool.QueryRow(ctx, `SELECT course_id FROM discussion_threads WHERE id = $1 AND org_id = $2 AND deleted_at IS NULL`,
		threadID, v.OrgID).Scan(&courseID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("discussions: thread access: %w", err)
	}
	return s.CourseAccess(ctx, v, courseID)
}

const threadSelect = `SELECT t.id, t.course_id, t.module_id, cm.title, t.author_id, COALESCE(u.name, 'Deleted user'),
	t.title, t.body, t.tags, t.is_pinned, t.is_locked, t.accepted_reply_id, t.last_activity_at, t.created_at,
	(SELECT count(*) FROM discussion_replies r WHERE r.thread_id = t.id AND r.deleted_at IS NULL)::int,
	COALESCE((SELECT sum(value) FROM discussion_votes WHERE target_id = t.id), 0)::int,
	COALESCE((SELECT value FROM discussion_votes WHERE target_id = t.id AND user_id = $1), 0)::int,
	EXISTS (SELECT 1 FROM discussion_subscriptions WHERE thread_id = t.id AND user_id = $1)
	FROM discussion_threads t
	LEFT JOIN users u ON u.id = t.author_id
	LEFT JOIN course_modules cm ON cm.id = t.module_id
	WHERE t.org_id = $2 AND t.deleted_at IS NULL`

func scanThread(row pgx.Row) (Thread, error) {
	var t Thread
	err := row.Scan(&t.ID, &t.CourseID, &t.ModuleID, &t.ModuleTitle, &t.AuthorID, &t.AuthorName, &t.Title, &t.Body, &t.Tags,
		&t.IsPinned, &t.IsLocked, &t.AcceptedReplyID, &t.LastActivityAt, &t.CreatedAt, &t.Replies, &t.Score, &t.MyVote, &t.Subscribed)
	return t, err
}

type ListFilter struct {
	ModuleID, Tag, Search string
	Pinned                bool
}

func (s *Service) List(ctx context.Context, v Viewer, courseID string, f ListFilter, p pagination.Params) (pagination.Page[Thread], error) {
	if err := s.CourseAccess(ctx, v, courseID); err != nil {
		return pagination.Page[Thread]{}, err
	}
	return pagination.Query(ctx, s.pool, p, pagination.Keyset[Thread]{
		Select: threadSelect + ` AND t.course_id = $3 AND t.is_pinned = $4
			AND ($5 = '' OR t.module_id::text = $5) AND ($6 = '' OR $6 = ANY (t.tags))
			AND ($7 = '' OR strpos(lower(t.title || ' ' || t.body), lower($7)) > 0)`,
		Args:    []any{v.UserID, v.OrgID, courseID, f.Pinned, f.ModuleID, strings.ToLower(f.Tag), f.Search},
		TimeCol: "t.last_activity_at", IDCol: "t.id",
		Scan: func(rows pgx.Rows) (Thread, error) { return scanThread(rows) },
		Key:  func(t Thread) (time.Time, string) { return t.LastActivityAt, t.ID },
	})
}

func (s *Service) Get(ctx context.Context, v Viewer, id string) (Thread, error) {
	if err := s.threadAccess(ctx, v, id); err != nil {
		return Thread{}, err
	}
	t, err := scanThread(s.pool.QueryRow(ctx, threadSelect+` AND t.id = $3`, v.UserID, v.OrgID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Thread{}, ErrNotFound
	}
	if err != nil {
		return Thread{}, fmt.Errorf("discussions: get: %w", err)
	}
	return t, nil
}

func (s *Service) Replies(ctx context.Context, v Viewer, threadID string, p pagination.Params) (pagination.Page[Reply], error) {
	if err := s.threadAccess(ctx, v, threadID); err != nil {
		return pagination.Page[Reply]{}, err
	}
	return pagination.Query(ctx, s.pool, p, pagination.Keyset[Reply]{
		Select: `SELECT r.id, r.author_id, COALESCE(u.name, 'Deleted user'), r.body, r.created_at,
			COALESCE((SELECT sum(value) FROM discussion_votes WHERE target_id = r.id), 0)::int,
			COALESCE((SELECT value FROM discussion_votes WHERE target_id = r.id AND user_id = $2), 0)::int
			FROM discussion_replies r LEFT JOIN users u ON u.id = r.author_id
			WHERE r.thread_id = $1 AND r.deleted_at IS NULL`,
		Args: []any{threadID, v.UserID}, TimeCol: "r.created_at", IDCol: "r.id",
		Scan: func(rows pgx.Rows) (Reply, error) {
			var r Reply
			err := rows.Scan(&r.ID, &r.AuthorID, &r.AuthorName, &r.Body, &r.CreatedAt, &r.Score, &r.MyVote)
			return r, err
		},
		Key: func(r Reply) (time.Time, string) { return r.CreatedAt, r.ID },
	})
}

func (s *Service) Create(ctx context.Context, v Viewer, courseID string, in ThreadInput) (string, error) {
	if err := s.CourseAccess(ctx, v, courseID); err != nil {
		return "", err
	}
	var id string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx,
			`INSERT INTO discussion_threads (org_id, course_id, module_id, author_id, title, body, tags)
			 SELECT $1, $2, $3::uuid, $4, $5, $6, $7
			 WHERE $3::uuid IS NULL OR EXISTS (SELECT 1 FROM course_modules WHERE id = $3::uuid AND course_id = $2 AND deleted_at IS NULL)
			 RETURNING id`, v.OrgID, courseID, in.ModuleID, v.UserID, in.Title, in.Body, in.Tags).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("discussions: create: %w", err)
		}
		return subscribe(ctx, tx, id, v.UserID)
	})
	return id, err
}

func subscribe(ctx context.Context, tx pgx.Tx, threadID, userID string) error {
	if _, err := tx.Exec(ctx, `INSERT INTO discussion_subscriptions (thread_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		threadID, userID); err != nil {
		return fmt.Errorf("discussions: subscribe: %w", err)
	}
	return nil
}

func (s *Service) Reply(ctx context.Context, v Viewer, threadID, body string) (string, error) {
	if err := s.threadAccess(ctx, v, threadID); err != nil {
		return "", err
	}
	var id string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var locked bool
		var title, slug string
		if err := tx.QueryRow(ctx, `SELECT t.is_locked, t.title, c.slug FROM discussion_threads t JOIN courses c ON c.id = t.course_id
			WHERE t.id = $1 FOR UPDATE OF t`, threadID).Scan(&locked, &title, &slug); err != nil {
			return fmt.Errorf("discussions: lock thread: %w", err)
		}
		if locked {
			return ErrLocked
		}
		if err := tx.QueryRow(ctx, `INSERT INTO discussion_replies (thread_id, author_id, body) VALUES ($1, $2, $3) RETURNING id`,
			threadID, v.UserID, body).Scan(&id); err != nil {
			return fmt.Errorf("discussions: reply: %w", err)
		}
		if _, err := tx.Exec(ctx, `UPDATE discussion_threads SET last_activity_at = now() WHERE id = $1`, threadID); err != nil {
			return fmt.Errorf("discussions: touch thread: %w", err)
		}
		rows, err := tx.Query(ctx, `SELECT s.user_id::text FROM discussion_subscriptions s
			JOIN org_members om ON om.user_id = s.user_id AND om.org_id = $3 AND om.status = 'active'
			WHERE s.thread_id = $1 AND s.user_id <> $2`, threadID, v.UserID, v.OrgID)
		if err != nil {
			return fmt.Errorf("discussions: subscribers: %w", err)
		}
		users, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return fmt.Errorf("discussions: subscriber rows: %w", err)
		}
		if err := subscribe(ctx, tx, threadID, v.UserID); err != nil {
			return err
		}
		link := "/courses/" + slug + "/discussions/" + threadID
		return s.notif.NotifyMany(ctx, tx, notifications.New{
			OrgID: v.OrgID, Type: "discussion.reply", Title: "New reply: " + title, LinkURL: &link,
			DedupeKey: "discussion_reply:" + id,
		}, users)
	})
	return id, err
}

func (s *Service) Vote(ctx context.Context, v Viewer, threadID, targetID string, value int) (int, error) {
	if err := s.threadAccess(ctx, v, threadID); err != nil {
		return 0, err
	}
	mine := 0
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var ok bool
		if err := tx.QueryRow(ctx, `SELECT $1::uuid = $2::uuid OR EXISTS (
			SELECT 1 FROM discussion_replies WHERE id = $2 AND thread_id = $1 AND deleted_at IS NULL)`, threadID, targetID).Scan(&ok); err != nil {
			return fmt.Errorf("discussions: vote target: %w", err)
		}
		if !ok {
			return ErrNotFound
		}
		if value == 0 {
			if _, err := tx.Exec(ctx, `DELETE FROM discussion_votes WHERE user_id = $1 AND target_id = $2`, v.UserID, targetID); err != nil {
				return fmt.Errorf("discussions: remove vote: %w", err)
			}
			return nil
		}
		mine = value
		if _, err := tx.Exec(ctx, `INSERT INTO discussion_votes (user_id, target_id, value) VALUES ($1, $2, $3)
			ON CONFLICT (user_id, target_id) DO UPDATE SET value = EXCLUDED.value`, v.UserID, targetID, value); err != nil {
			return fmt.Errorf("discussions: vote: %w", err)
		}
		return nil
	})
	return mine, err
}

func (s *Service) SetSubscribed(ctx context.Context, v Viewer, threadID string, on bool) error {
	if err := s.threadAccess(ctx, v, threadID); err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if on {
			return subscribe(ctx, tx, threadID, v.UserID)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM discussion_subscriptions WHERE thread_id = $1 AND user_id = $2`, threadID, v.UserID); err != nil {
			return fmt.Errorf("discussions: unsubscribe: %w", err)
		}
		return nil
	})
}

func (s *Service) Accept(ctx context.Context, v Viewer, threadID string, replyID *string) error {
	if err := s.threadAccess(ctx, v, threadID); err != nil {
		return err
	}
	tag, err := s.pool.Exec(ctx,
		`UPDATE discussion_threads t SET accepted_reply_id = $2::uuid
		 WHERE t.id = $1 AND (t.author_id = $3 OR $4)
		   AND ($2::uuid IS NULL OR EXISTS (SELECT 1 FROM discussion_replies r WHERE r.id = $2::uuid AND r.thread_id = t.id AND r.deleted_at IS NULL))`,
		threadID, replyID, v.UserID, v.Moderator)
	if err != nil {
		return fmt.Errorf("discussions: accept: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrForbidden
	}
	return nil
}

func auditTx(ctx context.Context, tx pgx.Tx, v Viewer, action, targetType, id string) error {
	if _, err := tx.Exec(ctx,
		`INSERT INTO audit_logs (org_id, actor_user_id, action, target_type, target_id) VALUES ($1, $2, $3, $4, $5)`,
		v.OrgID, v.UserID, action, targetType, id); err != nil {
		return fmt.Errorf("discussions: audit: %w", err)
	}
	return nil
}

type Flags struct {
	Pinned *bool `json:"is_pinned"`
	Locked *bool `json:"is_locked"`
}

func (s *Service) SetFlags(ctx context.Context, v Viewer, threadID string, f Flags) error {
	if !v.Moderator {
		return ErrForbidden
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`UPDATE discussion_threads SET is_pinned = COALESCE($3, is_pinned), is_locked = COALESCE($4, is_locked)
			 WHERE id = $1 AND org_id = $2 AND deleted_at IS NULL`, threadID, v.OrgID, f.Pinned, f.Locked)
		if err != nil {
			return fmt.Errorf("discussions: set flags: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		for _, c := range []struct {
			set     *bool
			on, off string
		}{{f.Pinned, "discussion.pinned", "discussion.unpinned"}, {f.Locked, "discussion.locked", "discussion.unlocked"}} {
			if c.set == nil {
				continue
			}
			action := c.off
			if *c.set {
				action = c.on
			}
			if err := auditTx(ctx, tx, v, action, "discussion_thread", threadID); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) Delete(ctx context.Context, v Viewer, threadID, replyID string) error {
	if err := s.threadAccess(ctx, v, threadID); err != nil {
		return err
	}
	query, kind, id := `UPDATE discussion_threads SET deleted_at = now() WHERE id = $1 AND $1 = $2 AND deleted_at IS NULL AND (author_id = $3 OR $4)
		RETURNING author_id IS DISTINCT FROM $3`, "discussion_thread", threadID
	if replyID != "" {
		query, kind, id = `UPDATE discussion_replies SET deleted_at = now() WHERE thread_id = $1 AND id = $2 AND deleted_at IS NULL AND (author_id = $3 OR $4)
			RETURNING author_id IS DISTINCT FROM $3`, "discussion_reply", replyID
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var moderated bool
		err := tx.QueryRow(ctx, query, threadID, id, v.UserID, v.Moderator).Scan(&moderated)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrForbidden
		}
		if err != nil {
			return fmt.Errorf("discussions: delete: %w", err)
		}
		if replyID != "" {
			if _, err := tx.Exec(ctx, `UPDATE discussion_threads SET accepted_reply_id = NULL WHERE id = $1 AND accepted_reply_id = $2`, threadID, replyID); err != nil {
				return fmt.Errorf("discussions: clear accepted: %w", err)
			}
		}
		if !moderated {
			return nil
		}
		return auditTx(ctx, tx, v, "discussion.deleted", kind, id)
	})
}
