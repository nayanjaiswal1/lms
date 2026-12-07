package practice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/privacy"
	"github.com/nayanjaiswal1/kit/llm"
)

const maxPointsPerAnswer = 5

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
