package qbank

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/practice"
	"github.com/nayanjaiswal1/kit/llm"
)

const (
	masteredScore = 80
	revisionScore = 50

	maxQuestionsPerUser = 5000
	maxAnalysesPerDay   = 5
	maxJDQuestions      = 30
	maxTakeaways        = 10
	maxTitleRunes       = 500
	maxTopicRunes       = 80
	maxAnswerRunes      = 40000
	maxAttemptRunes     = 20000
	maxCodeRunes        = 50000
	maxNotesRunes       = 20000
	maxJDRunes          = 10000
	maxJDPromptChars    = 6000
	priorityLimit       = 5
	relatedLimit        = 5
	attemptHistoryLimit = 50
	gapLimit            = 3
	attemptLevel        = 2
)

var (
	ErrInvalid        = errors.New("qbank: invalid input")
	ErrTooMany        = errors.New("qbank: question limit reached")
	ErrDailyLimit     = errors.New("qbank: daily JD analysis limit reached")
	ErrDuplicateTitle = errors.New("qbank: another question already has this title")
	ErrAIUnavailable  = errors.New("qbank: AI provider not available")

	nonWord = regexp.MustCompile(`[^\p{L}\p{N}]+`)
)

func Fingerprint(title string) string {
	return strings.TrimSpace(nonWord.ReplaceAllString(strings.ToLower(title), " "))
}

type Service struct {
	pool     *pgxpool.Pool
	repo     *Repo
	ai       llm.LLMProvider
	practice *practice.Service
	know     *knowledge.Service
	cfg      *config.Config
}

func NewService(pool *pgxpool.Pool, cfg *config.Config, provider llm.LLMProvider, practiceSvc *practice.Service, know *knowledge.Service) *Service {
	return &Service{pool: pool, repo: NewRepo(pool), ai: provider, practice: practiceSvc, know: know, cfg: cfg}
}

type SaveInput struct {
	Topic      string   `json:"topic"`
	Title      string   `json:"title"`
	Answer     string   `json:"answer"`
	Takeaways  []string `json:"takeaways"`
	Importance string   `json:"importance"`
}

func runes(s string) int { return utf8.RuneCountInString(s) }

func (in *SaveInput) clean() error {
	in.Topic, in.Title, in.Answer = strings.TrimSpace(in.Topic), strings.TrimSpace(in.Title), strings.TrimSpace(in.Answer)
	if in.Importance == "" {
		in.Importance = "medium"
	}
	tk := []string{}
	for _, t := range in.Takeaways {
		if t = strings.TrimSpace(t); t != "" && runes(t) <= knowledge.MaxLabelRunes && len(tk) < maxTakeaways {
			tk = append(tk, t)
		}
	}
	in.Takeaways = tk
	switch {
	case in.Topic == "" || runes(in.Topic) > maxTopicRunes:
		return fmt.Errorf("%w: topic must be 1-%d characters", ErrInvalid, maxTopicRunes)
	case in.Title == "" || runes(in.Title) > maxTitleRunes || Fingerprint(in.Title) == "":
		return fmt.Errorf("%w: title must be 1-%d characters with letters or digits", ErrInvalid, maxTitleRunes)
	case runes(in.Answer) > maxAnswerRunes:
		return fmt.Errorf("%w: answer cannot exceed %d characters", ErrInvalid, maxAnswerRunes)
	case !slices.Contains(importances, in.Importance):
		return fmt.Errorf("%w: importance must be one of %s", ErrInvalid, strings.Join(importances, ", "))
	}
	return nil
}

func (s *Service) Save(ctx context.Context, userID string, orgID *string, in SaveInput) (SaveResult, error) {
	if err := in.clean(); err != nil {
		return SaveResult{}, err
	}
	var res SaveResult
	err := pgxTx(ctx, s.pool, func(db querier) error {
		var err error
		res, err = save(ctx, db, userID, orgID, in)
		return err
	})
	return res, err
}

func save(ctx context.Context, db querier, userID string, orgID *string, in SaveInput) (SaveResult, error) {
	fp := Fingerprint(in.Title)
	if _, err := db.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('iq:' || $1))`, userID); err != nil {
		return SaveResult{}, fmt.Errorf("qbank: lock: %w", err)
	}
	existing, err := findMatch(ctx, db, userID, fp, in.Title)
	if err == nil {
		q, err := mergeInto(ctx, db, userID, existing.ID, in)
		return SaveResult{Question: q, Duplicate: true}, err
	}
	if !errors.Is(err, ErrNotFound) {
		return SaveResult{}, err
	}
	n, err := countQuestions(ctx, db, userID)
	if err != nil {
		return SaveResult{}, fmt.Errorf("qbank: count: %w", err)
	}
	if n >= maxQuestionsPerUser {
		return SaveResult{}, ErrTooMany
	}
	if in.Topic, err = canonicalTopic(ctx, db, userID, in.Topic); err != nil {
		return SaveResult{}, err
	}
	q, err := insertQuestion(ctx, db, userID, orgID, in, fp)
	return SaveResult{Question: q}, err
}

func pgxTx(ctx context.Context, pool *pgxpool.Pool, fn func(querier) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("qbank: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (s *Service) Update(ctx context.Context, userID, id string, p Patch) (Question, error) {
	var fp *string
	if p.Title != nil {
		t := strings.TrimSpace(*p.Title)
		f := Fingerprint(t)
		if f == "" || runes(t) > maxTitleRunes {
			return Question{}, fmt.Errorf("%w: title must be 1-%d characters with letters or digits", ErrInvalid, maxTitleRunes)
		}
		p.Title, fp = &t, &f
	}
	if p.Topic != nil {
		t := strings.TrimSpace(*p.Topic)
		if t == "" || runes(t) > maxTopicRunes {
			return Question{}, fmt.Errorf("%w: topic must be 1-%d characters", ErrInvalid, maxTopicRunes)
		}
		c, err := canonicalTopic(ctx, s.pool, userID, t)
		if err != nil {
			return Question{}, err
		}
		p.Topic = &c
	}
	if p.Importance != nil && !slices.Contains(importances, *p.Importance) {
		return Question{}, fmt.Errorf("%w: importance must be one of %s", ErrInvalid, strings.Join(importances, ", "))
	}
	if p.Answer != nil && runes(*p.Answer) > maxAnswerRunes {
		return Question{}, fmt.Errorf("%w: answer cannot exceed %d characters", ErrInvalid, maxAnswerRunes)
	}
	if p.Notes != nil && runes(*p.Notes) > maxNotesRunes {
		return Question{}, fmt.Errorf("%w: notes cannot exceed %d characters", ErrInvalid, maxNotesRunes)
	}
	if p.Takeaways != nil {
		in := SaveInput{Topic: "x", Title: "x", Takeaways: *p.Takeaways}
		_ = in.clean()
		p.Takeaways = &in.Takeaways
	}
	return s.repo.Update(ctx, userID, id, p, fp)
}

func (s *Service) Detail(ctx context.Context, userID, id string) (QuestionDetail, error) {
	q, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return QuestionDetail{}, err
	}
	attempts, err := s.repo.Attempts(ctx, userID, id, attemptHistoryLimit)
	if err != nil {
		return QuestionDetail{}, err
	}
	related, err := s.repo.Related(ctx, userID, q, relatedLimit)
	if err != nil {
		return QuestionDetail{}, err
	}
	return QuestionDetail{Question: q, Attempts: attempts, Related: related}, nil
}

func (s *Service) Overview(ctx context.Context, userID string) (Overview, error) {
	o, err := s.repo.Counts(ctx, userID)
	if err != nil {
		return Overview{}, err
	}
	if o.Topics, err = s.repo.Topics(ctx, userID); err != nil {
		return Overview{}, err
	}
	for _, t := range o.Topics {
		if t.Mastery >= masteredScore {
			o.MasteredTopics++
		}
	}
	if o.Priority, err = s.repo.Priority(ctx, userID, priorityLimit); err != nil {
		return Overview{}, err
	}
	return o, nil
}

type AttemptInput struct {
	Answer   string   `json:"answer"`
	Code     *string  `json:"code"`
	Score    *int     `json:"score"`
	Feedback string   `json:"feedback"`
	Gaps     []string `json:"gaps"`
	Source   string   `json:"source"`
	IdemKey  string   `json:"idem_key"`
}

func (s *Service) Attempt(ctx context.Context, userID, questionID string, in AttemptInput) (Question, Attempt, error) {
	in.Answer = strings.TrimSpace(in.Answer)
	if in.Source == "" {
		in.Source = SourceApp
	}
	switch {
	case in.Answer == "" || runes(in.Answer) > maxAttemptRunes:
		return Question{}, Attempt{}, fmt.Errorf("%w: answer must be 1-%d characters", ErrInvalid, maxAttemptRunes)
	case in.Code != nil && runes(*in.Code) > maxCodeRunes:
		return Question{}, Attempt{}, fmt.Errorf("%w: code cannot exceed %d characters", ErrInvalid, maxCodeRunes)
	case !slices.Contains(sources, in.Source):
		return Question{}, Attempt{}, fmt.Errorf("%w: source must be one of %s", ErrInvalid, strings.Join(sources, ", "))
	case in.Score != nil && (*in.Score < 0 || *in.Score > 100):
		return Question{}, Attempt{}, fmt.Errorf("%w: score must be 0-100", ErrInvalid)
	case runes(in.IdemKey) > 120:
		return Question{}, Attempt{}, fmt.Errorf("%w: idem_key too long", ErrInvalid)
	}
	q, err := s.repo.Get(ctx, userID, questionID)
	if err != nil {
		return Question{}, Attempt{}, err
	}
	a := Attempt{Answer: in.Answer, Code: in.Code, Feedback: strings.TrimSpace(in.Feedback), Gaps: in.Gaps, Source: in.Source}
	if in.Score != nil {
		a.Score = *in.Score
	} else {
		if !s.ai.Available() {
			return Question{}, Attempt{}, ErrAIUnavailable
		}
		llmCtx, cancel := context.WithTimeout(ctx, s.cfg.LLMTimeout)
		defer cancel()
		fb, err := s.practice.ReviewAnswer(llmCtx, q.Title, in.Answer, practice.CategoryTechnical)
		if err != nil {
			return Question{}, Attempt{}, fmt.Errorf("qbank: grade attempt: %w", err)
		}
		outOf := fb.MaxScore
		if outOf <= 0 {
			outOf = 10
		}
		a.Score = min(100, max(0, fb.Score*100/outOf))
		a.Feedback = strings.Join(fb.Strengths, "\n")
		a.Gaps = fb.Gaps
	}
	if a.Gaps == nil {
		a.Gaps = []string{}
	}
	var idem *string
	if in.IdemKey != "" {
		idem = &in.IdemKey
	}
	q, dup, err := s.repo.AddAttempt(ctx, userID, questionID, a, idem)
	if err != nil {
		return Question{}, Attempt{}, err
	}
	if !dup {
		s.noteKnowledge(ctx, userID, q, a, in.IdemKey)
	}
	return q, a, nil
}

func (s *Service) noteKnowledge(ctx context.Context, userID string, q Question, a Attempt, idem string) {
	outcome, quality := knowledge.OutcomeMiss, 1
	if a.Score >= masteredScore {
		outcome, quality = knowledge.OutcomeHit, 3
	}
	source := knowledge.SourcePractice
	if a.Source != SourceApp {
		source = knowledge.SourceMCP
	}
	if idem == "" {
		idem = knowledge.Fingerprint(q.ID + a.Answer)[:16]
	}
	s.know.Note(ctx, knowledge.RecordInput{
		UserID: userID, Concept: knowledge.TruncateRunes(q.Topic, knowledge.MaxConceptRunes),
		Point:   knowledge.TruncateRunes(q.Title, knowledge.MaxLabelRunes),
		Outcome: outcome, Level: attemptLevel, Quality: quality, Source: source,
		IdemKey: "iq:" + knowledge.TruncateRunes(idem, 100),
	})
}

type generatedAnswer struct {
	Answer    string   `json:"answer"`
	Takeaways []string `json:"takeaways"`
}

func (s *Service) GenerateAnswer(ctx context.Context, userID, id string) (Question, error) {
	q, err := s.repo.Get(ctx, userID, id)
	if err != nil {
		return Question{}, err
	}
	if strings.TrimSpace(q.Answer) != "" {
		return q, nil
	}
	if !s.ai.Available() {
		return Question{}, ErrAIUnavailable
	}
	var g generatedAnswer
	if err := s.completeJSON(ctx, "qbank.generateAnswer", ai.QuestionAnswerSystemPrompt,
		"Topic: "+q.Topic+"\nQuestion: "+llm.SanitizeTopic(q.Title, maxTitleRunes), 3000, &g); err != nil {
		return Question{}, err
	}
	in := SaveInput{Topic: q.Topic, Title: q.Title, Answer: g.Answer, Takeaways: g.Takeaways, Importance: q.Importance}
	if err := in.clean(); err != nil || in.Answer == "" {
		return Question{}, fmt.Errorf("qbank: AI returned an unusable answer")
	}
	return mergeInto(ctx, s.pool, userID, id, in)
}

func (s *Service) completeJSON(ctx context.Context, feature, system, user string, maxTokens int, out any) error {
	llmCtx, cancel := context.WithTimeout(ctx, s.cfg.LLMTimeout)
	defer cancel()
	resp, err := s.ai.Complete(llmCtx, llm.CompletionRequest{
		Feature: feature, SystemPrompt: system, UserPrompt: user,
		MaxTokens: maxTokens, Temperature: 0.3, JSONMode: true,
	})
	if err != nil {
		return fmt.Errorf("qbank: %s: %w", feature, err)
	}
	if err := json.Unmarshal([]byte(resp.Content), out); err != nil {
		return fmt.Errorf("qbank: %s: parse: %w", feature, err)
	}
	return nil
}

type JDInput struct {
	Title   string `json:"title"`
	Company string `json:"company"`
	JDText  string `json:"jd_text"`
}

type jdMap struct {
	Title     string      `json:"title"`
	Company   string      `json:"company"`
	Questions []SaveInput `json:"questions"`
}

func (s *Service) AnalyzeJD(ctx context.Context, userID string, orgID *string, in JDInput) (AnalysisDetail, error) {
	in.JDText, in.Title, in.Company = strings.TrimSpace(in.JDText), strings.TrimSpace(in.Title), strings.TrimSpace(in.Company)
	switch {
	case in.JDText == "" || runes(in.JDText) > maxJDRunes:
		return AnalysisDetail{}, fmt.Errorf("%w: jd_text must be 1-%d characters", ErrInvalid, maxJDRunes)
	case runes(in.Title) > 200 || runes(in.Company) > 120:
		return AnalysisDetail{}, fmt.Errorf("%w: title max 200, company max 120 characters", ErrInvalid)
	}
	if !s.ai.Available() {
		return AnalysisDetail{}, ErrAIUnavailable
	}
	n, err := s.repo.CountAnalysesToday(ctx, userID)
	if err != nil {
		return AnalysisDetail{}, err
	}
	if n >= maxAnalysesPerDay {
		return AnalysisDetail{}, ErrDailyLimit
	}
	topics, err := s.repo.Topics(ctx, userID)
	if err != nil {
		return AnalysisDetail{}, err
	}
	names := make([]string, len(topics))
	for i, t := range topics {
		names[i] = t.Topic
	}
	var m jdMap
	prompt := "Existing topics: " + strings.Join(names, ", ") + "\n\nJob description:\n" + llm.SanitizeTopic(in.JDText, maxJDPromptChars)
	if err := s.completeJSON(ctx, "qbank.analyzeJD", ai.JDQuestionMapSystemPrompt, prompt, 4096, &m); err != nil {
		return AnalysisDetail{}, err
	}
	if in.Title == "" {
		in.Title = knowledge.TruncateRunes(strings.TrimSpace(m.Title), 200)
	}
	if in.Title == "" {
		in.Title = "Untitled role"
	}
	if in.Company == "" {
		in.Company = knowledge.TruncateRunes(strings.TrimSpace(m.Company), 120)
	}

	var id string
	err = pgxTx(ctx, s.pool, func(db querier) error {
		if err := db.QueryRow(ctx, `INSERT INTO iq_jd_analyses (user_id, org_id, title, company, jd_text)
			VALUES ($1, $2, $3, $4, $5) RETURNING id`, userID, orgID, in.Title, in.Company, in.JDText).Scan(&id); err != nil {
			return fmt.Errorf("qbank: insert analysis: %w", err)
		}
		for i, q := range m.Questions {
			if i == maxJDQuestions {
				break
			}
			if q.clean() != nil {
				continue
			}
			res, err := save(ctx, db, userID, orgID, q)
			if errors.Is(err, ErrTooMany) {
				break
			}
			if err != nil {
				return err
			}
			kind := KindCreated
			if res.Duplicate {
				kind = KindMatched
			}
			if _, err := db.Exec(ctx, `INSERT INTO iq_jd_questions (analysis_id, question_id, kind) VALUES ($1, $2, $3)
				ON CONFLICT DO NOTHING`, id, res.Question.ID, kind); err != nil {
				return fmt.Errorf("qbank: link question: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return AnalysisDetail{}, err
	}
	return s.Analysis(ctx, userID, id)
}

func (s *Service) Analysis(ctx context.Context, userID, id string) (AnalysisDetail, error) {
	a, qs, err := s.repo.GetAnalysis(ctx, userID, id)
	if err != nil {
		return AnalysisDetail{}, err
	}
	return summarize(a, qs), nil
}

func summarize(a Analysis, qs []LinkedQuestion) AnalysisDetail {
	d := AnalysisDetail{Analysis: a, Questions: qs, Topics: []TopicStat{}, Gaps: []Gap{}}
	type acc struct {
		TopicStat
		sum, rank int
	}
	byTopic := map[string]*acc{}
	order := []string{}
	total := 0
	for _, q := range qs {
		if q.Kind == KindMatched {
			d.Matched++
		} else {
			d.Created++
		}
		total += q.Mastery
		t := byTopic[q.Topic]
		if t == nil {
			t = &acc{TopicStat: TopicStat{Topic: q.Topic}}
			byTopic[q.Topic] = t
			order = append(order, q.Topic)
		}
		t.Total++
		t.sum += q.Mastery
		if q.AttemptCount > 0 {
			t.Attempted++
		}
		if q.Status == StatusNeedsRevision {
			t.NeedsRevision++
		}
		t.rank = max(t.rank, slices.Index(importances, q.Importance))
	}
	if len(qs) > 0 {
		d.Readiness = total / len(qs)
	}
	for _, name := range order {
		t := byTopic[name]
		t.Mastery = t.sum / t.Total
		d.Topics = append(d.Topics, t.TopicStat)
	}
	gaps := slices.Clone(d.Topics)
	slices.SortStableFunc(gaps, func(x, y TopicStat) int { return x.Mastery - y.Mastery })
	for _, t := range gaps {
		if len(d.Gaps) == gapLimit || t.Mastery >= masteredScore {
			break
		}
		d.Gaps = append(d.Gaps, Gap{Topic: t.Topic, Coverage: t.Mastery, Missing: t.Total - t.Attempted,
			Importance: importances[max(0, byTopic[t.Topic].rank)]})
	}
	return d
}

func (s *Service) List(ctx context.Context, userID string, f ListFilter) ([]Question, error) {
	return s.repo.List(ctx, userID, f)
}

func (s *Service) Analyses(ctx context.Context, userID string) ([]Analysis, error) {
	return s.repo.ListAnalyses(ctx, userID, analysesLimit)
}

func (s *Service) Delete(ctx context.Context, userID, id string) error {
	return s.repo.Delete(ctx, userID, id)
}
