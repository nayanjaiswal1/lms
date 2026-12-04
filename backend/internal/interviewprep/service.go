package interviewprep

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/assessment"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/practice"
	"github.com/nayanjaiswal1/kit/llm"
)

var validSeniorities = []string{"beginner", "intermediate", "advanced", "expert"}

const (
	conceptualQuestionCount = 6

	behavioralQuestionCount = 9
	maxJDChars              = 4000

	maxJDInputChars     = 10000
	maxJobTitleChars    = 200
	codingTimeLimitMs   = 5000
	codingMemoryLimitKb = 256 * 1024

	roleTypeTechnical    = "technical"
	roleTypeNonTechnical = "non_technical"
)

const MaxPlansPerDay = 5

var (
	ErrInvalidMode        = errors.New("interviewprep: mode must be 'quick' or 'targeted'")
	ErrJobTitleRequired   = errors.New("interviewprep: job_title is required")
	ErrJDTextTooLong      = errors.New("interviewprep: jd_text cannot exceed 10,000 characters")
	ErrTechnologyRequired = errors.New("interviewprep: technology is required")
	ErrDailyLimitReached  = errors.New("interviewprep: daily plan limit reached")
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

type extractedProfile struct {
	Role       string   `json:"role"`
	Seniority  string   `json:"seniority"`
	RoleType   string   `json:"role_type"`
	Skills     []string `json:"skills"`
	FocusAreas []string `json:"focus_areas"`
}

type CreatePlanInput struct {
	Mode          string
	JobTitle      string
	JDText        string
	Technology    string
	Difficulty    string
	Category      string
	QuestionCount int
}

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

func (s *Service) CreatePlan(ctx context.Context, userID string, orgID *string, input CreatePlanInput) (Plan, error) {
	if !s.ai.Available() {
		return Plan{}, fmt.Errorf("interviewprep: AI provider not available")
	}
	if input.Mode != ModeQuick && input.Mode != ModeTargeted {
		return Plan{}, ErrInvalidMode
	}

	count, err := s.repo.CountRecentPlans(ctx, userID)
	if err != nil {
		return Plan{}, fmt.Errorf("interviewprep: count recent plans: %w", err)
	}
	if count >= MaxPlansPerDay {
		return Plan{}, ErrDailyLimitReached
	}

	if input.Mode == ModeTargeted {
		if strings.TrimSpace(input.JobTitle) == "" {
			return Plan{}, ErrJobTitleRequired
		}
		if len(input.JDText) > maxJDInputChars {
			return Plan{}, ErrJDTextTooLong
		}
		return s.createTargetedPlan(ctx, userID, orgID, input)
	}

	if strings.TrimSpace(input.Technology) == "" {
		return Plan{}, ErrTechnologyRequired
	}
	if input.Difficulty == "" {
		input.Difficulty = "intermediate"
	}
	if input.Category != practice.CategoryTechnical && input.Category != practice.CategoryBehavioral {
		input.Category = practice.CategoryTechnical
	}
	if input.QuestionCount < 1 || input.QuestionCount > 20 {
		input.QuestionCount = 5
	}
	return s.createQuickPlan(ctx, userID, orgID, input)
}

func (s *Service) createQuickPlan(ctx context.Context, userID string, orgID *string, input CreatePlanInput) (Plan, error) {
	category := input.Category
	if category == "" {
		category = practice.CategoryTechnical
	}

	practiceSession, err := s.practiceSvc.CreateSession(ctx, userID, orgID,
		input.Technology, input.Difficulty, category, input.QuestionCount, "")
	if err != nil {
		return Plan{}, fmt.Errorf("interviewprep: create quick session: %w", err)
	}

	roundType := RoundConceptual
	if category == practice.CategoryBehavioral {
		roundType = RoundBehavioral
	}

	technology, difficulty := input.Technology, input.Difficulty
	plan := Plan{
		UserID:     userID,
		OrgID:      orgID,
		PlanType:   ModeQuick,
		Category:   category,
		JobTitle:   input.Technology,
		Technology: &technology,
		Difficulty: &difficulty,
		Status:     StatusReady,
		AIModel:    practiceSession.AIModel,
	}
	practiceSessionID := practiceSession.ID
	rounds := []Round{
		{
			RoundType:         roundType,
			OrderIndex:        0,
			PracticeSessionID: &practiceSessionID,
			Status:            RoundActive,
		},
	}

	return s.repo.CreatePlanWithRounds(ctx, plan, rounds)
}

func (s *Service) createTargetedPlan(ctx context.Context, userID string, orgID *string, input CreatePlanInput) (Plan, error) {
	profile, model, err := s.extractProfile(ctx, input.JobTitle, input.JDText)
	if err != nil {
		return Plan{}, fmt.Errorf("interviewprep.createTargetedPlan: %w", err)
	}

	category := practice.CategoryTechnical
	roundType := RoundConceptual
	questionCount := conceptualQuestionCount
	if profile.RoleType == roleTypeNonTechnical {
		category = practice.CategoryBehavioral
		roundType = RoundBehavioral
		questionCount = behavioralQuestionCount
	}

	practiceSession, err := s.practiceSvc.CreateSession(ctx, userID, orgID,
		strings.Join(profile.Skills, ", "), profile.Seniority, category, questionCount, "")
	if err != nil {
		return Plan{}, fmt.Errorf("interviewprep: create round 1: %w", err)
	}

	var jdPtr *string
	if strings.TrimSpace(input.JDText) != "" {
		jdPtr = &input.JDText
	}

	plan := Plan{
		UserID:             userID,
		OrgID:              orgID,
		PlanType:           ModeTargeted,
		Category:           category,
		JobTitle:           input.JobTitle,
		JDText:             jdPtr,
		ExtractedRole:      profile.Role,
		ExtractedSeniority: profile.Seniority,
		ExtractedSkills:    profile.Skills,
		Status:             StatusReady,
		AIModel:            &model,
	}
	practiceSessionID := practiceSession.ID
	rounds := []Round{
		{
			RoundType:         roundType,
			OrderIndex:        0,
			PracticeSessionID: &practiceSessionID,
			Status:            RoundActive,
		},
	}

	if category == practice.CategoryTechnical {
		codingItems, err := s.generateCodingItems(ctx, profile)
		if err != nil {
			return Plan{}, fmt.Errorf("interviewprep: create coding round: %w", err)
		}
		rounds = append(rounds, Round{
			RoundType:  RoundCoding,
			OrderIndex: 1,
			Items:      codingItems,
			Status:     RoundPending,
		})
	}

	return s.repo.CreatePlanWithRounds(ctx, plan, rounds)
}

func (s *Service) extractProfile(ctx context.Context, jobTitle, jdText string) (extractedProfile, string, error) {
	title := llm.SanitizeTopic(jobTitle, maxJobTitleChars)
	userPrompt := "Job title: " + title
	if jd := llm.SanitizeTopic(jdText, maxJDChars); jd != "" {
		userPrompt += "\n\nJob description:\n" + jd
	}

	llmCtx, cancel := context.WithTimeout(ctx, s.cfg.LLMTimeout)
	defer cancel()

	resp, err := s.ai.Complete(llmCtx, llm.CompletionRequest{
		Feature:      "interviewprep.extractProfile",
		SystemPrompt: ai.JDExtractionSystemPrompt,
		UserPrompt:   userPrompt,
		MaxTokens:    512,
		Temperature:  0.3,
		JSONMode:     true,
	})
	if err != nil {
		return extractedProfile{}, "", fmt.Errorf("interviewprep: extract profile: %w", err)
	}

	var profile extractedProfile
	if err := json.Unmarshal([]byte(resp.Content), &profile); err != nil {
		return extractedProfile{}, "", fmt.Errorf("interviewprep: parse profile: %w", err)
	}
	if len(profile.Skills) == 0 {
		return extractedProfile{}, "", fmt.Errorf("interviewprep: AI returned no skills")
	}
	if !contains(validSeniorities, profile.Seniority) {
		profile.Seniority = "intermediate"
	}
	if profile.RoleType != roleTypeNonTechnical {
		profile.RoleType = roleTypeTechnical
	}
	if profile.Role == "" {
		profile.Role = jobTitle
	}
	return profile, resp.Model, nil
}

type generatedCodingItem struct {
	Prompt      string     `json:"prompt"`
	Language    string     `json:"language"`
	StarterCode string     `json:"starter_code"`
	TestCases   []TestCase `json:"test_cases"`
	Skill       string     `json:"skill"`
}

func (s *Service) generateCodingItems(ctx context.Context, profile extractedProfile) ([]CodingItem, error) {
	userPrompt := fmt.Sprintf("Role: %s\nSeniority: %s\nSkills: %s\nFocus areas: %s",
		profile.Role, profile.Seniority, strings.Join(profile.Skills, ", "), strings.Join(profile.FocusAreas, ", "))

	llmCtx, cancel := context.WithTimeout(ctx, s.cfg.LLMTimeout)
	defer cancel()

	resp, err := s.ai.Complete(llmCtx, llm.CompletionRequest{
		Feature:      "interviewprep.generateCodingItems",
		SystemPrompt: ai.CodingRoundSystemPrompt,
		UserPrompt:   userPrompt,

		MaxTokens:   4096,
		Temperature: 0.6,
		JSONMode:    true,
	})
	if err != nil {
		return nil, fmt.Errorf("interviewprep: generate coding items: %w", err)
	}

	var generated []generatedCodingItem
	if err := json.Unmarshal([]byte(resp.Content), &generated); err != nil {
		return nil, fmt.Errorf("interviewprep: parse coding items: %w", err)
	}
	if len(generated) == 0 {
		return nil, fmt.Errorf("interviewprep: AI returned no coding items")
	}

	items := make([]CodingItem, 0, len(generated))
	for i, g := range generated {
		if len(g.TestCases) == 0 {
			continue
		}
		items = append(items, CodingItem{
			ID:          fmt.Sprintf("item-%d", i),
			Prompt:      g.Prompt,
			Language:    g.Language,
			StarterCode: g.StarterCode,
			TestCases:   g.TestCases,
			Skill:       g.Skill,
		})
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("interviewprep: AI returned no usable coding items")
	}
	return items, nil
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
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
