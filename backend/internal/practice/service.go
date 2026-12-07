package practice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/privacy"
	"github.com/nayanjaiswal1/kit/llm"
)

const (
	questionBankMaxAgeDays = 30

	questionBankCanonicalSize = 10

	maxPointsPerAnswer = 5
)

var difficulties = []string{"beginner", "intermediate", "advanced", "expert"}

type Service struct {
	repo     *Repo
	provider llm.LLMProvider
	know     *knowledge.Service
}

func NewService(repo *Repo, provider llm.LLMProvider, know *knowledge.Service) *Service {
	return &Service{repo: repo, provider: provider, know: know}
}

func (s *Service) GetSession(ctx context.Context, sessionID, userID string) (PracticeSession, error) {
	return s.repo.GetSession(ctx, sessionID, userID)
}

func (s *Service) CreateSession(ctx context.Context, userID string, orgID *string, technology, difficulty, category string, questionCount int, modelName string) (PracticeSession, error) {
	if !s.provider.Available() {
		return PracticeSession{}, fmt.Errorf("practice: AI provider not available")
	}
	if category == "" {
		category = CategoryTechnical
	}

	questions, modelUsed, err := s.pickQuestions(ctx, userID, technology, difficulty, category, questionCount)
	if err != nil {
		return PracticeSession{}, err
	}

	session := PracticeSession{
		UserID:        userID,
		OrgID:         orgID,
		Technology:    technology,
		Difficulty:    difficulty,
		Category:      category,
		QuestionCount: questionCount,
		AIModel:       &modelUsed,
	}
	created, err := s.repo.CreateSession(ctx, session)
	if err != nil {
		return PracticeSession{}, err
	}

	items, err := s.repo.InsertItems(ctx, created.ID, questions)
	if err != nil {
		return PracticeSession{}, err
	}
	created.Items = items
	return created, nil
}

func questionBankKey(technology string) string {
	return strings.ToLower(strings.TrimSpace(technology))
}

func nextDifficulty(d string) string {
	if i := slices.Index(difficulties, strings.ToLower(d)); i >= 0 && i < len(difficulties)-1 {
		return difficulties[i+1]
	}
	return d
}

func unseen(cands []Question, seen map[string]bool) []Question {
	out := []Question{}
	for _, q := range cands {
		fp := knowledge.Fingerprint(q.Text)
		if !seen[fp] {
			seen[fp] = true
			out = append(out, q)
		}
	}
	return out
}

func (s *Service) unseenFromBanks(ctx context.Context, key, difficulty, category string, seen map[string]bool) (qs []Question, model string, hadBank bool, err error) {
	banks, err := s.repo.LookupQuestionBanks(ctx, key, difficulty, category, questionBankMaxAgeDays)
	if err != nil {
		return nil, "", false, err
	}
	qs = []Question{}
	for _, bank := range banks {
		fresh := unseen(bank.Questions, seen)
		if len(fresh) == 0 {
			continue
		}
		qs = append(qs, fresh...)
		if bank.AIModel != nil {
			model = *bank.AIModel
		}
		if incErr := s.repo.IncrementQuestionBankUse(ctx, bank.ID); incErr != nil {
			slog.WarnContext(ctx, "practice: increment question bank use failed", "error", incErr)
		}
	}
	return qs, model, len(banks) > 0, nil
}

func (s *Service) pickQuestions(ctx context.Context, userID, technology, difficulty, category string, count int) ([]Question, string, error) {
	key := questionBankKey(technology)

	seen, err := s.repo.SeenFingerprints(ctx, userID)
	if err != nil {
		return nil, "", err
	}

	qs, model, hadBank, err := s.unseenFromBanks(ctx, key, difficulty, category, seen)
	if err != nil {
		return nil, "", err
	}
	genDifficulty := difficulty
	if len(qs) < count && hadBank {
		genDifficulty = nextDifficulty(difficulty)
		if genDifficulty != difficulty {
			more, m, _, err := s.unseenFromBanks(ctx, key, genDifficulty, category, seen)
			if err != nil {
				return nil, "", err
			}
			qs = append(qs, more...)
			if m != "" {
				model = m
			}
		}
	}
	if len(qs) < count {
		generated, m, err := s.generateQuestionsFromLLM(ctx, technology, genDifficulty, category, questionBankCanonicalSize)
		if err != nil {
			if len(qs) > 0 {
				slog.WarnContext(ctx, "practice: top-up generation failed, serving fewer questions", "error", err)
				return qs, model, nil
			}
			return nil, "", err
		}
		if insErr := s.repo.InsertQuestionBank(ctx, key, genDifficulty, category, generated, m); insErr != nil {
			slog.WarnContext(ctx, "practice: insert question bank failed", "error", insErr)
		}
		qs = append(qs, unseen(generated, seen)...)
		model = m
	}
	if len(qs) > count {
		qs = qs[:count]
	}
	return qs, model, nil
}

func (s *Service) generateQuestionsFromLLM(ctx context.Context, technology, difficulty, category string, count int) (questions []Question, model string, err error) {
	userPrompt := fmt.Sprintf("Technology: %s\nDifficulty: %s\nNumber of questions: %d",
		llm.SanitizeTopic(technology, 100), difficulty, count)

	systemPrompt := ai.InterviewQuestionSystemPrompt
	if category == CategoryBehavioral {
		systemPrompt = ai.BehavioralQuestionSystemPrompt
	}

	resp, err := s.provider.Complete(ctx, llm.CompletionRequest{
		Feature:      "practice.generateQuestionsFromLLM",
		SystemPrompt: systemPrompt,
		UserPrompt:   userPrompt,
		MaxTokens:    2048,
		Temperature:  0.7,
		JSONMode:     true,
	})
	if err != nil {
		return nil, "", fmt.Errorf("practice: generate questions: %w", err)
	}

	var items []Question
	if err := json.Unmarshal([]byte(resp.Content), &items); err != nil {
		return nil, "", fmt.Errorf("practice: parse questions: %w", err)
	}

	result := make([]Question, 0, len(items))
	for _, item := range items {
		if item.Text != "" {
			item.Level = min(max(item.Level, 0), knowledge.LevelMax)
			result = append(result, item)
		}
	}
	if len(result) == 0 {
		return nil, "", fmt.Errorf("practice: AI returned no questions")
	}
	return result, resp.Model, nil
}

func (s *Service) SubmitAnswer(ctx context.Context, sessionID, userID string, position int, answerText, source string) (PracticeItem, error) {
	item, err := s.repo.SaveAnswer(ctx, sessionID, userID, position, answerText)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			existing, lookupErr := s.repo.GetItemByPosition(ctx, sessionID, userID, position)
			if lookupErr != nil {
				return PracticeItem{}, ErrNotFound
			}
			return existing, nil
		}
		return PracticeItem{}, err
	}

	if !s.provider.Available() {
		return item, nil
	}

	if err := privacy.RequireAIConsent(ctx, s.repo.pool, userID); err != nil {
		if !errors.Is(err, privacy.ErrAIConsentRequired) {
			slog.WarnContext(ctx, "practice.SubmitAnswer: consent check failed", "user_id", userID, "error", err)
		}
		return item, nil
	}

	if item.AIFeedback != nil {
		return item, nil
	}

	session, err := s.repo.GetSession(ctx, sessionID, userID)
	if err != nil {
		return item, nil
	}
	feedback, err := s.ReviewAnswer(ctx, item.QuestionText, answerText, session.Category)
	if err != nil {
		return item, nil
	}

	saved, err := s.repo.SaveFeedback(ctx, item.ID, feedback)
	if err != nil {
		return PracticeItem{}, err
	}
	saved.tag = item.tag
	s.noteKnowledge(ctx, session, saved, source)
	return saved, nil
}

func (s *Service) noteKnowledge(ctx context.Context, session PracticeSession, item PracticeItem, source string) {
	if s.know == nil || session.Category != CategoryTechnical || item.AIFeedback == nil {
		return
	}
	fb := item.AIFeedback
	concept := knowledge.TruncateRunes(strings.TrimSpace(item.tag.Concept), knowledge.MaxConceptRunes)
	if concept == "" {
		concept = knowledge.TruncateRunes(strings.TrimSpace(session.Technology), knowledge.MaxConceptRunes)
	}
	orgID := ""
	if session.OrgID != nil {
		orgID = *session.OrgID
	}
	quality := 0
	if fb.MaxScore > 0 {
		quality = knowledge.QualityFromScore(fb.Score * 100 / fb.MaxScore)
	}
	base := knowledge.RecordInput{
		UserID: session.UserID, OrgID: orgID, Concept: concept, Level: item.tag.Level, Source: source,
		IdemKey: "a:" + item.ID, QFP: knowledge.Fingerprint(item.QuestionText),
	}
	hit, miss := fb.PointsHit, fb.PointsMissed
	if len(hit)+len(miss) == 0 && strings.TrimSpace(item.tag.Point) != "" {
		if quality >= 2 {
			hit = []string{item.tag.Point}
		} else {
			miss = []string{item.tag.Point}
		}
	}
	for _, label := range limitPoints(hit) {
		in := base
		in.Point, in.Outcome, in.Quality = label, knowledge.OutcomeHit, max(quality, 2)
		s.know.Note(ctx, in)
	}
	for _, label := range limitPoints(miss) {
		in := base
		in.Point, in.Outcome, in.Quality = label, knowledge.OutcomeMiss, min(quality, 1)
		s.know.Note(ctx, in)
	}
}

func limitPoints(labels []string) []string {
	out := []string{}
	for _, l := range labels {
		if l = knowledge.TruncateRunes(strings.TrimSpace(l), knowledge.MaxLabelRunes); l != "" && len(out) < maxPointsPerAnswer {
			out = append(out, l)
		}
	}
	return out
}

func (s *Service) ReviewAnswer(ctx context.Context, question, answer, category string) (AIFeedback, error) {
	userPrompt := fmt.Sprintf("Question: %s\n\nCandidate's answer: %s",
		question, llm.SanitizeAnswer(answer))

	systemPrompt := ai.InterviewReviewSystemPrompt
	if category == CategoryBehavioral {
		systemPrompt = ai.BehavioralReviewSystemPrompt
	}

	resp, err := s.provider.Complete(ctx, llm.CompletionRequest{
		Feature:      "practice.reviewAnswer",
		SystemPrompt: systemPrompt,
		UserPrompt:   userPrompt,
		MaxTokens:    1024,
		Temperature:  0.3,
		JSONMode:     true,
	})
	if err != nil {
		return AIFeedback{}, fmt.Errorf("practice: review answer: %w", err)
	}

	var feedback AIFeedback
	if err := json.Unmarshal([]byte(resp.Content), &feedback); err != nil {
		return AIFeedback{}, fmt.Errorf("practice: parse feedback: %w", err)
	}
	if feedback.PointsHit == nil {
		feedback.PointsHit = []string{}
	}
	if feedback.PointsMissed == nil {
		feedback.PointsMissed = []string{}
	}
	feedback.Model = resp.Model
	return feedback, nil
}
