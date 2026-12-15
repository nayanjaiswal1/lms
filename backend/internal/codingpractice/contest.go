package codingpractice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nayanjaiswal1/kit/pagination"

	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/codesim"
)

const (
	phaseDraft    = "draft"
	phaseUpcoming = "upcoming"
	phaseRunning  = "running"
	phaseEnded    = "ended"

	maxContestProblems = 26
	boardTop           = 100
)

var (
	errContestNotFound    = errors.New("codingpractice: contest not found")
	errContestStarted     = errors.New("codingpractice: contest already started")
	errContestNotRunning  = errors.New("codingpractice: contest not running")
	errContestClosed      = errors.New("codingpractice: contest registration closed")
	errContestNotEntered  = errors.New("codingpractice: not registered for the contest")
	errContestOrganiser   = errors.New("codingpractice: organisers cannot compete")
	errContestNoProblems  = errors.New("codingpractice: contest has no problems")
	errContestBadProblems = errors.New("codingpractice: contest problem not available")
	errContestHidden      = errors.New("codingpractice: contest problems not visible yet")
)

type ContestProblem struct {
	ID         string `json:"id"`
	Title      string `json:"title,omitempty"`
	Difficulty string `json:"difficulty,omitempty"`
	Points     int    `json:"points"`
	Position   int    `json:"position"`
}

type Contest struct {
	ID            string           `json:"id"`
	Title         string           `json:"title"`
	Description   string           `json:"description"`
	StartsAt      time.Time        `json:"starts_at"`
	EndsAt        time.Time        `json:"ends_at"`
	Scoring       string           `json:"scoring"`
	FreezeMinutes int              `json:"freeze_minutes"`
	LateJoin      bool             `json:"late_join"`
	Phase         string           `json:"phase"`
	Participants  int              `json:"participants"`
	Registered    bool             `json:"registered"`
	Organiser     bool             `json:"organiser"`
	Problems      []ContestProblem `json:"problems"`
}

type ContestInput struct {
	Title         string                `json:"title"`
	Description   string                `json:"description"`
	StartsAt      time.Time             `json:"starts_at"`
	EndsAt        time.Time             `json:"ends_at"`
	Scoring       string                `json:"scoring"`
	FreezeMinutes int                   `json:"freeze_minutes"`
	LateJoin      bool                  `json:"late_join"`
	Problems      []ContestProblemInput `json:"problems"`
}

type ContestProblemInput struct {
	ProblemID string `json:"problem_id"`
	Points    int    `json:"points"`
}

type ContestBoard struct {
	Frozen   bool             `json:"frozen"`
	Problems []ContestProblem `json:"problems"`
	Rows     []BoardRow       `json:"rows"`
	Me       *BoardRow        `json:"me,omitempty"`
	Total    int              `json:"total"`
}

type ProblemOption struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Difficulty  string `json:"difficulty"`
	CourseTitle string `json:"course_title"`
}

type contestRow struct {
	Contest
	published bool
	createdBy *string
}

func contestPhase(published bool, startsAt, endsAt, now time.Time) string {
	switch {
	case !published:
		return phaseDraft
	case now.Before(startsAt):
		return phaseUpcoming
	case now.Before(endsAt):
		return phaseRunning
	default:
		return phaseEnded
	}
}

func (s *service) loadContest(ctx context.Context, l learner, manager bool, id string) (contestRow, error) {
	if _, err := uuid.Parse(id); err != nil {
		return contestRow{}, errContestNotFound
	}
	var c contestRow
	err := s.pool.QueryRow(ctx,
		`SELECT c.id, c.title, c.description, c.starts_at, c.ends_at, c.scoring, c.freeze_minutes, c.late_join,
		        c.published_at IS NOT NULL, c.created_by,
		        (SELECT COUNT(*) FROM contest_participants p WHERE p.contest_id = c.id),
		        EXISTS (SELECT 1 FROM contest_participants p WHERE p.contest_id = c.id AND p.user_id = $3)
		   FROM contests c WHERE c.id = $1 AND c.org_id = $2`, id, l.orgID, l.userID,
	).Scan(&c.ID, &c.Title, &c.Description, &c.StartsAt, &c.EndsAt, &c.Scoring, &c.FreezeMinutes, &c.LateJoin,
		&c.published, &c.createdBy, &c.Participants, &c.Registered)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !c.published && !manager) {
		return contestRow{}, errContestNotFound
	}
	if err != nil {
		return contestRow{}, fmt.Errorf("codingpractice.loadContest: %w", err)
	}
	c.Phase = contestPhase(c.published, c.StartsAt, c.EndsAt, time.Now())
	c.Organiser = c.createdBy != nil && *c.createdBy == l.userID
	return c, nil
}

func (s *service) contestProblemList(ctx context.Context, contestID string, withTitles bool) ([]ContestProblem, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT cp.problem_id, p.title, p.difficulty, cp.points, cp.position
		   FROM contest_problems cp JOIN coding_problems p ON p.id = cp.problem_id
		  WHERE cp.contest_id = $1 ORDER BY cp.position, cp.problem_id`, contestID)
	if err != nil {
		return nil, fmt.Errorf("codingpractice.contestProblems: %w", err)
	}
	defer rows.Close()
	out := []ContestProblem{}
	for rows.Next() {
		var p ContestProblem
		if err := rows.Scan(&p.ID, &p.Title, &p.Difficulty, &p.Points, &p.Position); err != nil {
			return nil, fmt.Errorf("codingpractice.contestProblems: scan: %w", err)
		}
		if !withTitles {
			p.ID, p.Title, p.Difficulty = fmt.Sprintf("hidden-%d", p.Position), "", ""
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func problemsVisible(c contestRow, manager bool) bool {
	return manager || c.Phase == phaseEnded || (c.Phase == phaseRunning && c.Registered)
}

func (s *service) getContest(ctx context.Context, l learner, manager bool, id string) (Contest, error) {
	c, err := s.loadContest(ctx, l, manager, id)
	if err != nil {
		return Contest{}, err
	}
	if c.Problems, err = s.contestProblemList(ctx, c.ID, problemsVisible(c, manager)); err != nil {
		return Contest{}, err
	}
	return c.Contest, nil
}

func (s *service) listContests(ctx context.Context, l learner, manager bool, p pagination.Params) (pagination.Page[Contest], error) {
	rows, err := s.pool.Query(ctx,
		`SELECT c.id, c.title, c.description, c.starts_at, c.ends_at, c.scoring, c.freeze_minutes, c.late_join,
		        c.published_at IS NOT NULL, c.created_by = $2,
		        (SELECT COUNT(*) FROM contest_participants x WHERE x.contest_id = c.id),
		        EXISTS (SELECT 1 FROM contest_participants x WHERE x.contest_id = c.id AND x.user_id = $2)
		   FROM contests c
		  WHERE c.org_id = $1 AND (c.published_at IS NOT NULL OR $3)
		    AND ($4::timestamptz IS NULL OR (c.starts_at, c.id) < ($4, $5::uuid))
		  ORDER BY c.starts_at DESC, c.id DESC LIMIT $6`,
		l.orgID, l.userID, manager, p.After, nullUUID(p.AfterID), p.Fetch())
	if err != nil {
		return pagination.Page[Contest]{}, fmt.Errorf("codingpractice.listContests: %w", err)
	}
	defer rows.Close()
	now := time.Now()
	out := []Contest{}
	for rows.Next() {
		var c Contest
		var published bool
		var organiser *bool
		if err := rows.Scan(&c.ID, &c.Title, &c.Description, &c.StartsAt, &c.EndsAt, &c.Scoring, &c.FreezeMinutes, &c.LateJoin,
			&published, &organiser, &c.Participants, &c.Registered); err != nil {
			return pagination.Page[Contest]{}, fmt.Errorf("codingpractice.listContests: scan: %w", err)
		}
		c.Phase = contestPhase(published, c.StartsAt, c.EndsAt, now)
		c.Organiser = organiser != nil && *organiser
		c.Problems = []ContestProblem{}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return pagination.Page[Contest]{}, fmt.Errorf("codingpractice.listContests: rows: %w", err)
	}
	return pagination.NewPage(out, p, func(c Contest) (time.Time, string) { return c.StartsAt, c.ID }), nil
}

func nullUUID(id string) *string {
	if id == "" {
		return nil
	}
	return &id
}

func (s *service) saveContestProblems(ctx context.Context, tx pgx.Tx, orgID, contestID string, problems []ContestProblemInput) error {
	ids := make([]string, len(problems))
	points := make([]int32, len(problems))
	for i, p := range problems {
		ids[i], points[i] = p.ProblemID, int32(p.Points)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM contest_problems WHERE contest_id = $1`, contestID); err != nil {
		return fmt.Errorf("codingpractice.saveContestProblems: clear: %w", err)
	}
	tag, err := tx.Exec(ctx,
		`INSERT INTO contest_problems (contest_id, problem_id, position, points)
		 SELECT $1, x.id, x.ord - 1, x.points
		   FROM unnest($2::uuid[], $3::int[]) WITH ORDINALITY AS x(id, points, ord)
		   JOIN coding_problems p ON p.id = x.id AND p.retired_at IS NULL
		   JOIN course_modules m ON m.id = p.module_id
		   JOIN courses c ON c.id = m.course_id AND c.org_id = $4`,
		contestID, ids, points, orgID)
	if err != nil {
		return fmt.Errorf("codingpractice.saveContestProblems: %w", err)
	}
	if int(tag.RowsAffected()) != len(problems) {
		return errContestBadProblems
	}
	return nil
}

func (s *service) createContest(ctx context.Context, l learner, in ContestInput) (Contest, error) {
	var id string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx,
			`INSERT INTO contests (org_id, title, description, starts_at, ends_at, scoring, freeze_minutes, late_join, created_by)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
			l.orgID, in.Title, in.Description, in.StartsAt, in.EndsAt, in.Scoring, in.FreezeMinutes, in.LateJoin, l.userID,
		).Scan(&id); err != nil {
			return fmt.Errorf("codingpractice.createContest: %w", err)
		}
		return s.saveContestProblems(ctx, tx, l.orgID, id, in.Problems)
	})
	if err != nil {
		return Contest{}, err
	}
	return s.getContest(ctx, l, true, id)
}

func (s *service) updateContest(ctx context.Context, l learner, id string, in ContestInput) (Contest, error) {
	if _, err := uuid.Parse(id); err != nil {
		return Contest{}, errContestNotFound
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var startsAt time.Time
		var published bool
		err := tx.QueryRow(ctx,
			`SELECT starts_at, published_at IS NOT NULL FROM contests WHERE id = $1 AND org_id = $2 FOR UPDATE`, id, l.orgID,
		).Scan(&startsAt, &published)
		if errors.Is(err, pgx.ErrNoRows) {
			return errContestNotFound
		}
		if err != nil {
			return fmt.Errorf("codingpractice.updateContest: lock: %w", err)
		}
		if published && !time.Now().Before(startsAt) {
			return errContestStarted
		}
		if published && !time.Now().Before(in.StartsAt) {
			return errContestStarted
		}
		if _, err := tx.Exec(ctx,
			`UPDATE contests SET title = $3, description = $4, starts_at = $5, ends_at = $6, scoring = $7,
			        freeze_minutes = $8, late_join = $9, updated_at = now()
			  WHERE id = $1 AND org_id = $2`,
			id, l.orgID, in.Title, in.Description, in.StartsAt, in.EndsAt, in.Scoring, in.FreezeMinutes, in.LateJoin); err != nil {
			return fmt.Errorf("codingpractice.updateContest: %w", err)
		}
		return s.saveContestProblems(ctx, tx, l.orgID, id, in.Problems)
	})
	if err != nil {
		return Contest{}, err
	}
	return s.getContest(ctx, l, true, id)
}

func (s *service) publishContest(ctx context.Context, l learner, id string) (Contest, error) {
	c, err := s.loadContest(ctx, l, true, id)
	if err != nil {
		return Contest{}, err
	}
	if c.published {
		return c.Contest, nil
	}
	if !time.Now().Before(c.StartsAt) {
		return Contest{}, errContestStarted
	}
	tag, err := s.pool.Exec(ctx,
		`UPDATE contests SET published_at = now(), updated_at = now()
		  WHERE id = $1 AND org_id = $2 AND published_at IS NULL AND starts_at > now()
		    AND EXISTS (SELECT 1 FROM contest_problems WHERE contest_id = $1)`, id, l.orgID)
	if err != nil {
		return Contest{}, fmt.Errorf("codingpractice.publishContest: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return Contest{}, errContestNoProblems
	}
	return s.getContest(ctx, l, true, id)
}

func (s *service) deleteContest(ctx context.Context, l learner, id string) error {
	c, err := s.loadContest(ctx, l, true, id)
	if err != nil {
		return err
	}
	if c.Phase == phaseRunning || c.Phase == phaseEnded {
		return errContestStarted
	}
	if _, err := s.pool.Exec(ctx,
		`DELETE FROM contests WHERE id = $1 AND org_id = $2 AND (published_at IS NULL OR starts_at > now())`, id, l.orgID); err != nil {
		return fmt.Errorf("codingpractice.deleteContest: %w", err)
	}
	return nil
}

func (s *service) registerContest(ctx context.Context, l learner, id string) (Contest, error) {
	c, err := s.loadContest(ctx, l, false, id)
	if err != nil {
		return Contest{}, err
	}
	if c.Organiser {
		return Contest{}, errContestOrganiser
	}
	if !(c.Phase == phaseUpcoming || (c.Phase == phaseRunning && c.LateJoin)) {
		return Contest{}, errContestClosed
	}
	if _, err := s.pool.Exec(ctx,
		`INSERT INTO contest_participants (contest_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, c.ID, l.userID); err != nil {
		return Contest{}, fmt.Errorf("codingpractice.registerContest: %w", err)
	}
	return s.getContest(ctx, l, false, id)
}

func (s *service) contestProblems(ctx context.Context, l learner, manager bool, id string) ([]Problem, error) {
	c, err := s.loadContest(ctx, l, manager, id)
	if err != nil {
		return nil, err
	}
	if !problemsVisible(c, manager) {
		return nil, errContestHidden
	}
	rows, err := s.pool.Query(ctx,
		`SELECT p.id, p.title, p.difficulty, p.content,
		        EXISTS (SELECT 1 FROM contest_submissions a
		                 WHERE a.contest_id = $1 AND a.problem_id = p.id AND a.user_id = $2 AND a.status = $3),
		        last.language, last.source_code
		   FROM contest_problems cp
		   JOIN coding_problems p ON p.id = cp.problem_id
		   LEFT JOIN LATERAL (SELECT language, source_code FROM contest_submissions
		                       WHERE contest_id = $1 AND problem_id = p.id AND user_id = $2
		                       ORDER BY created_at DESC LIMIT 1) last ON true
		  WHERE cp.contest_id = $1
		  ORDER BY cp.position, p.id`, c.ID, l.userID, statusAccepted)
	if err != nil {
		return nil, fmt.Errorf("codingpractice.contestProblems: %w", err)
	}
	defer rows.Close()
	out := []Problem{}
	for rows.Next() {
		var p Problem
		var raw []byte
		var language, code *string
		if err := rows.Scan(&p.ID, &p.Title, &p.Difficulty, &raw, &p.Solved, &language, &code); err != nil {
			return nil, fmt.Errorf("codingpractice.contestProblems: scan: %w", err)
		}
		var content assessment.CodingContent
		if err := json.Unmarshal(raw, &content); err != nil {
			return nil, fmt.Errorf("codingpractice.contestProblems: decode %s: %w", p.ID, err)
		}
		p.Content = assessment.StudentCodingView(content)
		if language != nil && code != nil {
			p.LastSubmission = &LastSubmission{Language: *language, Code: *code}
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *service) contestProblem(ctx context.Context, l learner, contestID, problemID string) (contestRow, assessment.CodingContent, error) {
	var content assessment.CodingContent
	c, err := s.loadContest(ctx, l, false, contestID)
	if err != nil {
		return c, content, err
	}
	if c.Phase != phaseRunning {
		return c, content, errContestNotRunning
	}
	if !c.Registered {
		return c, content, errContestNotEntered
	}
	if _, err := uuid.Parse(problemID); err != nil {
		return c, content, errProblemNotFound
	}
	var raw []byte
	err = s.pool.QueryRow(ctx,
		`SELECT p.content FROM contest_problems cp JOIN coding_problems p ON p.id = cp.problem_id
		  WHERE cp.contest_id = $1 AND cp.problem_id = $2`, c.ID, problemID).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, content, errProblemNotFound
	}
	if err != nil {
		return c, content, fmt.Errorf("codingpractice.contestProblem: %w", err)
	}
	if err := json.Unmarshal(raw, &content); err != nil {
		return c, content, fmt.Errorf("codingpractice.contestProblem: decode: %w", err)
	}
	return c, content, nil
}

func (s *service) contestRun(ctx context.Context, l learner, contestID, problemID, language, code string) (assessment.RunResult, error) {
	_, content, err := s.contestProblem(ctx, l, contestID, problemID)
	if err != nil {
		return assessment.RunResult{}, err
	}
	if !slices.Contains(content.Languages, language) {
		return assessment.RunResult{}, errBadLanguage
	}
	return s.cachedRun(ctx, l, language, code, content.SampleOnly())
}

func (s *service) contestSubmit(ctx context.Context, l learner, contestID, problemID, language, code string) (SubmitResult, error) {
	submittedAt := time.Now()
	c, content, err := s.contestProblem(ctx, l, contestID, problemID)
	if err != nil {
		return SubmitResult{}, err
	}
	if !slices.Contains(content.Languages, language) {
		return SubmitResult{}, errBadLanguage
	}
	result, err := s.execute(ctx, language, code, content)
	if err != nil {
		return SubmitResult{}, err
	}
	verdict := verdictOf(result)
	redactHidden(&result)
	out := SubmitResult{Result: result, Verdict: verdict}
	sub := codesim.Submission{OrgID: l.orgID, QuestionID: problemID, UserID: l.userID, Source: codesim.SourceContest, Language: language, Code: code}
	if err := s.saveSubmission(ctx, verdict, sub, func(tx pgx.Tx) (string, error) {
		var id string
		err := tx.QueryRow(ctx,
			`WITH saved AS (
			   INSERT INTO contest_submissions
			     (contest_id, user_id, problem_id, language, source_code, status, tests_passed, tests_total, runtime_ms, created_at)
			   VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id, status)
			 SELECT saved.id, saved.status = $11
			     OR EXISTS (SELECT 1 FROM contest_submissions
			                 WHERE contest_id = $1 AND user_id = $2 AND problem_id = $3 AND status = $11)
			   FROM saved`,
			c.ID, l.userID, problemID, language, code, verdict, result.TestsPassed, result.TestsTotal, result.RuntimeMs, submittedAt, statusAccepted,
		).Scan(&id, &out.Solved)
		return id, err
	}); err != nil {
		return SubmitResult{}, fmt.Errorf("codingpractice.contestSubmit: save: %w", err)
	}
	return out, nil
}

func (s *service) contestHistory(ctx context.Context, l learner, contestID, problemID string) ([]Submission, error) {
	if _, err := uuid.Parse(problemID); err != nil {
		return nil, errProblemNotFound
	}
	c, err := s.loadContest(ctx, l, false, contestID)
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx,
		`SELECT id, language, source_code, status, tests_passed, tests_total, runtime_ms, created_at
		   FROM contest_submissions
		  WHERE contest_id = $1 AND problem_id = $2 AND user_id = $3
		  ORDER BY created_at DESC LIMIT $4`, c.ID, problemID, l.userID, historyLimit)
	if err != nil {
		return nil, fmt.Errorf("codingpractice.contestHistory: %w", err)
	}
	defer rows.Close()
	out := []Submission{}
	for rows.Next() {
		var v Submission
		if err := rows.Scan(&v.ID, &v.Language, &v.Code, &v.Status, &v.TestsPassed, &v.TestsTotal, &v.RuntimeMs, &v.CreatedAt); err != nil {
			return nil, fmt.Errorf("codingpractice.contestHistory: scan: %w", err)
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func boardCutoff(c contestRow, manager bool, now time.Time) (time.Time, bool) {
	freezeAt := c.EndsAt.Add(-time.Duration(c.FreezeMinutes) * time.Minute)
	if c.FreezeMinutes > 0 && !manager && c.Phase == phaseRunning && !now.Before(freezeAt) {
		return freezeAt, true
	}
	return c.EndsAt, false
}

func (s *service) computeBoard(ctx context.Context, c contestRow, cutoff time.Time) ([]ContestProblem, []BoardRow, error) {
	problems, err := s.contestProblemList(ctx, c.ID, true)
	if err != nil {
		return nil, nil, err
	}
	ids := make([]string, len(problems))
	points := make(map[string]int, len(problems))
	for i, p := range problems {
		ids[i], points[p.ID] = p.ID, p.Points
	}
	userRows, err := s.pool.Query(ctx,
		`SELECT p.user_id, COALESCE(NULLIF(u.name, ''), 'Learner')
		   FROM contest_participants p JOIN users u ON u.id = p.user_id WHERE p.contest_id = $1`, c.ID)
	if err != nil {
		return nil, nil, fmt.Errorf("codingpractice.board: users: %w", err)
	}
	users, err := pgx.CollectRows(userRows, func(r pgx.CollectableRow) (boardUser, error) {
		var u boardUser
		return u, r.Scan(&u.id, &u.name)
	})
	if err != nil {
		return nil, nil, fmt.Errorf("codingpractice.board: users: %w", err)
	}
	attemptRows, err := s.pool.Query(ctx,
		`SELECT user_id, problem_id, status, created_at FROM contest_submissions
		  WHERE contest_id = $1 AND created_at >= $2 AND created_at < $3`, c.ID, c.StartsAt, cutoff)
	if err != nil {
		return nil, nil, fmt.Errorf("codingpractice.board: attempts: %w", err)
	}
	attempts, err := pgx.CollectRows(attemptRows, func(r pgx.CollectableRow) (boardAttempt, error) {
		var a boardAttempt
		return a, r.Scan(&a.userID, &a.problemID, &a.status, &a.at)
	})
	if err != nil {
		return nil, nil, fmt.Errorf("codingpractice.board: attempts: %w", err)
	}
	return problems, buildBoard(c.StartsAt, c.Scoring, ids, points, users, attempts), nil
}

func (s *service) contestBoard(ctx context.Context, l learner, manager bool, id string) (ContestBoard, error) {
	c, err := s.loadContest(ctx, l, manager, id)
	if err != nil {
		return ContestBoard{}, err
	}
	cutoff, frozen := boardCutoff(c, manager, time.Now())
	problems, rows, err := s.computeBoard(ctx, c, cutoff)
	if err != nil {
		return ContestBoard{}, err
	}
	if !problemsVisible(c, manager) {
		hidden, err := s.contestProblemList(ctx, c.ID, false)
		if err != nil {
			return ContestBoard{}, err
		}
		problems = hidden
		for i := range rows {
			for j := range rows[i].Cells {
				rows[i].Cells[j].ProblemID = hidden[j].ID
			}
		}
	}
	board := ContestBoard{Frozen: frozen, Problems: problems, Total: len(rows), Rows: rows[:min(len(rows), boardTop)]}
	if i := slices.IndexFunc(rows, func(r BoardRow) bool { return r.UserID == l.userID }); i >= boardTop {
		board.Me = &rows[i]
	}
	return board, nil
}

func (s *service) problemOptions(ctx context.Context, l learner, query string) ([]ProblemOption, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT p.id, p.title, p.difficulty, c.title
		   FROM coding_problems p
		   JOIN course_modules m ON m.id = p.module_id
		   JOIN courses c ON c.id = m.course_id AND c.org_id = $1
		  WHERE p.retired_at IS NULL AND ($2 = '' OR p.title ILIKE '%' || $2 || '%' OR c.title ILIKE '%' || $2 || '%')
		  ORDER BY c.title, p.title, p.id LIMIT $3`, l.orgID, query, listLimit)
	if err != nil {
		return nil, fmt.Errorf("codingpractice.problemOptions: %w", err)
	}
	opts, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (ProblemOption, error) {
		var o ProblemOption
		return o, r.Scan(&o.ID, &o.Title, &o.Difficulty, &o.CourseTitle)
	})
	if err != nil {
		return nil, fmt.Errorf("codingpractice.problemOptions: %w", err)
	}
	if opts == nil {
		opts = []ProblemOption{}
	}
	return opts, nil
}
