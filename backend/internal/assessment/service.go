package assessment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/rand"
	"strings"
	"sync"
	"time"

	"github.com/mindforge/backend/internal/codesim"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/srs"
)

type Service struct {
	repo        *Repo
	exec        CodeExecutor
	sandboxExec CodeExecutor
	cfg         *config.Config
}

func NewService(repo *Repo, exec, sandboxExec CodeExecutor, cfg *config.Config) *Service {
	return &Service{repo: repo, exec: exec, sandboxExec: sandboxExec, cfg: cfg}
}

func (s *Service) executorFor(c CodingContent) CodeExecutor {
	if c.Runtime == RuntimeSandbox {
		return s.sandboxExec
	}
	return s.exec
}

var (
	ErrNotAssigned         = errors.New("assessment: not assigned to you")
	ErrNotOpen             = errors.New("assessment: not open for attempts")
	ErrNoAttemptsLeft      = errors.New("assessment: no attempts remaining")
	ErrAttemptClosed       = errors.New("assessment: attempt already submitted")
	ErrAttemptExpired      = errors.New("assessment: attempt time has expired")
	ErrNotAttemptOwner     = errors.New("assessment: attempt belongs to another user")
	ErrNoQuestions         = errors.New("assessment: assessment has no questions")
	ErrInvalidStatus       = errors.New("assessment: invalid status transition")
	ErrNotCodingQuestion   = errors.New("assessment: question is not a coding question")
	ErrExecutorUnavailable = errors.New("assessment: code execution is not available right now")
	ErrSessionSuperseded   = errors.New("assessment: this session has been superseded by another device")
)

func checkSession(att Attempt, sessionToken string) error {
	if att.ActiveSessionToken == nil || !sessionTokenMatches(*att.ActiveSessionToken, sessionToken) {
		return ErrSessionSuperseded
	}
	return nil
}

func (s *Service) SetStatus(ctx context.Context, orgID, assessmentID, status string) (Assessment, error) {
	switch status {
	case StatusPublished:
		return s.Publish(ctx, orgID, assessmentID)
	case StatusDraft, StatusActive, StatusCompleted, StatusArchived:
		if err := s.repo.SetStatus(ctx, orgID, assessmentID, status, false); err != nil {
			return Assessment{}, fmt.Errorf("assessment.SetStatus: %w", err)
		}
		return s.repo.GetAssessment(ctx, orgID, assessmentID)
	default:
		return Assessment{}, ErrInvalidStatus
	}
}

func (s *Service) Publish(ctx context.Context, orgID, assessmentID string) (Assessment, error) {
	a, err := s.repo.GetAssessment(ctx, orgID, assessmentID)
	if err != nil {
		return Assessment{}, fmt.Errorf("assessment.Publish: %w", err)
	}
	if a.QuestionCount == 0 {
		return Assessment{}, ErrNoQuestions
	}

	target := StatusPublished
	if a.StartsAt != nil && a.StartsAt.After(time.Now()) {
		target = StatusScheduled
	}
	if err := s.repo.SetStatus(ctx, orgID, assessmentID, target, true); err != nil {
		return Assessment{}, fmt.Errorf("assessment.Publish: %w", err)
	}
	a.Status = target
	return a, nil
}

func (s *Service) StartAttempt(ctx context.Context, orgID, userID, assessmentID string) (AttemptView, error) {
	a, err := s.repo.GetAssessment(ctx, orgID, assessmentID)
	if err != nil {
		return AttemptView{}, fmt.Errorf("assessment.StartAttempt: %w", err)
	}

	assigned, err := s.repo.IsUserAssigned(ctx, assessmentID, userID)
	if err != nil {
		return AttemptView{}, fmt.Errorf("assessment.StartAttempt: %w", err)
	}
	if !assigned {
		return AttemptView{}, ErrNotAssigned
	}
	if err := assertOpen(a); err != nil {
		return AttemptView{}, fmt.Errorf("assessment.StartAttempt: %w", err)
	}

	if activeID, ok, err := s.repo.FindActiveAttempt(ctx, assessmentID, userID); err != nil {
		return AttemptView{}, fmt.Errorf("assessment.StartAttempt: %w", err)
	} else if ok {
		activeAtt, err := s.repo.GetAttempt(ctx, activeID)
		if err != nil {
			return AttemptView{}, fmt.Errorf("assessment.StartAttempt: %w", err)
		}
		view, err := s.resumeView(ctx, activeAtt, a)
		if err != nil {
			return AttemptView{}, fmt.Errorf("assessment.StartAttempt: %w", err)
		}
		return view, nil
	}

	used, err := s.repo.CountFinalAttempts(ctx, assessmentID, userID)
	if err != nil {
		return AttemptView{}, fmt.Errorf("assessment.StartAttempt: %w", err)
	}
	if used >= a.MaxAttempts {
		return AttemptView{}, ErrNoAttemptsLeft
	}

	questions, err := s.repo.ListAssessmentQuestions(ctx, assessmentID, AssessmentQuestionFilter{})
	if err != nil {
		return AttemptView{}, fmt.Errorf("assessment.StartAttempt: %w", err)
	}
	if len(questions) == 0 {
		return AttemptView{}, ErrNoQuestions
	}

	if a.ShuffleQuestions {
		rand.Shuffle(len(questions), func(i, j int) { questions[i], questions[j] = questions[j], questions[i] })
	}

	order := make([]string, len(questions))
	for i, q := range questions {
		order[i] = q.ID
	}
	snapshot, err := json.Marshal(map[string]any{"order": order})
	if err != nil {
		return AttemptView{}, fmt.Errorf("assessment: marshal snapshot: %w", err)
	}

	now := time.Now()
	expires := now.Add(time.Duration(a.DurationMinutes) * time.Minute)
	att := Attempt{
		AssessmentID:  assessmentID,
		UserID:        userID,
		OrgID:         orgID,
		AttemptNumber: used + 1,
		StartedAt:     &now,
		ExpiresAt:     &expires,
		Snapshot:      snapshot,
	}
	att, err = s.repo.CreateAttempt(ctx, att, questions)
	if err != nil {
		return AttemptView{}, fmt.Errorf("assessment.StartAttempt: %w", err)
	}
	token, err := s.repo.RotateSessionToken(ctx, att.ID)
	if err != nil {
		return AttemptView{}, fmt.Errorf("assessment.StartAttempt: %w", err)
	}
	att.ActiveSessionToken = &token

	views, err := buildStudentViews(questions, order, optionSeed(a, att.ID), att.ID)
	if err != nil {
		return AttemptView{}, fmt.Errorf("assessment.StartAttempt: %w", err)
	}
	return AttemptView{Attempt: att, Questions: views, Answers: []SavedAnswer{}, Assessment: a}, nil
}

func (s *Service) ResumeAttempt(ctx context.Context, orgID, userID, attemptID string) (AttemptView, error) {
	att, err := s.repo.GetAttempt(ctx, attemptID)
	if err != nil {
		return AttemptView{}, fmt.Errorf("assessment.ResumeAttempt: %w", err)
	}
	if att.UserID != userID {
		return AttemptView{}, ErrNotAttemptOwner
	}
	a, err := s.repo.GetAssessment(ctx, orgID, att.AssessmentID)
	if err != nil {
		return AttemptView{}, fmt.Errorf("assessment.ResumeAttempt: %w", err)
	}

	view, err := s.resumeView(ctx, att, a)
	if err != nil {
		return AttemptView{}, fmt.Errorf("assessment.ResumeAttempt: %w", err)
	}
	return view, nil
}

func (s *Service) resumeView(ctx context.Context, att Attempt, a Assessment) (AttemptView, error) {
	views, err := s.attemptState(ctx, att, a)
	if err != nil {
		return AttemptView{}, err
	}
	saved, err := s.repo.ListSavedAnswers(ctx, att.ID)
	if err != nil {
		return AttemptView{}, err
	}
	token, err := s.repo.RotateSessionToken(ctx, att.ID)
	if err != nil {
		return AttemptView{}, err
	}
	att.ActiveSessionToken = &token
	return AttemptView{Attempt: att, Questions: views, Answers: saved, Assessment: a, Resumed: true}, nil
}

func (s *Service) attemptState(ctx context.Context, att Attempt, a Assessment) ([]StudentQuestion, error) {
	questions, err := s.repo.ListAttemptQuestions(ctx, att.ID)
	if err != nil {
		return nil, fmt.Errorf("assessment.attemptState: %w", err)
	}

	var snap struct {
		Order []string `json:"order"`
	}
	if len(att.Snapshot) > 0 {
		_ = json.Unmarshal(att.Snapshot, &snap)
	}
	order := snap.Order
	if len(order) == 0 {
		order = make([]string, len(questions))
		for i, q := range questions {
			order[i] = q.ID
		}
	}

	return buildStudentViews(questions, order, optionSeed(a, att.ID), att.ID)
}

func (s *Service) SaveAnswer(ctx context.Context, userID, attemptID, sessionToken, assessmentQuestionID string, answer json.RawMessage, transcript *string, timeSpent int) error {
	att, err := s.repo.GetAttempt(ctx, attemptID)
	if err != nil {
		return fmt.Errorf("assessment.SaveAnswer: %w", err)
	}
	if att.UserID != userID {
		return ErrNotAttemptOwner
	}
	if err := checkSession(att, sessionToken); err != nil {
		return fmt.Errorf("assessment.SaveAnswer: %w", err)
	}
	if att.Status != AttemptInProgress {
		return ErrAttemptClosed
	}
	if att.ExpiresAt != nil && time.Now().After(*att.ExpiresAt) {
		return ErrAttemptExpired
	}
	return s.repo.SaveAnswer(ctx, attemptID, assessmentQuestionID, answer, transcript, timeSpent)
}

func (s *Service) SaveMarks(ctx context.Context, userID, attemptID, sessionToken string, marks map[string]bool) error {
	att, err := s.repo.GetAttempt(ctx, attemptID)
	if err != nil {
		return fmt.Errorf("assessment.SaveMarks: %w", err)
	}
	if att.UserID != userID {
		return ErrNotAttemptOwner
	}
	if err := checkSession(att, sessionToken); err != nil {
		return fmt.Errorf("assessment.SaveMarks: %w", err)
	}
	if att.Status != AttemptInProgress {
		return ErrAttemptClosed
	}
	return s.repo.SaveMarks(ctx, attemptID, marks)
}

func (s *Service) RunSample(ctx context.Context, userID, attemptID, sessionToken, assessmentQuestionID, language, code string) (RunResult, error) {
	att, err := s.repo.GetAttempt(ctx, attemptID)
	if err != nil {
		return RunResult{}, fmt.Errorf("assessment.RunSample: %w", err)
	}
	if att.UserID != userID {
		return RunResult{}, ErrNotAttemptOwner
	}
	if err := checkSession(att, sessionToken); err != nil {
		return RunResult{}, fmt.Errorf("assessment.RunSample: %w", err)
	}
	if att.Status != AttemptInProgress {
		return RunResult{}, ErrAttemptClosed
	}
	if att.ExpiresAt != nil && time.Now().After(*att.ExpiresAt) {
		return RunResult{}, ErrAttemptExpired
	}

	aqc, err := s.repo.GetAttemptQuestionContent(ctx, attemptID, assessmentQuestionID)
	if err != nil {
		return RunResult{}, fmt.Errorf("assessment.RunSample: %w", err)
	}
	if aqc.Type != QuestionTypeCoding {
		return RunResult{}, ErrNotCodingQuestion
	}

	var c CodingContent
	if err := json.Unmarshal(aqc.Content, &c); err != nil {
		return RunResult{}, fmt.Errorf("assessment: decode coding content: %w", err)
	}

	exec := s.executorFor(c)
	if !exec.Available() {
		return RunResult{}, ErrExecutorUnavailable
	}

	sampleOnly := c.SampleOnly()
	if len(sampleOnly.TestCases) == 0 {
		return RunResult{}, fmt.Errorf("assessment: question has no sample test cases to run against")
	}

	runCtx, cancel := RunDeadline(ctx, s.cfg.Judge0Timeout)
	defer cancel()
	return exec.Run(runCtx, language, code, sampleOnly)
}

func (s *Service) SubmitPublicAttempt(ctx context.Context, token string, answersRaw json.RawMessage, questions []AssessmentQuestion, passPercent float64) (PublicAttempt, error) {
	att, err := s.repo.GetPublicAttemptByToken(ctx, token)
	if err != nil {
		return PublicAttempt{}, fmt.Errorf("assessment.SubmitPublicAttempt: %w", err)
	}
	if att.Status == "submitted" {
		return att, nil
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(answersRaw, &raw); err != nil {
		raw = map[string]json.RawMessage{}
	}

	codingPoints := make([]float64, len(questions))
	var wg sync.WaitGroup
	for i, q := range questions {
		if q.Type != QuestionTypeCoding {
			continue
		}
		wg.Add(1)
		go func(i int, q AssessmentQuestion) {
			defer wg.Done()
			runCtx, cancel := RunDeadline(ctx, s.cfg.Judge0Timeout)
			defer cancel()
			_, _, pts, _, _, _, gradeErr := gradeCoding(runCtx, s.executorFor, q.Content, raw[q.ID], q.Points)
			if gradeErr == nil {
				codingPoints[i] = pts
			}
		}(i, q)
	}
	wg.Wait()

	var totalScore, maxScore float64
	for i, q := range questions {
		maxScore += q.Points
		switch q.Type {
		case QuestionTypeMCQ, QuestionTypeFillBlank, QuestionTypeCodeOrder:
			_, pts, gradeErr := gradeObjective(q.Type, q.Content, raw[q.ID], q.Points)
			if gradeErr == nil {
				totalScore += pts
			}
		case QuestionTypeCoding:
			totalScore += codingPoints[i]
		}
	}

	var pct float64
	if maxScore > 0 {
		pct = (totalScore / maxScore) * 100
	}
	passed := pct >= passPercent
	durationSec := int(time.Since(att.StartedAt).Seconds())

	return s.repo.FinalizePublicAttempt(ctx, token, answersRaw, totalScore, maxScore, pct, passed, durationSec)
}

func (s *Service) Submit(ctx context.Context, orgID, userID, attemptID, sessionToken string) (Attempt, bool, error) {
	att, err := s.repo.GetAttempt(ctx, attemptID)
	if err != nil {
		return Attempt{}, false, fmt.Errorf("assessment.Submit: %w", err)
	}
	if att.UserID != userID {
		return Attempt{}, false, ErrNotAttemptOwner
	}
	if err := checkSession(att, sessionToken); err != nil {
		return Attempt{}, false, fmt.Errorf("assessment.Submit: %w", err)
	}
	return s.finalizeSubmit(ctx, orgID, userID, attemptID, false)
}

func (s *Service) finalizeSubmit(ctx context.Context, orgID, userID, attemptID string, autoSubmitted bool) (Attempt, bool, error) {
	att, err := s.repo.GetAttempt(ctx, attemptID)
	if err != nil {
		return Attempt{}, false, fmt.Errorf("assessment.finalizeSubmit: %w", err)
	}
	if att.UserID != userID {
		return Attempt{}, false, ErrNotAttemptOwner
	}
	if att.Status != AttemptInProgress && att.Status != AttemptCreated {
		return Attempt{}, false, ErrAttemptClosed
	}

	a, err := s.repo.GetAssessment(ctx, orgID, att.AssessmentID)
	if err != nil {
		return Attempt{}, false, fmt.Errorf("assessment.finalizeSubmit: %w", err)
	}

	answers, err := s.repo.ListAnswersForGrading(ctx, attemptID)
	if err != nil {
		return Attempt{}, false, fmt.Errorf("assessment.finalizeSubmit: %w", err)
	}

	var score, maxScore float64
	pendingManual := false
	hasSubjective := false
	graded := make([]GradedAnswer, 0, len(answers))

	for _, ans := range answers {
		maxScore += ans.MaxPoints
		switch ans.Type {
		case QuestionTypeMCQ, QuestionTypeFillBlank, QuestionTypeCodeOrder:
			correct, pts, gErr := gradeObjective(ans.Type, ans.Content, ans.Answer, ans.MaxPoints)
			if gErr != nil {
				return Attempt{}, false, gErr
			}
			score += pts
			graded = append(graded, GradedAnswer{AnswerID: ans.ID, IsCorrect: correct, PointsAwarded: pts})

		case QuestionTypeCoding:
			runCtx, cancel := RunDeadline(ctx, s.cfg.Judge0Timeout)
			done, correct, pts, run, lang, src, gErr := gradeCoding(runCtx, s.executorFor, ans.Content, ans.Answer, ans.MaxPoints)
			cancel()
			if gErr != nil {
				return Attempt{}, false, gErr
			}
			if src != "" {
				var similar *codesim.Submission
				if done && correct {
					similar = &codesim.Submission{OrgID: orgID, QuestionID: ans.QuestionID, UserID: userID, Source: codesim.SourceAssessment, Language: lang, Code: src}
				}
				if recErr := s.repo.RecordCodingSubmission(ctx, ans.ID, lang, src, run, similar, s.cfg.SimilarityThreshold); recErr != nil {
					return Attempt{}, false, recErr
				}
			}
			if !done {
				pendingManual = true
				continue
			}
			score += pts
			graded = append(graded, GradedAnswer{AnswerID: ans.ID, IsCorrect: correct, PointsAwarded: pts})

		case QuestionTypeSubjective:

			transcript := ""
			if ans.Transcript != nil {
				transcript = strings.TrimSpace(*ans.Transcript)
			}
			if transcript == "" {
				graded = append(graded, GradedAnswer{AnswerID: ans.ID, IsCorrect: false, PointsAwarded: 0})
			} else {
				hasSubjective = true
			}
		}
	}

	percentage := 0.0
	if maxScore > 0 {
		percentage = score / maxScore * 100
	}
	passed := percentage >= a.PassPercentage

	status := AttemptEvaluated
	if hasSubjective {
		status = AttemptSubmitted
	} else if pendingManual {
		status = AttemptSubmitted
	}

	tally, err := s.repo.TallyEvents(ctx, attemptID)
	if err != nil {
		return Attempt{}, false, fmt.Errorf("assessment.finalizeSubmit: %w", err)
	}
	summary, err := json.Marshal(map[string]any{
		"events":         tally,
		"auto_submitted": autoSubmitted,
	})
	if err != nil {
		return Attempt{}, false, fmt.Errorf("assessment: marshal proctoring summary: %w", err)
	}

	duration := att.DurationSeconds
	if att.StartedAt != nil {
		duration = int(time.Since(*att.StartedAt).Seconds())
	}

	if err := s.repo.FinalizeAttempt(ctx, attemptID, status, score, maxScore, percentage,
		passed, autoSubmitted, duration, summary, graded); err != nil {
		return Attempt{}, false, err
	}

	s.maybeCreateSRSCards(ctx, userID, answers, graded)

	final, err := s.repo.GetAttempt(ctx, attemptID)
	return final, hasSubjective, err
}

func (s *Service) maybeCreateSRSCards(ctx context.Context, userID string, answers []AnswerRow, graded []GradedAnswer) {
	gradedByID := make(map[string]GradedAnswer, len(graded))
	for _, g := range graded {
		gradedByID[g.AnswerID] = g
	}

	for _, ans := range answers {
		g, wasGraded := gradedByID[ans.ID]
		if !wasGraded || g.IsCorrect {
			continue
		}

		if !isObjective(ans.Type) && ans.Type != QuestionTypeCoding {
			continue
		}

		front := ans.Title
		back := srsBack(ans)
		qid := ans.QuestionID

		if err := srs.MaybeCreateCard(ctx, s.repo.pool, userID, srs.CreateCardRequest{
			QuestionID: &qid,
			Front:      front,
			Back:       back,
			SourceType: "assessment",
		}); err != nil {
			slog.Error("srs: create card after wrong answer", "question_id", qid, "user_id", userID, "error", err)
		}
	}
}

func srsBack(ans AnswerRow) string {
	switch ans.Type {
	case QuestionTypeMCQ:
		var c MCQContent
		if err := json.Unmarshal(ans.Content, &c); err == nil && c.Explanation != "" {
			return c.Explanation
		}

		var correct []string
		for _, o := range c.Options {
			if o.IsCorrect {
				correct = append(correct, o.Text)
			}
		}
		if len(correct) > 0 {
			out := "Correct: "
			for i, t := range correct {
				if i > 0 {
					out += "; "
				}
				out += t
			}
			return out
		}
		return "Review the correct answer."
	case QuestionTypeCoding:
		var c CodingContent
		if err := json.Unmarshal(ans.Content, &c); err == nil && c.Prompt != "" {
			return c.Prompt
		}
		return "Review the problem statement and solution."
	case QuestionTypeFillBlank, QuestionTypeCodeOrder:
		return objectiveSRSBack(ans)
	default:
		return "Review this question."
	}
}

func (s *Service) RecordEvent(ctx context.Context, orgID, userID, attemptID, sessionToken, eventType, severity string, metadata json.RawMessage, clientTS *time.Time) (bool, error) {
	att, err := s.repo.GetAttempt(ctx, attemptID)
	if err != nil {
		return false, fmt.Errorf("assessment.RecordEvent: %w", err)
	}
	if att.UserID != userID {
		return false, ErrNotAttemptOwner
	}
	if err := checkSession(att, sessionToken); err != nil {
		return false, fmt.Errorf("assessment.RecordEvent: %w", err)
	}
	if att.Status != AttemptInProgress {
		return false, nil
	}
	if err := s.repo.InsertEvent(ctx, attemptID, userID, eventType, severity, metadata, clientTS); err != nil {
		return false, fmt.Errorf("assessment.RecordEvent: %w", err)
	}

	a, err := s.repo.GetAssessment(ctx, orgID, att.AssessmentID)
	if err != nil {
		return false, fmt.Errorf("assessment.RecordEvent: %w", err)
	}
	if !a.Proctoring.AutoSubmitOnViolation {
		return false, nil
	}

	tally, err := s.repo.TallyEvents(ctx, attemptID)
	if err != nil {
		return false, fmt.Errorf("assessment.RecordEvent: %w", err)
	}
	if breachedHardCap(a.Proctoring, tally) {
		if _, _, err := s.finalizeSubmit(ctx, orgID, userID, attemptID, true); err != nil {
			return false, fmt.Errorf("assessment.RecordEvent: %w", err)
		}
		return true, nil
	}
	return false, nil
}

func assertOpen(a Assessment) error {
	switch a.Status {
	case StatusPublished, StatusActive, StatusScheduled:
	default:
		return ErrNotOpen
	}
	now := time.Now()
	if a.StartsAt != nil && now.Before(*a.StartsAt) {
		return ErrNotOpen
	}
	if a.EndsAt != nil && now.After(*a.EndsAt) {
		return ErrNotOpen
	}
	return nil
}

func breachedHardCap(p ProctoringConfig, tally EventTally) bool {
	if p.MaxTabSwitches > 0 {
		if tally["tab_switch"]+tally["visibility_hidden"] > p.MaxTabSwitches {
			return true
		}
	}
	if p.MaxFocusLoss > 0 {
		if tally["focus_loss"] > p.MaxFocusLoss {
			return true
		}
	}
	return false
}

func buildStudentViews(questions []AssessmentQuestion, order []string, shuffleSeed, attemptID string) ([]StudentQuestion, error) {
	byID := make(map[string]AssessmentQuestion, len(questions))
	for _, q := range questions {
		byID[q.ID] = q
	}
	views := make([]StudentQuestion, 0, len(order))
	pos := 0
	for _, id := range order {
		q, ok := byID[id]
		if !ok {
			continue
		}
		view, err := toStudentView(q, shuffleSeed, attemptID)
		if err != nil {
			return nil, fmt.Errorf("assessment.buildStudentViews: %w", err)
		}
		view.Position = pos
		views = append(views, view)
		pos++
	}
	return views, nil
}
