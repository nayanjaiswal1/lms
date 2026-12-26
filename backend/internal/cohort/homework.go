package cohort

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	KindAssignment = "assignment"
	KindProject    = "project"
	KindMaterial   = "material"

	listMax      = 200
	showcasePage = 24
	maxURL       = 2048
)

type HomeworkInput struct {
	Title              string    `json:"title"`
	Instructions       string    `json:"instructions"`
	Kind               string    `json:"kind"`
	MaxPoints          int       `json:"max_points"`
	DueAt              time.Time `json:"due_at"`
	AllowLate          bool      `json:"allow_late"`
	LatePenaltyPercent int       `json:"late_penalty_percent"`
	PeerReviewRequired bool      `json:"peer_review_required"`
	MinPeerReviews     int       `json:"min_peer_reviews"`
	StudentIDs         []string  `json:"student_ids"`
}

func (in HomeworkInput) validate() error {
	f := FieldError{}
	if t := strings.TrimSpace(in.Title); t == "" || len([]rune(t)) > 200 {
		f["title"] = "Use 1 to 200 characters."
	}
	if len(in.Instructions) > 20000 {
		f["instructions"] = "Keep it under 20000 characters."
	}
	if in.Kind != KindAssignment && in.Kind != KindProject && in.Kind != KindMaterial {
		f["kind"] = "Choose assignment, project or material."
	}
	if in.MaxPoints < 1 || in.MaxPoints > 1000 {
		f["max_points"] = "Use 1 to 1000."
	}
	if in.DueAt.IsZero() {
		f["due_at"] = "Choose a due date."
	}
	if in.LatePenaltyPercent < 0 || in.LatePenaltyPercent > 100 {
		f["late_penalty_percent"] = "Use 0 to 100."
	}
	if in.MinPeerReviews < 1 || in.MinPeerReviews > 5 {
		f["min_peer_reviews"] = "Use 1 to 5."
	}
	if len(in.StudentIDs) > listMax || slices.ContainsFunc(in.StudentIDs, func(id string) bool { return uuid.Validate(id) != nil }) {
		f["student_ids"] = "Choose students from the list."
	}
	if len(f) > 0 {
		return f
	}
	return nil
}

type Homework struct {
	ID                 string     `json:"id" db:"id"`
	Title              string     `json:"title" db:"title"`
	Instructions       string     `json:"instructions" db:"instructions"`
	Kind               string     `json:"kind" db:"kind"`
	MaxPoints          int        `json:"max_points" db:"max_points"`
	DueAt              time.Time  `json:"due_at" db:"due_at"`
	AllowLate          bool       `json:"allow_late" db:"allow_late"`
	LatePenaltyPercent int        `json:"late_penalty_percent" db:"late_penalty_percent"`
	PeerReviewRequired bool       `json:"peer_review_required" db:"peer_review_required"`
	MinPeerReviews     int        `json:"min_peer_reviews" db:"min_peer_reviews"`
	PeerAllocatedAt    *time.Time `json:"peer_allocated_at" db:"peer_allocated_at"`
	Submitted          int        `json:"submitted" db:"submitted"`
	Graded             int        `json:"graded" db:"graded"`
	MySubmittedAt      *time.Time `json:"my_submitted_at" db:"my_submitted_at"`
	MyScore            *float64   `json:"my_score" db:"my_score"`
	MyOpenedAt         *time.Time `json:"my_opened_at" db:"my_opened_at"`
	StudentIDs         []string   `json:"student_ids" db:"student_ids"`
	Assigned           int        `json:"assigned" db:"assigned"`
	Opened             int        `json:"opened" db:"opened"`
}

func assignedSQL(userExpr string) string {
	return `(h.for_everyone OR EXISTS (SELECT 1 FROM homework_students t WHERE t.homework_id = h.id AND t.user_id = ` + userExpr + `))`
}

var homeworkSQL = `SELECT h.id::text, h.title, h.instructions, h.kind, h.max_points, h.due_at, h.allow_late, h.late_penalty_percent,
	h.peer_review_required, h.min_peer_reviews, h.peer_allocated_at,
	(SELECT count(*) FROM homework_submissions s WHERE s.homework_id = h.id)::int AS submitted,
	(SELECT count(*) FROM homework_submissions s WHERE s.homework_id = h.id AND s.graded_at IS NOT NULL)::int AS graded,
	mine.submitted_at AS my_submitted_at, mine.score::float8 AS my_score,
	(SELECT o.opened_at FROM homework_opens o WHERE o.homework_id = h.id AND o.user_id = $2) AS my_opened_at,
	CASE WHEN $3 THEN ARRAY(SELECT t.user_id::text FROM homework_students t WHERE t.homework_id = h.id) ELSE '{}'::text[] END AS student_ids,
	(SELECT count(*) FROM group_members gm WHERE gm.group_id = h.group_id AND gm.role = 'student' AND ` + assignedSQL("gm.user_id") + `)::int AS assigned,
	(SELECT count(*) FROM homework_opens o WHERE o.homework_id = h.id)::int AS opened
	FROM homework h LEFT JOIN homework_submissions mine ON mine.homework_id = h.id AND mine.user_id = $2
	WHERE h.group_id = $1 AND ($3 OR ` + assignedSQL("$2") + `)`

func (s *Service) ListHomework(ctx context.Context, groupID, userID string, staff bool) ([]Homework, error) {
	return list[Homework](ctx, s.pool, "homework", homeworkSQL+` ORDER BY h.due_at DESC, h.id DESC LIMIT $4`, groupID, userID, staff, listMax)
}

func (s *Service) homework(ctx context.Context, groupID, id, userID string, staff bool) (Homework, error) {
	found, err := list[Homework](ctx, s.pool, "homework item", homeworkSQL+` AND h.id = $4`, groupID, userID, staff, id)
	if err != nil {
		return Homework{}, err
	}
	if len(found) == 0 {
		return Homework{}, ErrNotFound
	}
	return found[0], nil
}

func (s *Service) SaveHomework(ctx context.Context, orgID, groupID, actorID, id string, in HomeworkInput) (string, error) {
	if err := in.validate(); err != nil {
		return "", err
	}
	created := id == ""
	if created && in.DueAt.Before(s.now()) {
		return "", FieldError{"due_at": "Choose a due date that hasn't passed."}
	}
	everyone := len(in.StudentIDs) == 0
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		if created {
			id, err = one[string](ctx, tx, "create homework",
				`INSERT INTO homework (org_id, group_id, title, instructions, kind, max_points, due_at, allow_late, late_penalty_percent, peer_review_required, min_peer_reviews, created_by, for_everyone)
				 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13) RETURNING id::text`,
				orgID, groupID, strings.TrimSpace(in.Title), in.Instructions, in.Kind, in.MaxPoints, in.DueAt, in.AllowLate, in.LatePenaltyPercent, in.PeerReviewRequired, in.MinPeerReviews, actorID, everyone)
		} else {
			id, err = one[string](ctx, tx, "update homework",
				`UPDATE homework SET title = $3, instructions = $4, kind = $5, max_points = $6, due_at = $7, allow_late = $8,
				        late_penalty_percent = $9, peer_review_required = $10, min_peer_reviews = $11, for_everyone = $12, updated_at = now()
				 WHERE id = $1 AND group_id = $2
				   AND ($6 >= max_points OR NOT EXISTS (SELECT 1 FROM homework_submissions s WHERE s.homework_id = homework.id AND s.raw_score > $6))
				 RETURNING id::text`,
				id, groupID, strings.TrimSpace(in.Title), in.Instructions, in.Kind, in.MaxPoints, in.DueAt, in.AllowLate, in.LatePenaltyPercent, in.PeerReviewRequired, in.MinPeerReviews, everyone)
		}
		if err != nil {
			return err
		}
		students, err := assign(ctx, tx, groupID, id, in.StudentIDs)
		if err != nil {
			return err
		}
		if !created && everyone {
			return nil
		}
		title, due := "New homework: ", "Due "
		if in.Kind == KindMaterial {
			title, due = "New material: ", "Read or watch it by "
		}
		return s.notify(ctx, tx, orgID, "assignment_homework", title+strings.TrimSpace(in.Title),
			due+in.DueAt.UTC().Format("2 January 2006")+".", homeworkLink(groupID, id), "homework:"+id, false, students...)
	})
	return id, err
}

func assign(ctx context.Context, tx pgx.Tx, groupID, homeworkID string, chosen []string) ([]string, error) {
	if _, err := tx.Exec(ctx, `DELETE FROM homework_students WHERE homework_id = $1`, homeworkID); err != nil {
		return nil, fmt.Errorf("cohort: clear chosen students: %w", err)
	}
	if len(chosen) == 0 {
		return studentIDs(ctx, tx, groupID)
	}
	rows, err := tx.Query(ctx,
		`INSERT INTO homework_students (homework_id, user_id)
		 SELECT $1, gm.user_id FROM group_members gm WHERE gm.group_id = $2 AND gm.role = 'student' AND gm.user_id = ANY($3::uuid[])
		 RETURNING user_id::text`, homeworkID, groupID, chosen)
	if err != nil {
		return nil, fmt.Errorf("cohort: choose students: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("cohort: chosen student rows: %w", err)
	}
	slices.Sort(chosen)
	if len(ids) != len(slices.Compact(chosen)) {
		return nil, FieldError{"student_ids": "Choose students from the list."}
	}
	return ids, nil
}

func (s *Service) MarkOpened(ctx context.Context, homeworkID, userID string) error {
	if _, err := s.pool.Exec(ctx,
		`INSERT INTO homework_opens (homework_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, homeworkID, userID); err != nil {
		return fmt.Errorf("cohort: mark homework opened: %w", err)
	}
	return nil
}

type Recipient struct {
	UserID      string     `json:"user_id" db:"user_id"`
	Name        string     `json:"name" db:"name"`
	OpenedAt    *time.Time `json:"opened_at" db:"opened_at"`
	SubmittedAt *time.Time `json:"submitted_at" db:"submitted_at"`
	GradedAt    *time.Time `json:"graded_at" db:"graded_at"`
}

func (s *Service) Recipients(ctx context.Context, groupID, homeworkID string) ([]Recipient, error) {
	return list[Recipient](ctx, s.pool, "recipients",
		`SELECT gm.user_id::text, u.name, o.opened_at, s.submitted_at, s.graded_at
		 FROM homework h JOIN group_members gm ON gm.group_id = h.group_id AND gm.role = 'student' JOIN users u ON u.id = gm.user_id
		 LEFT JOIN homework_opens o ON o.homework_id = h.id AND o.user_id = gm.user_id
		 LEFT JOIN homework_submissions s ON s.homework_id = h.id AND s.user_id = gm.user_id
		 WHERE h.group_id = $1 AND h.id = $2 AND `+assignedSQL("gm.user_id")+`
		 ORDER BY s.submitted_at IS NOT NULL, o.opened_at IS NOT NULL, u.name, gm.user_id LIMIT $3`, groupID, homeworkID, 1000)
}

func homeworkLink(groupID, id string) string { return "/groups/" + groupID + "/homework/" + id }

func studentIDs(ctx context.Context, tx pgx.Tx, groupID string) ([]string, error) {
	rows, err := tx.Query(ctx, `SELECT user_id::text FROM group_members WHERE group_id = $1 AND role = 'student'`, groupID)
	if err != nil {
		return nil, fmt.Errorf("cohort: students: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("cohort: student rows: %w", err)
	}
	return ids, nil
}

func (s *Service) DeleteHomework(ctx context.Context, groupID, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM homework h WHERE h.id = $1 AND h.group_id = $2
		AND NOT EXISTS (SELECT 1 FROM homework_submissions s WHERE s.homework_id = h.id)`, id, groupID)
	if err != nil {
		return fmt.Errorf("cohort: delete homework: %w", err)
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	if _, err := one[string](ctx, s.pool, "homework exists", `SELECT id::text FROM homework WHERE id = $1 AND group_id = $2`, id, groupID); err != nil {
		return err
	}
	return ErrHasSubmissions
}

type Submission struct {
	ID                string     `json:"id" db:"id"`
	UserID            string     `json:"user_id" db:"user_id"`
	Name              string     `json:"name" db:"name"`
	Body              string     `json:"body" db:"body"`
	LinkURL           *string    `json:"link_url" db:"link_url"`
	SubmittedAt       time.Time  `json:"submitted_at" db:"submitted_at"`
	IsLate            bool       `json:"is_late" db:"is_late"`
	RawScore          *float64   `json:"raw_score" db:"raw_score"`
	Score             *float64   `json:"score" db:"score"`
	Feedback          *string    `json:"feedback" db:"feedback"`
	GradedAt          *time.Time `json:"graded_at" db:"graded_at"`
	ShowcaseRequested bool       `json:"showcase_requested" db:"showcase_requested"`
	ShowcaseApproved  bool       `json:"showcase_approved" db:"showcase_approved"`
	PeerRating        *float64   `json:"peer_rating" db:"peer_rating"`
	PeerDone          int        `json:"peer_done" db:"peer_done"`
	PeerTotal         int        `json:"peer_total" db:"peer_total"`
}

const submissionSQL = `SELECT s.id::text, s.user_id::text, u.name, s.body, s.link_url, s.submitted_at, s.is_late, s.raw_score::float8, s.score::float8,
	s.feedback, s.graded_at, s.showcase_requested, s.showcase_approved,
	(SELECT round(avg(p.rating), 1)::float8 FROM peer_reviews p WHERE p.submission_id = s.id) AS peer_rating,
	(SELECT count(p.rating) FROM peer_reviews p WHERE p.submission_id = s.id)::int AS peer_done,
	(SELECT count(*) FROM peer_reviews p WHERE p.submission_id = s.id)::int AS peer_total
	FROM homework_submissions s JOIN homework h ON h.id = s.homework_id AND h.group_id = $1 JOIN users u ON u.id = s.user_id
	WHERE s.homework_id = $2`

func (s *Service) Submissions(ctx context.Context, groupID, homeworkID string) ([]Submission, error) {
	return list[Submission](ctx, s.pool, "submissions", submissionSQL+` ORDER BY s.graded_at IS NOT NULL, s.submitted_at, s.id LIMIT $3`, groupID, homeworkID, 1000)
}

type Detail struct {
	Homework   Homework         `json:"homework"`
	Submission *Submission      `json:"submission"`
	ToReview   []ReviewTask     `json:"to_review"`
	Received   []ReceivedReview `json:"received"`
}

func (s *Service) Detail(ctx context.Context, groupID, homeworkID, userID string, staff bool) (Detail, error) {
	hw, err := s.homework(ctx, groupID, homeworkID, userID, staff)
	if err != nil {
		return Detail{}, err
	}
	out := Detail{Homework: hw}
	mine, err := list[Submission](ctx, s.pool, "my submission", submissionSQL+` AND s.user_id = $3`, groupID, homeworkID, userID)
	if err != nil {
		return Detail{}, err
	}
	if len(mine) > 0 {
		out.Submission = &mine[0]
	}
	if out.ToReview, err = s.toReview(ctx, homeworkID, userID); err != nil {
		return Detail{}, err
	}
	out.Received, err = s.received(ctx, homeworkID, userID)
	return out, err
}

func httpsURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Host != "" && len(raw) <= maxURL
}

func (s *Service) Submit(ctx context.Context, groupID, homeworkID, userID, body, link string) error {
	f := FieldError{}
	body, link = strings.TrimSpace(body), strings.TrimSpace(link)
	if body == "" && link == "" {
		f["body"] = "Write an answer or add a link."
	}
	if len(body) > 50000 {
		f["body"] = "Keep it under 50000 characters."
	}
	if link != "" && !httpsURL(link) {
		f["link_url"] = "Use a link that starts with https://."
	}
	if len(f) > 0 {
		return f
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var due time.Time
		var allowLate bool
		err := tx.QueryRow(ctx,
			`SELECT h.due_at, h.allow_late FROM homework h
			 JOIN group_members gm ON gm.group_id = h.group_id AND gm.user_id = $3 AND gm.role = 'student'
			 WHERE h.id = $1 AND h.group_id = $2 AND h.kind <> 'material' AND `+assignedSQL("$3")+` FOR SHARE OF h`, homeworkID, groupID, userID).Scan(&due, &allowLate)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotStudent
		}
		if err != nil {
			return fmt.Errorf("cohort: homework for submission: %w", err)
		}
		now := s.now()
		late := now.After(due)
		if late && !allowLate {
			return ErrClosed
		}
		tag, err := tx.Exec(ctx,
			`INSERT INTO homework_submissions (homework_id, user_id, body, link_url, submitted_at, is_late) VALUES ($1, $2, $3, NULLIF($4, ''), $5, $6)
			 ON CONFLICT (homework_id, user_id) DO UPDATE SET body = EXCLUDED.body, link_url = EXCLUDED.link_url,
			   submitted_at = EXCLUDED.submitted_at, is_late = EXCLUDED.is_late, showcase_approved = false
			 WHERE homework_submissions.graded_at IS NULL`, homeworkID, userID, body, link, now, late)
		if err != nil {
			return fmt.Errorf("cohort: save submission: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrGraded
		}
		return nil
	})
}

func finalScore(raw float64, late bool, penaltyPercent int) float64 {
	if late {
		raw *= 1 - float64(penaltyPercent)/100
	}
	return math.Round(raw*100) / 100
}

func (s *Service) Grade(ctx context.Context, orgID, groupID, homeworkID, submissionID, actorID string, raw float64, feedback string) error {
	if raw < 0 || math.IsNaN(raw) {
		return FieldError{"score": "Use 0 or more."}
	}
	if len(feedback) > 10000 {
		return FieldError{"feedback": "Keep it under 10000 characters."}
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var maxPoints, penalty int
		var late bool
		var user, title string
		err := tx.QueryRow(ctx,
			`SELECT h.max_points, h.late_penalty_percent, s.is_late, s.user_id::text, h.title FROM homework_submissions s
			 JOIN homework h ON h.id = s.homework_id WHERE s.id = $1 AND h.id = $2 AND h.group_id = $3 FOR UPDATE OF s`,
			submissionID, homeworkID, groupID).Scan(&maxPoints, &penalty, &late, &user, &title)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("cohort: submission to grade: %w", err)
		}
		if raw > float64(maxPoints) {
			return ErrTooManyPoints
		}
		if user == actorID {
			return ErrForbidden
		}
		if _, err := tx.Exec(ctx,
			`UPDATE homework_submissions SET raw_score = $2, score = $3, feedback = NULLIF($4, ''), graded_by = $5, graded_at = now() WHERE id = $1`,
			submissionID, raw, finalScore(raw, late, penalty), strings.TrimSpace(feedback), actorID); err != nil {
			return fmt.Errorf("cohort: save grade: %w", err)
		}
		return s.notify(ctx, tx, orgID, "assignment_graded", "Homework graded: "+title, "Your score and feedback are ready.",
			homeworkLink(groupID, homeworkID), "", false, user)
	})
}

func (s *Service) RequestShowcase(ctx context.Context, groupID, homeworkID, userID string, on bool) error {
	_, err := one[string](ctx, s.pool, "request showcase",
		`UPDATE homework_submissions s SET showcase_requested = $4, showcase_approved = showcase_approved AND $4
		 FROM homework h WHERE h.id = s.homework_id AND h.id = $1 AND h.group_id = $2 AND h.kind = 'project' AND s.user_id = $3 RETURNING s.id::text`,
		homeworkID, groupID, userID, on)
	return err
}

func (s *Service) ApproveShowcase(ctx context.Context, orgID, groupID, homeworkID, submissionID, actorID string, on bool) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		requested, err := one[bool](ctx, tx, "showcase request",
			`SELECT s.showcase_requested FROM homework_submissions s JOIN homework h ON h.id = s.homework_id
			 WHERE s.id = $1 AND h.id = $2 AND h.group_id = $3 FOR UPDATE OF s`, submissionID, homeworkID, groupID)
		if err != nil {
			return err
		}
		if on && !requested {
			return ErrNotRequested
		}
		if _, err := tx.Exec(ctx, `UPDATE homework_submissions SET showcase_approved = $2 WHERE id = $1`, submissionID, on); err != nil {
			return fmt.Errorf("cohort: approve showcase: %w", err)
		}
		return audit(ctx, tx, orgID, actorID, "showcase.reviewed", "homework_submission", submissionID, nil, map[string]bool{"approved": on})
	})
}

type ShowcaseItem struct {
	ID      string    `json:"id" db:"id"`
	Title   string    `json:"title" db:"title"`
	Author  string    `json:"author" db:"author"`
	Summary string    `json:"summary" db:"summary"`
	LinkURL *string   `json:"link_url" db:"link_url"`
	Group   string    `json:"group" db:"group_name"`
	At      time.Time `json:"submitted_at" db:"submitted_at"`
}

func (s *Service) Showcase(ctx context.Context, orgSlug string) (string, []ShowcaseItem, error) {
	name, err := one[string](ctx, s.pool, "showcase org", `SELECT name FROM organizations WHERE slug = $1 AND status = 'active'`, orgSlug)
	if err != nil {
		return "", nil, err
	}
	items, err := list[ShowcaseItem](ctx, s.pool, "showcase",
		`SELECT s.id::text, h.title, u.name AS author, left(s.body, 600) AS summary, s.link_url, g.name AS group_name, s.submitted_at
		 FROM homework_submissions s JOIN homework h ON h.id = s.homework_id JOIN groups g ON g.id = h.group_id
		 JOIN organizations o ON o.id = h.org_id AND o.slug = $1 JOIN users u ON u.id = s.user_id
		 WHERE s.showcase_approved ORDER BY s.submitted_at DESC, s.id DESC LIMIT $2`, orgSlug, showcasePage)
	return name, items, err
}
