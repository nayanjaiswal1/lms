package interviewprep

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/practice"
	"github.com/nayanjaiswal1/kit/llm"
)

const (
	codingTimeLimitMs   = 5000
	codingMemoryLimitKb = 256 * 1024
)

type Service struct {
	repo        *Repo
	ai          llm.LLMProvider
	executor    assessment.CodeExecutor
	practiceSvc *practice.Service

	practiceRepo *practice.Repo
	cfg          *config.Config

	pool *pgxpool.Pool
	know *knowledge.Service
}

func NewService(repo *Repo, aiProvider llm.LLMProvider, executor assessment.CodeExecutor, practiceSvc *practice.Service, practiceRepo *practice.Repo, cfg *config.Config, pool *pgxpool.Pool, know *knowledge.Service) *Service {
	return &Service{
		repo:         repo,
		ai:           aiProvider,
		executor:     executor,
		practiceSvc:  practiceSvc,
		practiceRepo: practiceRepo,
		cfg:          cfg,
		pool:         pool,
		know:         know,
	}
}

const codingLevel = 2

func (s *Service) ListPlans(ctx context.Context, userID string) ([]Plan, error) {
	return s.repo.ListPlans(ctx, userID)
}

func (s *Service) GetPlan(ctx context.Context, planID, userID string) (Plan, error) {
	return s.repo.GetPlan(ctx, planID, userID)
}

func (s *Service) GetRoundSession(ctx context.Context, sessionID, userID string) (practice.PracticeSession, error) {
	return s.practiceSvc.GetSession(ctx, sessionID, userID)
}

func (s *Service) SubmitRoundAnswer(ctx context.Context, sessionID, userID string, position int, answerText string) (practice.PracticeItem, error) {
	return s.practiceSvc.SubmitAnswer(ctx, sessionID, userID, position, answerText, knowledge.SourceRound)
}

func (s *Service) SubmitCodingItem(ctx context.Context, planID, roundID, itemID, userID, code, language string) (CodingItem, error) {
	round, err := s.repo.GetRoundForUser(ctx, roundID, planID, userID)
	if err != nil {
		return CodingItem{}, fmt.Errorf("interviewprep.SubmitCodingItem: %w", err)
	}
	if round.RoundType != RoundCoding {
		return CodingItem{}, fmt.Errorf("interviewprep: round %s is not a coding round", roundID)
	}

	idx := -1
	for i, it := range round.Items {
		if it.ID == itemID {
			idx = i
			break
		}
	}
	if idx == -1 {
		return CodingItem{}, ErrNotFound
	}
	item := round.Items[idx]

	content := assessment.CodingContent{
		Prompt:        item.Prompt,
		Languages:     []string{item.Language},
		TimeLimitMs:   codingTimeLimitMs,
		MemoryLimitKb: codingMemoryLimitKb,
		TestCases:     make([]assessment.TestCase, len(item.TestCases)),
	}
	for i, tc := range item.TestCases {
		content.TestCases[i] = assessment.TestCase{
			ID:       fmt.Sprintf("%s-case-%d", item.ID, i),
			Stdin:    tc.Stdin,
			Expected: tc.Expected,
			Hidden:   tc.Hidden,
			Weight:   1,
		}
	}

	if !s.executor.Available() {
		return CodingItem{}, fmt.Errorf("interviewprep: code execution unavailable")
	}
	runResult, err := s.executor.Run(ctx, language, code, content)
	if err != nil {
		return CodingItem{}, fmt.Errorf("interviewprep: run submission: %w", err)
	}

	passed := runResult.Status == "passed"
	item.SubmittedCode = code
	item.RunResult = &CodingRunResult{
		Status:      runResult.Status,
		TestsTotal:  runResult.TestsTotal,
		TestsPassed: runResult.TestsPassed,
	}
	item.Passed = &passed
	round.Items[idx] = item

	allAttempted := true
	passedCount := 0
	for _, it := range round.Items {
		if it.Passed == nil {
			allAttempted = false
			continue
		}
		if *it.Passed {
			passedCount++
		}
	}

	var score *float64
	if allAttempted {
		pct := float64(passedCount) / float64(len(round.Items)) * 100
		score = &pct
	}

	if err := s.repo.SaveRoundItems(ctx, roundID, round.Items, allAttempted, score); err != nil {
		return CodingItem{}, fmt.Errorf("interviewprep.SubmitCodingItem: %w", err)
	}
	s.noteCoding(ctx, userID, item, code, passed)
	return item, nil
}

func (s *Service) noteCoding(ctx context.Context, userID string, item CodingItem, code string, passed bool) {
	concept := knowledge.TruncateRunes(strings.TrimSpace(item.Skill), knowledge.MaxConceptRunes)
	if concept == "" {
		concept = knowledge.GeneralConcept
	}
	in := knowledge.RecordInput{
		UserID: userID, Concept: concept, Level: codingLevel, Source: knowledge.SourceCoding,
		Point:   knowledge.TruncateRunes(strings.TrimSpace(strings.SplitN(item.Prompt, "\n", 2)[0]), knowledge.MaxLabelRunes),
		IdemKey: "c:" + item.ID + ":" + knowledge.Fingerprint(code)[:8],
		Outcome: knowledge.OutcomeMiss, Quality: 1,
	}
	if passed {
		in.Outcome, in.Quality = knowledge.OutcomeHit, 3
	}
	s.know.Note(ctx, in)
}
