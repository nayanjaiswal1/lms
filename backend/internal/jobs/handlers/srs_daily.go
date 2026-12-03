package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/activity"
	"github.com/mindforge/backend/internal/ai"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/features"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/srs"
)

const (
	// srsDailyHourLocal is the student's local hour new cards are created at,
	// so they are waiting when the day starts.
	srsDailyHourLocal = 5
	// srsDailyLookbackDays is how far back "what they studied" reaches; more
	// than one day so a quiet day still has material.
	srsDailyLookbackDays = 3
	// srsDailyActivityLimit caps the study entries sent to the AI.
	srsDailyActivityLimit = 40
	srsDailyMaxTokens     = 1500
)

// SRSDailyUserPayload is the JSON payload for srs.daily_cards_user jobs.
type SRSDailyUserPayload struct {
	UserID   string    `json:"user_id"`
	OrgID    string    `json:"org_id"`
	Date     string    `json:"date"`      // YYYY-MM-DD, the user's local date
	DayStart time.Time `json:"day_start"` // local midnight of Date
}

// SRSDailyFanoutHandler enqueues one srs.daily_cards_user job per
// flashcards-entitled user whose local clock reads srsDailyHourLocal.
// Registered on an hourly cron, like DigestNightlyHandler.
type SRSDailyFanoutHandler struct {
	pool     *pgxpool.Pool
	features *features.Repo
}

func NewSRSDailyFanoutHandler(pool *pgxpool.Pool) *SRSDailyFanoutHandler {
	return &SRSDailyFanoutHandler{pool: pool, features: features.NewRepo(pool)}
}

func (h *SRSDailyFanoutHandler) Handle(ctx context.Context, _ jobs.Job) error {
	users, err := h.features.EntitledUserIDs(ctx, "flashcards")
	if err != nil {
		return fmt.Errorf("handlers.srs_daily: entitled users: %w", err)
	}

	now := time.Now().UTC()
	enqueued := 0
	for _, u := range users {
		loc, err := time.LoadLocation(u.Timezone)
		if err != nil {
			loc = time.UTC
		}
		local := now.In(loc)
		if local.Hour() != srsDailyHourLocal {
			continue
		}

		date := local.Format("2006-01-02")
		payload, err := json.Marshal(SRSDailyUserPayload{
			UserID: u.UserID, OrgID: u.OrgID, Date: date,
			DayStart: time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc),
		})
		if err != nil {
			return fmt.Errorf("handlers.srs_daily: marshal payload (user %s): %w", u.UserID, err)
		}
		// Deduped on "srs_daily:{date}:{user}" so a re-run fan-out never
		// double-enqueues the same user's same day.
		tag, err := h.pool.Exec(ctx,
			`INSERT INTO jobs (handler, status, priority, payload, idempotency_key)
			 VALUES ($1, 'queued', $2, $3, $4)
			 ON CONFLICT (idempotency_key) DO NOTHING`,
			HandlerSRSDailyUser, jobs.PriorityBackground, payload, fmt.Sprintf("srs_daily:%s:%s", date, u.UserID))
		if err != nil {
			return fmt.Errorf("handlers.srs_daily: enqueue (user %s): %w", u.UserID, err)
		}
		enqueued += int(tag.RowsAffected())
	}

	slog.InfoContext(ctx, "handlers.srs_daily: jobs enqueued", "enqueued", enqueued, "entitled_users", len(users))
	return nil
}

// SRSDailyUserHandler creates one student's cards for one day: reads what they
// studied, makes at most one AI call, and stores the batch.
type SRSDailyUserHandler struct {
	srs      *srs.Repo
	activity *activity.Repo
	ai       ai.LLMProvider
	cfg      *config.Config
}

func NewSRSDailyUserHandler(pool *pgxpool.Pool, aiProvider ai.LLMProvider, cfg *config.Config) *SRSDailyUserHandler {
	return &SRSDailyUserHandler{srs: srs.NewRepo(pool), activity: activity.NewRepo(pool), ai: aiProvider, cfg: cfg}
}

func (h *SRSDailyUserHandler) Handle(ctx context.Context, job jobs.Job) error {
	var p SRSDailyUserPayload
	if err := json.Unmarshal(job.Payload, &p); err != nil {
		return fmt.Errorf("handlers.srs_daily_user: unmarshal payload: %w", err)
	}
	if p.UserID == "" || p.OrgID == "" || p.DayStart.IsZero() {
		return fmt.Errorf("handlers.srs_daily_user: payload missing user_id/org_id/day_start")
	}

	// AI is called once per day: a retry after the cards were stored stops here.
	already, err := h.srs.CountBySourceSince(ctx, p.UserID, srs.SourceAIDaily, p.DayStart)
	if err != nil {
		return fmt.Errorf("handlers.srs_daily_user: already generated (user %s): %w", p.UserID, err)
	}
	if already > 0 {
		return nil
	}
	if !h.ai.Available() {
		slog.InfoContext(ctx, "handlers.srs_daily_user: AI provider not available, skipping", "user_id", p.UserID)
		return nil
	}

	studied, err := h.studied(ctx, p)
	if err != nil {
		return err
	}
	if len(studied) == 0 {
		return nil // nothing studied recently, nothing to make cards from
	}

	existing, err := h.srs.RecentFronts(ctx, p.UserID, srs.DailyDedupeWindow)
	if err != nil {
		return fmt.Errorf("handlers.srs_daily_user: recent fronts (user %s): %w", p.UserID, err)
	}

	llmCtx, cancel := context.WithTimeout(ctx, h.cfg.LLMTimeout)
	defer cancel()
	resp, err := h.ai.Complete(llmCtx, ai.CompletionRequest{
		Feature:      "srs.daily",
		SystemPrompt: ai.DailyCardsSystemPrompt,
		UserPrompt:   srs.DailyPromptContext(studied, existing),
		MaxTokens:    srsDailyMaxTokens,
		Temperature:  0.6,
		JSONMode:     true,
	})
	if err != nil {
		return fmt.Errorf("handlers.srs_daily_user: AI call (user %s): %w", p.UserID, err)
	}

	cards, err := srs.ParseDailyCards(resp.Content, existing)
	if err != nil {
		return fmt.Errorf("handlers.srs_daily_user: user %s: %w", p.UserID, err)
	}
	if len(cards) == 0 {
		return fmt.Errorf("handlers.srs_daily_user: AI returned no usable cards (user %s)", p.UserID)
	}
	if err := h.srs.CreateCards(ctx, p.UserID, cards); err != nil {
		return fmt.Errorf("handlers.srs_daily_user: store cards (user %s): %w", p.UserID, err)
	}

	slog.InfoContext(ctx, "handlers.srs_daily_user: cards created",
		"user_id", p.UserID, "cards", len(cards), "model", resp.Model)
	return nil
}

// studied lists the user's recent non-review activity as "title: summary"
// lines — the material the cards are written from.
func (h *SRSDailyUserHandler) studied(ctx context.Context, p SRSDailyUserPayload) ([]string, error) {
	entries, err := h.activity.ListWindow(ctx, p.UserID, p.OrgID,
		p.DayStart.AddDate(0, 0, -srsDailyLookbackDays), p.DayStart, srsDailyActivityLimit)
	if err != nil {
		return nil, fmt.Errorf("handlers.srs_daily_user: activity (user %s): %w", p.UserID, err)
	}

	out := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.Kind == activity.KindCardReviewed {
			continue
		}
		line := e.Title
		if e.Summary != "" {
			line += ": " + e.Summary
		}
		out = append(out, ai.SanitizeAnswer(line))
	}
	return out, nil
}
