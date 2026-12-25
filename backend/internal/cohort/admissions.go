package cohort

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/mindforge/backend/internal/groups"
)

const (
	questionMCQ  = "mcq"
	questionText = "text"

	appPending    = "pending"
	appAccepted   = "accepted"
	appWaitlisted = "waitlisted"
	appRejected   = "rejected"
	appWithdrawn  = "withdrawn"

	maxFormQuestions = 50
	applicationsPage = 20
)

type FormQuestion struct {
	ID       string   `json:"id"`
	Prompt   string   `json:"prompt"`
	Type     string   `json:"type"`
	Options  []string `json:"options"`
	Correct  string   `json:"correct,omitempty"`
	Required bool     `json:"required"`
	Points   int      `json:"points"`
}

type AdmissionForm struct {
	IsOpen        bool           `json:"is_open" db:"is_open"`
	ClosesAt      *time.Time     `json:"closes_at" db:"closes_at"`
	Intro         string         `json:"intro" db:"intro"`
	Questions     []FormQuestion `json:"questions" db:"questions"`
	PassThreshold *int           `json:"pass_threshold" db:"pass_threshold"`
}

func (f AdmissionForm) validate() error {
	bad := FieldError{}
	if len(f.Intro) > 5000 {
		bad["intro"] = "Keep it under 5000 characters."
	}
	if f.PassThreshold != nil && (*f.PassThreshold < 0 || *f.PassThreshold > 100) {
		bad["pass_threshold"] = "Use 0 to 100."
	}
	if len(f.Questions) > maxFormQuestions {
		bad["questions"] = "Use at most 50 questions."
	}
	seen := map[string]bool{}
	for i, q := range f.Questions {
		where := fmt.Sprintf("Question %d: ", i+1)
		switch {
		case q.ID == "" || len(q.ID) > 64 || seen[q.ID]:
			bad["questions"] = where + "needs its own id."
		case strings.TrimSpace(q.Prompt) == "" || len(q.Prompt) > 2000:
			bad["questions"] = where + "write 1 to 2000 characters."
		case q.Points < 1 || q.Points > 100:
			bad["questions"] = where + "use 1 to 100 points."
		case q.Type == questionMCQ && (len(q.Options) < 2 || len(q.Options) > 10 || !slices.Contains(q.Options, q.Correct)):
			bad["questions"] = where + "add 2 to 10 options and choose the correct one."
		case q.Type != questionMCQ && q.Type != questionText:
			bad["questions"] = where + "choose multiple choice or text."
		}
		seen[q.ID] = true
	}
	if len(bad) > 0 {
		return bad
	}
	return nil
}

func (s *Service) Form(ctx context.Context, groupID string) (AdmissionForm, error) {
	found, err := list[AdmissionForm](ctx, s.pool, "admission form",
		`SELECT is_open, closes_at, intro, questions, pass_threshold FROM group_admissions WHERE group_id = $1`, groupID)
	if err != nil {
		return AdmissionForm{}, err
	}
	if len(found) == 0 {
		return AdmissionForm{Questions: []FormQuestion{}}, nil
	}
	return found[0], nil
}

func (s *Service) SaveForm(ctx context.Context, orgID, groupID, actorID string, f AdmissionForm) error {
	if f.Questions == nil {
		f.Questions = []FormQuestion{}
	}
	if err := f.validate(); err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`INSERT INTO group_admissions (group_id, org_id, is_open, closes_at, intro, questions, pass_threshold) VALUES ($1, $2, $3, $4, $5, $6, $7)
			 ON CONFLICT (group_id) DO UPDATE SET is_open = EXCLUDED.is_open, closes_at = EXCLUDED.closes_at, intro = EXCLUDED.intro,
			   questions = EXCLUDED.questions, pass_threshold = EXCLUDED.pass_threshold, updated_at = now()`,
			groupID, orgID, f.IsOpen, f.ClosesAt, f.Intro, f.Questions, f.PassThreshold); err != nil {
			return fmt.Errorf("cohort: save form: %w", err)
		}
		return audit(ctx, tx, orgID, actorID, "admissions.form_updated", "group", groupID, nil, map[string]any{"is_open": f.IsOpen, "questions": len(f.Questions)})
	})
}

func scoreApplication(questions []FormQuestion, answers map[string]string, points map[string]int) *float64 {
	var c component
	for _, q := range questions {
		earned, scored := points[q.ID]
		if q.Type == questionMCQ {
			scored, earned = true, 0
			if strings.EqualFold(strings.TrimSpace(answers[q.ID]), strings.TrimSpace(q.Correct)) {
				earned = q.Points
			}
		}
		if scored {
			c.earned += float64(earned)
			c.possible += float64(q.Points)
		}
	}
	return c.pct()
}

type OpenAdmission struct {
	GroupID     string     `json:"group_id" db:"group_id"`
	Name        string     `json:"name" db:"name"`
	Description *string    `json:"description" db:"description"`
	Intro       string     `json:"intro" db:"intro"`
	StartsAt    *time.Time `json:"starts_at" db:"starts_at"`
	ClosesAt    *time.Time `json:"closes_at" db:"closes_at"`
	MyStatus    *string    `json:"my_status" db:"my_status"`
	MyNote      *string    `json:"my_note" db:"my_note"`
	IsOpen      bool       `json:"is_open" db:"open_now"`
}

func (s *Service) OpenAdmissions(ctx context.Context, orgID, userID string) ([]OpenAdmission, error) {
	return list[OpenAdmission](ctx, s.pool, "open admissions",
		`SELECT g.id::text AS group_id, g.name, g.description, f.intro, g.starts_at, f.closes_at, a.status AS my_status, a.decision_note AS my_note,
		        f.is_open AND (f.closes_at IS NULL OR f.closes_at > $3) AS open_now
		 FROM group_admissions f JOIN groups g ON g.id = f.group_id AND g.status = 'active'
		 LEFT JOIN group_applications a ON a.group_id = g.id AND a.user_id = $2
		 WHERE f.org_id = $1 AND (a.id IS NOT NULL OR (f.is_open AND (f.closes_at IS NULL OR f.closes_at > $3)
		       AND NOT EXISTS (SELECT 1 FROM group_members m WHERE m.group_id = g.id AND m.user_id = $2)))
		 ORDER BY f.closes_at NULLS LAST, g.name, g.id LIMIT $4`, orgID, userID, s.now(), listMax)
}

func (s *Service) openForm(ctx context.Context, orgID, groupID string) (AdmissionForm, error) {
	if _, err := one[string](ctx, s.pool, "admission group",
		`SELECT id::text FROM groups WHERE id = $1 AND org_id = $2 AND status = 'active'`, groupID, orgID); err != nil {
		return AdmissionForm{}, err
	}
	f, err := s.Form(ctx, groupID)
	if err != nil {
		return AdmissionForm{}, err
	}
	if !f.IsOpen || (f.ClosesAt != nil && !s.now().Before(*f.ClosesAt)) {
		return AdmissionForm{}, ErrAdmissionsShut
	}
	return f, nil
}

func (s *Service) ApplicantForm(ctx context.Context, orgID, groupID string) (AdmissionForm, error) {
	f, err := s.openForm(ctx, orgID, groupID)
	for i := range f.Questions {
		f.Questions[i].Correct = ""
	}
	f.PassThreshold = nil
	return f, err
}

func (s *Service) Apply(ctx context.Context, orgID, groupID, userID, motivation string, answers map[string]string) error {
	f, err := s.openForm(ctx, orgID, groupID)
	if err != nil {
		return err
	}
	bad := FieldError{}
	motivation = strings.TrimSpace(motivation)
	if n := utf8.RuneCountInString(motivation); n < 50 || n > 5000 {
		bad["motivation"] = "Write 50 to 5000 characters."
	}
	clean := map[string]string{}
	for _, q := range f.Questions {
		a := strings.TrimSpace(answers[q.ID])
		switch {
		case a == "" && q.Required:
			bad[q.ID] = "Answer this question."
		case len(a) > 5000:
			bad[q.ID] = "Keep it under 5000 characters."
		case a != "" && q.Type == questionMCQ && !slices.Contains(q.Options, a):
			bad[q.ID] = "Choose one of the options."
		case a != "":
			clean[q.ID] = a
		}
	}
	if len(bad) > 0 {
		return bad
	}
	member, err := one[bool](ctx, s.pool, "membership", `SELECT EXISTS (SELECT 1 FROM group_members WHERE group_id = $1 AND user_id = $2)`, groupID, userID)
	if err != nil {
		return err
	}
	if member {
		return ErrAlreadyMember
	}
	_, err = s.pool.Exec(ctx,
		`INSERT INTO group_applications (org_id, group_id, user_id, motivation, questions, answers, score) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		orgID, groupID, userID, motivation, f.Questions, clean, scoreApplication(f.Questions, clean, nil))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrAlreadyApplied
	}
	if err != nil {
		return fmt.Errorf("cohort: apply: %w", err)
	}
	return nil
}

func (s *Service) Withdraw(ctx context.Context, orgID, groupID, userID string) error {
	_, err := one[string](ctx, s.pool, "withdraw",
		`UPDATE group_applications SET status = 'withdrawn' WHERE group_id = $1 AND org_id = $2 AND user_id = $3 AND status IN ('pending', 'waitlisted') RETURNING id::text`,
		groupID, orgID, userID)
	return err
}

type Application struct {
	ID         string            `json:"id" db:"id"`
	UserID     string            `json:"user_id" db:"user_id"`
	Name       string            `json:"name" db:"name"`
	Email      string            `json:"email" db:"email"`
	Motivation string            `json:"motivation" db:"motivation"`
	Questions  []FormQuestion    `json:"questions" db:"questions"`
	Answers    map[string]string `json:"answers" db:"answers"`
	Points     map[string]int    `json:"points" db:"points"`
	Score      *float64          `json:"score" db:"score"`
	Suggested  *string           `json:"suggested" db:"-"`
	Status     string            `json:"status" db:"status"`
	Note       *string           `json:"decision_note" db:"decision_note"`
	ReviewedAt *time.Time        `json:"reviewed_at" db:"reviewed_at"`
	AppliedAt  time.Time         `json:"applied_at" db:"applied_at"`
}

func (s *Service) Applications(ctx context.Context, groupID, status, search string, page int) ([]Application, int, error) {
	f, err := s.Form(ctx, groupID)
	if err != nil {
		return nil, 0, err
	}
	const where = ` FROM group_applications a JOIN users u ON u.id = a.user_id
		WHERE a.group_id = $1 AND ($2 = '' OR a.status = $2) AND ($3 = '' OR strpos(lower(u.name || ' ' || u.email), lower($3)) > 0)`
	total, err := one[int](ctx, s.pool, "application count", `SELECT count(*)::int`+where, groupID, status, search)
	if err != nil {
		return nil, 0, err
	}
	items, err := list[Application](ctx, s.pool, "applications",
		`SELECT a.id::text, a.user_id::text, u.name, u.email::text, a.motivation, a.questions, a.answers, a.points, a.score::float8, a.status, a.decision_note, a.reviewed_at, a.applied_at`+
			where+` ORDER BY a.score DESC NULLS LAST, a.applied_at, a.id LIMIT $4 OFFSET $5`, groupID, status, search, applicationsPage, (max(page, 1)-1)*applicationsPage)
	if err != nil {
		return nil, 0, err
	}
	for i, a := range items {
		if f.PassThreshold == nil || a.Score == nil || a.Status != appPending {
			continue
		}
		suggested := appWaitlisted
		if *a.Score >= float64(*f.PassThreshold) {
			suggested = appAccepted
		}
		items[i].Suggested = &suggested
	}
	return items, total, nil
}

func canMove(from, to string) bool {
	switch to {
	case appAccepted, appRejected:
		return from == appPending || from == appWaitlisted
	case appWaitlisted:
		return from == appPending
	}
	return false
}

type applicationRow struct {
	UserID    string            `db:"user_id"`
	GroupName string            `db:"group_name"`
	Status    string            `db:"status"`
	Questions []FormQuestion    `db:"questions"`
	Answers   map[string]string `db:"answers"`
}

func lockApplication(ctx context.Context, tx pgx.Tx, groupID, id string) (applicationRow, error) {
	found, err := list[applicationRow](ctx, tx, "application",
		`SELECT a.user_id::text, g.name AS group_name, a.status, a.questions, a.answers FROM group_applications a JOIN groups g ON g.id = a.group_id
		 WHERE a.id = $1 AND a.group_id = $2 FOR UPDATE OF a`, id, groupID)
	if err != nil {
		return applicationRow{}, err
	}
	if len(found) == 0 {
		return applicationRow{}, ErrNotFound
	}
	return found[0], nil
}

func (s *Service) ScoreText(ctx context.Context, groupID, id string, points map[string]int) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		app, err := lockApplication(ctx, tx, groupID, id)
		if err != nil {
			return err
		}
		for qid, p := range points {
			i := slices.IndexFunc(app.Questions, func(q FormQuestion) bool { return q.ID == qid && q.Type == questionText })
			if i < 0 || p < 0 || p > app.Questions[i].Points {
				return FieldError{"points": "Use 0 up to the points of each text question."}
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE group_applications SET points = $2, score = $3 WHERE id = $1`,
			id, points, scoreApplication(app.Questions, app.Answers, points)); err != nil {
			return fmt.Errorf("cohort: score application: %w", err)
		}
		return nil
	})
}

func (s *Service) Decide(ctx context.Context, orgID, groupID, id, actorID, status, note string) error {
	note = strings.TrimSpace(note)
	if status == appRejected && note == "" {
		return FieldError{"note": "Give a reason for the rejection."}
	}
	if len(note) > 2000 {
		return FieldError{"note": "Keep it under 2000 characters."}
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		app, err := lockApplication(ctx, tx, groupID, id)
		if err != nil {
			return err
		}
		if !canMove(app.Status, status) {
			return ErrBadTransition
		}
		if app.UserID == actorID {
			return ErrForbidden
		}
		if _, err := tx.Exec(ctx, `UPDATE group_applications SET status = $2, decision_note = NULLIF($3, ''), reviewed_by = $4, reviewed_at = now() WHERE id = $1`,
			id, status, note, actorID); err != nil {
			return fmt.Errorf("cohort: save decision: %w", err)
		}
		title, body, link := "Your application to "+app.GroupName, "You are on the waiting list.", "/admissions"
		switch status {
		case appAccepted:
			res, err := groups.AddStudentsTx(ctx, tx, orgID, groupID, actorID, []string{app.UserID})
			if err != nil {
				return fmt.Errorf("cohort: add accepted student: %w", err)
			}
			body, link = "You are accepted. Welcome!", "/groups/"+groupID
			if len(res.Waitlisted) > 0 {
				body, link = "You are accepted. All seats are taken now, so you join as soon as one is free.", "/admissions"
			}
		case appRejected:
			body = "Your application was not accepted. " + note
		}
		if err := audit(ctx, tx, orgID, actorID, "admissions."+status, "group_application", id, map[string]string{"status": app.Status}, map[string]string{"status": status}); err != nil {
			return err
		}
		return s.notify(ctx, tx, orgID, "admission_decision", title, body, link, "admission:"+id+":"+status, true, app.UserID)
	})
}
