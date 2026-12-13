package qbank

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/knowledge"
	"github.com/mindforge/backend/internal/practice"
	"github.com/nayanjaiswal1/kit/llm"
)

const (
	masteredMastery = 75

	maxQuestionsPerUser = 5000
	maxAnalysesPerDay   = 5
	maxJDQuestions      = 30
	maxTakeaways        = 10
	maxTitleRunes       = 500
	maxAnswerRunes      = 40000
	maxAttemptRunes     = 20000
	maxCodeRunes        = 50000
	maxNotesRunes       = 20000
	maxJDRunes          = 10000
	maxJDPromptChars    = 6000
	maxIdemRunes        = 100
	priorityLimit       = 5
	relatedLimit        = 5
	attemptHistoryLimit = 50
	gapLimit            = 3
	hitQuality          = 2
)

var (
	ErrInvalid        = errors.New("qbank: invalid input")
	ErrTooMany        = errors.New("qbank: question limit reached")
	ErrDailyLimit     = errors.New("qbank: daily JD analysis limit reached")
	ErrDuplicateTitle = errors.New("qbank: another question already has this title")
	ErrAIUnavailable  = errors.New("qbank: AI provider not available")

	nonWord    = regexp.MustCompile(`[^\p{L}\p{N}]+`)
	copySuffix = regexp.MustCompile(`\s*\([1-9]\d?\)\s*$`)
)

func Fingerprint(title string) string {
	return strings.TrimSpace(nonWord.ReplaceAllString(strings.ToLower(copySuffix.ReplaceAllString(strings.TrimSpace(title), "")), " "))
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
	Subject    string   `json:"subject"`
	Title      string   `json:"title"`
	Answer     string   `json:"answer"`
	Takeaways  []string `json:"takeaways"`
	Importance string   `json:"importance"`
}

func runes(s string) int { return utf8.RuneCountInString(s) }

func cleanTakeaways(in []string) []string {
	out := []string{}
	for _, t := range in {
		if t = strings.TrimSpace(t); t != "" && runes(t) <= knowledge.MaxLabelRunes && len(out) < maxTakeaways && !slices.Contains(out, t) {
			out = append(out, t)
		}
	}
	return out
}

func (in *SaveInput) clean() error {
	in.Topic, in.Subject = strings.TrimSpace(in.Topic), strings.TrimSpace(in.Subject)
	in.Title, in.Answer = strings.TrimSpace(in.Title), strings.TrimSpace(in.Answer)
	if in.Importance == "" {
		in.Importance = "medium"
	}
	in.Takeaways = cleanTakeaways(in.Takeaways)
	switch {
	case in.Topic == "" || runes(in.Topic) > knowledge.MaxConceptRunes:
		return fmt.Errorf("%w: topic must be 1-%d characters", ErrInvalid, knowledge.MaxConceptRunes)
	case runes(in.Subject) > knowledge.MaxConceptRunes:
		return fmt.Errorf("%w: subject cannot exceed %d characters", ErrInvalid, knowledge.MaxConceptRunes)
	case in.Title == "" || runes(in.Title) > maxTitleRunes || Fingerprint(in.Title) == "":
		return fmt.Errorf("%w: title must be 1-%d characters with letters or digits", ErrInvalid, maxTitleRunes)
	case runes(in.Answer) > maxAnswerRunes:
		return fmt.Errorf("%w: answer cannot exceed %d characters", ErrInvalid, maxAnswerRunes)
	case !slices.Contains(importances, in.Importance):
		return fmt.Errorf("%w: importance must be one of %s", ErrInvalid, strings.Join(importances, ", "))
	}
	return nil
}

func (s *Service) inTx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("qbank: begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func lockUser(ctx context.Context, tx pgx.Tx, userID string) error {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('lq:' || $1))`, userID); err != nil {
		return fmt.Errorf("qbank: lock: %w", err)
	}
	return nil
}

func (s *Service) Save(ctx context.Context, userID string, orgID *string, in SaveInput) (SaveResult, error) {
	if err := in.clean(); err != nil {
		return SaveResult{}, err
	}
	var res SaveResult
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		var err error
		res, err = s.save(ctx, tx, userID, orgID, in)
		return err
	})
	return res, err
}

func (s *Service) save(ctx context.Context, tx pgx.Tx, userID string, orgID *string, in SaveInput) (SaveResult, error) {
	fp := Fingerprint(in.Title)
	id, err := findMatch(ctx, tx, userID, fp, in.Title)
	switch {
	case err == nil:
		if err := mergeInto(ctx, tx, userID, id, in); err != nil {
			return SaveResult{}, err
		}
		q, err := get(ctx, tx, userID, id)
		return SaveResult{Question: q, Duplicate: true}, err
	case !errors.Is(err, ErrNotFound):
		return SaveResult{}, err
	}
	n, err := countQuestions(ctx, tx, userID)
	if err != nil {
		return SaveResult{}, fmt.Errorf("qbank: count: %w", err)
	}
	if n >= maxQuestionsPerUser {
		return SaveResult{}, ErrTooMany
	}
	concept, point, err := s.know.LinkPoint(ctx, tx, userID, in.Topic, in.Subject, in.Title)
	if err != nil {
		return SaveResult{}, mapKnowledgeErr(err)
	}
	if id, err = insertQuestion(ctx, tx, userID, orgID, concept, point, fp, in); err != nil {
		return SaveResult{}, err
	}
	q, err := get(ctx, tx, userID, id)
	return SaveResult{Question: q}, err
}

func mapKnowledgeErr(err error) error {
	if errors.Is(err, knowledge.ErrInvalid) {
		return fmt.Errorf("%w: %s", ErrInvalid, strings.TrimPrefix(err.Error(), knowledge.ErrInvalid.Error()+": "))
	}
	return err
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
		if t == "" || runes(t) > knowledge.MaxConceptRunes {
			return Question{}, fmt.Errorf("%w: topic must be 1-%d characters", ErrInvalid, knowledge.MaxConceptRunes)
		}
		p.Topic = &t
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
		t := cleanTakeaways(*p.Takeaways)
		p.Takeaways = &t
	}
	var out Question
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		cur, err := get(ctx, tx, userID, id)
		if err != nil {
			return err
		}
		var concept, point *string
		if p.Topic != nil && !strings.EqualFold(*p.Topic, cur.Concept) {
			title := cur.Title
			if p.Title != nil {
				title = *p.Title
			}
			c, pt, err := s.know.LinkPoint(ctx, tx, userID, *p.Topic, "", title)
			if err != nil {
				return mapKnowledgeErr(err)
			}
			concept, point = &c, &pt
		}
		if err := update(ctx, tx, userID, id, p, fp, concept, point); err != nil {
			return err
		}
		out, err = get(ctx, tx, userID, id)
		return err
	})
	return out, err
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
	if o.Priority, err = s.repo.Priority(ctx, userID, priorityLimit); err != nil {
		return Overview{}, err
	}
	jds, err := s.repo.ListAnalyses(ctx, userID, 1)
	if err != nil {
		return Overview{}, err
	}
	if len(jds) > 0 {
		o.LatestJD = &jds[0]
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

func (in *AttemptInput) clean() error {
	in.Answer, in.Feedback = strings.TrimSpace(in.Answer), strings.TrimSpace(in.Feedback)
	in.Gaps = cleanTakeaways(in.Gaps)
	switch {
	case runes(in.Answer) > maxAttemptRunes:
		return fmt.Errorf("%w: answer cannot exceed %d characters", ErrInvalid, maxAttemptRunes)
	case in.Answer == "" && in.Source != SourceSelf:
		return fmt.Errorf("%w: answer is required", ErrInvalid)
	case in.Code != nil && runes(*in.Code) > maxCodeRunes:
		return fmt.Errorf("%w: code cannot exceed %d characters", ErrInvalid, maxCodeRunes)
	case !slices.Contains(sources, in.Source):
		return fmt.Errorf("%w: source must be one of %s", ErrInvalid, strings.Join(sources, ", "))
	case in.Source != SourceApp && in.Score == nil:
		return fmt.Errorf("%w: score 0-100 is required", ErrInvalid)
	case in.Score != nil && (*in.Score < 0 || *in.Score > 100):
		return fmt.Errorf("%w: score must be 0-100", ErrInvalid)
	case runes(in.IdemKey) > maxIdemRunes:
		return fmt.Errorf("%w: idem_key cannot exceed %d characters", ErrInvalid, maxIdemRunes)
	}
	return nil
}

func knowledgeSource(a Attempt) string {
	switch {
	case a.Source == SourceApp:
		return knowledge.SourcePractice
	case a.Source == SourceSelf:
		return knowledge.SourceManual
	case a.Source == SourceClaudeCode && a.Code != nil:
		return knowledge.SourceCoding
	default:
		return knowledge.SourceMCP
	}
}

func (s *Service) Attempt(ctx context.Context, userID, questionID string, in AttemptInput) (Question, Attempt, error) {
	if err := in.clean(); err != nil {
		return Question{}, Attempt{}, err
	}
	q, err := s.repo.Get(ctx, userID, questionID)
	if err != nil {
		return Question{}, Attempt{}, err
	}
	a := Attempt{Answer: in.Answer, Code: in.Code, Feedback: in.Feedback, Gaps: in.Gaps, Source: in.Source}
	if in.Score != nil {
		a.Score = *in.Score
	} else if a, err = s.grade(ctx, q, a); err != nil {
		return Question{}, Attempt{}, err
	}
	var idem *string
	if in.IdemKey != "" {
		idem = &in.IdemKey
	}
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		quality := knowledge.QualityFromScore(a.Score)
		outcome := knowledge.OutcomeMiss
		if quality >= hitQuality {
			outcome = knowledge.OutcomeHit
		}
		rec := knowledge.RecordInput{
			UserID: userID, Concept: q.Concept, Point: knowledge.TruncateRunes(q.Title, knowledge.MaxLabelRunes), PointKey: q.PointKey,
			Cluster: q.Subject, Outcome: outcome, Level: min(q.Level, knowledge.LevelMax), Quality: quality,
			Source: knowledgeSource(a), QFP: knowledge.Fingerprint(q.Title),
		}
		if idem != nil {
			rec.IdemKey = "lq:" + *idem
		}
		if outcome == knowledge.OutcomeMiss && len(a.Gaps) > 0 {
			rec.ErrSig = a.Gaps[0]
		}
		res, err := s.know.RecordTx(ctx, tx, rec)
		if err != nil {
			return mapKnowledgeErr(err)
		}
		a, _, err = insertAttempt(ctx, tx, userID, q.ID, res.AttemptID, a, idem)
		return err
	})
	if err != nil {
		return Question{}, Attempt{}, err
	}
	q, err = s.repo.Get(ctx, userID, questionID)
	return q, a, err
}

func (s *Service) grade(ctx context.Context, q Question, a Attempt) (Attempt, error) {
	if !s.ai.Available() {
		return Attempt{}, ErrAIUnavailable
	}
	llmCtx, cancel := context.WithTimeout(ctx, s.cfg.LLMTimeout)
	defer cancel()
	fb, err := s.practice.ReviewAnswer(llmCtx, q.Title, a.Answer, practice.CategoryTechnical)
	if err != nil {
		return Attempt{}, fmt.Errorf("qbank: grade attempt: %w", err)
	}
	outOf := fb.MaxScore
	if outOf <= 0 {
		outOf = 10
	}
	a.Score = min(100, max(0, fb.Score*100/outOf))
	a.Feedback = strings.Join(fb.Strengths, "\n")
	a.Gaps = cleanTakeaways(fb.Gaps)
	return a, nil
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
		"Topic: "+q.Concept+"\nQuestion: "+llm.SanitizeTopic(q.Title, maxTitleRunes), 3000, &g); err != nil {
		return Question{}, err
	}
	in := SaveInput{Topic: q.Concept, Title: q.Title, Answer: g.Answer, Takeaways: g.Takeaways, Importance: q.Importance}
	if err := in.clean(); err != nil || in.Answer == "" {
		return Question{}, fmt.Errorf("qbank: AI returned an unusable answer")
	}
	if err := mergeInto(ctx, s.pool, userID, id, in); err != nil {
		return Question{}, err
	}
	return s.repo.Get(ctx, userID, id)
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
		names[i] = t.Concept
	}
	var m jdMap
	prompt := "Existing topics: " + strings.Join(names, ", ") + "\n\nJob description:\n" + llm.SanitizeTopic(in.JDText, maxJDPromptChars)
	if err := s.completeJSON(ctx, "qbank.analyzeJD", ai.JDQuestionMapSystemPrompt, prompt, 4096, &m); err != nil {
		return AnalysisDetail{}, err
	}
	in.Title = cmp.Or(in.Title, knowledge.TruncateRunes(strings.TrimSpace(m.Title), 200), "Untitled role")
	in.Company = cmp.Or(in.Company, knowledge.TruncateRunes(strings.TrimSpace(m.Company), 120))

	var id string
	err = s.inTx(ctx, func(tx pgx.Tx) error {
		if err := lockUser(ctx, tx, userID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO learning_jd_analyses (user_id, org_id, title, company, jd_text)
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
			res, err := s.save(ctx, tx, userID, orgID, q)
			if errors.Is(err, ErrTooMany) {
				break
			}
			if errors.Is(err, ErrInvalid) {
				continue
			}
			if err != nil {
				return err
			}
			kind := KindCreated
			if res.Duplicate {
				kind = KindMatched
			}
			if _, err := tx.Exec(ctx, `INSERT INTO learning_jd_questions (analysis_id, question_id, kind) VALUES ($1, $2, $3)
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

func importanceRankOf(i string) int { return slices.Index(importances, i) }

func summarize(a Analysis, qs []LinkedQuestion) AnalysisDetail {
	slices.SortStableFunc(qs, func(x, y LinkedQuestion) int {
		return cmp.Or(importanceRankOf(y.Importance)-importanceRankOf(x.Importance), x.Mastery-y.Mastery)
	})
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
		t := byTopic[q.Concept]
		if t == nil {
			t = &acc{TopicStat: TopicStat{Concept: q.Concept, Subject: q.Subject}, rank: -1}
			byTopic[q.Concept] = t
			order = append(order, q.Concept)
		}
		t.Total++
		t.sum += q.Mastery
		if q.Status != knowledge.StatusNew {
			t.Attempted++
		}
		if q.Status == knowledge.StatusGap || q.Status == knowledge.StatusStuck {
			t.Weak++
		}
		t.rank = max(t.rank, importanceRankOf(q.Importance))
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
	slices.SortStableFunc(gaps, func(x, y TopicStat) int {
		return cmp.Or(byTopic[y.Concept].rank-byTopic[x.Concept].rank, x.Mastery-y.Mastery)
	})
	for _, t := range gaps {
		if len(d.Gaps) == gapLimit {
			break
		}
		if t.Mastery >= masteredMastery {
			continue
		}
		d.Gaps = append(d.Gaps, Gap{Concept: t.Concept, Coverage: t.Mastery, Missing: t.Total - t.Attempted,
			Importance: importances[max(0, byTopic[t.Concept].rank)]})
	}
	return d
}

func (s *Service) List(ctx context.Context, userID string, f ListFilter) ([]Question, error) {
	if f.State != "" && !slices.Contains(states, f.State) {
		return nil, fmt.Errorf("%w: state must be one of %s", ErrInvalid, strings.Join(states, ", "))
	}
	return s.repo.List(ctx, userID, f)
}

func (s *Service) Analyses(ctx context.Context, userID string) ([]Analysis, error) {
	return s.repo.ListAnalyses(ctx, userID, analysesLimit)
}

func (s *Service) Delete(ctx context.Context, userID, id string) error {
	return s.repo.Delete(ctx, userID, id)
}
