package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/courses"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/rewards"
)

type EvalPayload struct {
	AttemptID string `json:"attempt_id"`
}

type EvalHandler struct {
	repo       *assessment.Repo
	ai         ai.LLMProvider
	cfg        *config.Config
	pool       *pgxpool.Pool
	rewardsSvc *rewards.Service
	coursesSvc *courses.Service
}

func NewEvalHandler(repo *assessment.Repo, aiProvider ai.LLMProvider, cfg *config.Config, pool *pgxpool.Pool, rewardsSvc *rewards.Service, coursesSvc *courses.Service) *EvalHandler {
	return &EvalHandler{
		repo:       repo,
		ai:         aiProvider,
		cfg:        cfg,
		pool:       pool,
		rewardsSvc: rewardsSvc,
		coursesSvc: coursesSvc,
	}
}

func NewEvalDeadHook(pool *pgxpool.Pool) jobs.DeadLetterHook {
	return func(ctx context.Context, job jobs.Job) {
		var payload EvalPayload
		if err := json.Unmarshal(job.Payload, &payload); err != nil {
			slog.Error("eval.subjective dead hook: unmarshal payload", "job_id", job.ID, "error", err)
			return
		}
		tag, err := pool.Exec(ctx,
			`UPDATE assessment_attempts SET status='eval_failed', updated_at=now()
			 WHERE id=$1 AND status IN ('submitted','evaluating')`,
			payload.AttemptID)
		if err != nil {
			slog.Error("eval.subjective dead hook: flip eval_failed", "attempt", payload.AttemptID, "error", err)
			return
		}
		if tag.RowsAffected() > 0 {
			slog.Info("eval.subjective dead hook: flagged attempt eval_failed", "attempt", payload.AttemptID)
		}
	}
}

func (h *EvalHandler) Handle(ctx context.Context, job jobs.Job) error {
	var payload EvalPayload
	if err := json.Unmarshal(job.Payload, &payload); err != nil {
		return fmt.Errorf("handlers.eval: unmarshal payload: %w", err)
	}
	if payload.AttemptID == "" {
		return fmt.Errorf("handlers.eval: payload missing attempt_id")
	}

	jobCtx, cancel := context.WithTimeout(ctx, h.cfg.EvalJobTimeout)
	defer cancel()

	start := time.Now()

	current, err := h.repo.GetAttempt(jobCtx, payload.AttemptID)
	if err != nil {
		return fmt.Errorf("handlers.eval: get attempt (attempt %s): %w", payload.AttemptID, err)
	}
	if current.Status == "evaluated" {
		return nil
	}

	if err := h.repo.SetAttemptEvalStatus(jobCtx, payload.AttemptID, "evaluating"); err != nil {
		return fmt.Errorf("handlers.eval: mark evaluating (attempt %s): %w", payload.AttemptID, err)
	}

	questions, err := h.repo.LoadSubjectiveAnswers(jobCtx, payload.AttemptID)
	if err != nil {
		return fmt.Errorf("handlers.eval: load answers (attempt %s): %w", payload.AttemptID, err)
	}
	if len(questions) == 0 {
		if err := h.repo.SetAttemptEvalStatus(jobCtx, payload.AttemptID, "evaluated"); err != nil {
			return fmt.Errorf("handlers.eval: mark evaluated (attempt %s): %w", payload.AttemptID, err)
		}
		return nil
	}

	attempt, err := h.repo.GetAttempt(jobCtx, payload.AttemptID)
	if err != nil {
		return fmt.Errorf("handlers.eval: get attempt (attempt %s): %w", payload.AttemptID, err)
	}
	if job.OrgID != nil && *job.OrgID != "" && attempt.OrgID != *job.OrgID {
		return fmt.Errorf("handlers.eval: org_id mismatch, refusing to process (attempt %s)", payload.AttemptID)
	}

	cand, err := h.repo.LoadCandidateContext(jobCtx, attempt.UserID)
	if err != nil {
		return fmt.Errorf("handlers.eval: load candidate context (attempt %s): %w", payload.AttemptID, err)
	}

	slog.Info("eval started", "attempt", payload.AttemptID, "questions", len(questions))

	saved, err := h.repo.SavedQuestionResults(jobCtx, payload.AttemptID)
	if err != nil {
		return fmt.Errorf("handlers.eval: load saved evaluations (attempt %s): %w", payload.AttemptID, err)
	}

	perQuestion := make([]assessment.EvaluationResult, 0, len(questions))
	for i, q := range questions {
		if done, ok := saved[q.VersionID]; ok {
			perQuestion = append(perQuestion, done)
			continue
		}
		qStart := time.Now()

		cleaned, flagged, injScore := assessment.SanitizeTranscript(q.Transcript)
		q.Transcript = cleaned

		result, err := assessment.EvalQuestion(jobCtx, h.ai, q, cand, flagged, injScore)
		if err != nil {
			return fmt.Errorf("handlers.eval: question %d/%d (attempt %s): %w", i+1, len(questions), payload.AttemptID, err)
		}
		result.InjectionDetected = flagged
		result.InjectionScore = injScore

		if flagged {
			if flagErr := h.repo.FlagIfAnomaly(jobCtx, payload.AttemptID, q.VersionID, attempt.UserID, result.CompositeScore); flagErr != nil {
				slog.Warn("handlers.eval: anomaly detection failed", "attempt", payload.AttemptID, "q", q.VersionID, "error", flagErr)
			}
			if result.ReviewRequired {
				result.ReviewRequired = true
			}
		}

		if err := h.repo.SaveEvaluation(jobCtx, payload.AttemptID, result); err != nil {
			return fmt.Errorf("handlers.eval: save evaluation q %d (attempt %s): %w", i+1, payload.AttemptID, err)
		}

		slog.Info("question done", "attempt", payload.AttemptID, "q", i+1, "score", result.CompositeScore,
			"ms", time.Since(qStart).Milliseconds())

		perQuestion = append(perQuestion, result)
	}

	overall, err := assessment.EvalOverall(jobCtx, h.ai, questions, perQuestion)
	if err != nil {
		return fmt.Errorf("handlers.eval: overall (attempt %s): %w", payload.AttemptID, err)
	}
	if err := h.repo.SaveEvaluation(jobCtx, payload.AttemptID, overall); err != nil {
		return fmt.Errorf("handlers.eval: save overall (attempt %s): %w", payload.AttemptID, err)
	}

	skillScores := assessment.BuildSkillScores(questions, perQuestion)
	if err := h.repo.SaveSkillScores(jobCtx, payload.AttemptID, attempt.UserID, attempt.OrgID, skillScores); err != nil {
		slog.Warn("handlers.eval: save skill scores", "attempt", payload.AttemptID, "error", err)
	}

	if err := h.repo.SetAttemptEvalStatus(jobCtx, payload.AttemptID, "evaluated"); err != nil {
		return fmt.Errorf("handlers.eval: mark evaluated (attempt %s): %w", payload.AttemptID, err)
	}

	if h.rewardsSvc != nil {
		h.awardEvalXP(jobCtx, payload.AttemptID, attempt, overall.CompositeScore)
	}

	if overall.CompositeScore >= evalPassThreshold && h.coursesSvc != nil {
		if _, err := h.coursesSvc.CompleteModuleForAssessment(jobCtx, attempt.OrgID, attempt.UserID, attempt.AssessmentID); err != nil {
			slog.Warn("handlers.eval: complete embedding module", "attempt", payload.AttemptID, "assessment", attempt.AssessmentID, "err", err)
		}
	}

	email, uname, title, infoErr := h.repo.GetEvalEmailInfo(jobCtx, payload.AttemptID)
	if infoErr != nil {
		slog.Warn("handlers.eval: get email info", "attempt", payload.AttemptID, "error", infoErr)
	} else {
		if err := h.enqueueEmailNotification(jobCtx, attempt.OrgID, email, uname, title, payload.AttemptID); err != nil {
			slog.Warn("handlers.eval: enqueue email notification", "attempt", payload.AttemptID, "error", err)
		}
	}

	slog.Info("eval complete", "attempt", payload.AttemptID, "overall", overall.CompositeScore,
		"ms", time.Since(start).Milliseconds())
	return nil
}

const evalPassThreshold = 70.0

func (h *EvalHandler) awardEvalXP(ctx context.Context, attemptID string, att assessment.Attempt, compositeScore float64) {
	if compositeScore < evalPassThreshold {
		return
	}
	xp := rewards.XPQuizPassedRepeat
	if att.AttemptNumber == 1 {
		xp = rewards.XPQuizPassedFirst
	}
	refType := "attempt"
	result := h.rewardsSvc.AwardXP(ctx, rewards.AwardXPRequest{
		UserID:  att.UserID,
		OrgID:   att.OrgID,
		Reason:  "quiz_passed",
		RefID:   &att.ID,
		RefType: &refType,
		XP:      xp,
	})
	if compositeScore == 100 {
		perfect := h.rewardsSvc.AwardXP(ctx, rewards.AwardXPRequest{
			UserID:  att.UserID,
			OrgID:   att.OrgID,
			Reason:  "quiz_perfect",
			RefID:   &att.ID,
			RefType: &refType,
			XP:      rewards.XPQuizPerfectBonus,
		})
		result.XPGained += perfect.XPGained
		result.NewAchievements = append(result.NewAchievements, perfect.NewAchievements...)
		if perfect.NewLevel != nil {
			result.NewLevel = perfect.NewLevel
		}
	}

	streakResult := h.rewardsSvc.UpdateStreakAndCheckMilestones(ctx, att.UserID, att.OrgID)
	result.XPGained += streakResult.XPGained
	result.NewAchievements = append(result.NewAchievements, streakResult.NewAchievements...)
	if streakResult.NewLevel != nil {
		result.NewLevel = streakResult.NewLevel
	}

	if err := h.repo.SetAttemptRewardResult(ctx, attemptID, result); err != nil {
		slog.Warn("handlers.eval: persist reward result", "attempt", attemptID, "err", err)
	}
}

func (h *EvalHandler) enqueueEmailNotification(ctx context.Context, orgID, to, toName, assessmentTitle, attemptID string) error {
	payload, err := json.Marshal(map[string]any{
		"type":    "eval_complete",
		"to":      to,
		"to_name": toName,
		"template_data": map[string]any{
			"attempt_id":       attemptID,
			"assessment_title": assessmentTitle,
		},
	})
	if err != nil {
		return fmt.Errorf("handlers.eval: marshal email payload: %w", err)
	}

	idempKey := "eval_complete:" + attemptID
	_, execErr := h.pool.Exec(ctx, `
		INSERT INTO jobs (handler, status, priority, payload, org_id, idempotency_key)
		VALUES ($1, 'queued', $2, $3, $4, $5)
		ON CONFLICT (idempotency_key) DO NOTHING`,
		HandlerEmailSend, jobs.PriorityHigh, payload, orgID, idempKey,
	)
	if execErr != nil {
		return fmt.Errorf("handlers.eval: insert email job: %w", execErr)
	}
	return nil
}
