package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/digest"
	"github.com/mindforge/backend/internal/features"
	"github.com/mindforge/backend/internal/jobs"
)

const digestSendHourLocal = 21

const digestQuietLookbackDays = 7

type DigestNightlyHandler struct {
	pool     *pgxpool.Pool
	features *features.Repo
	digest   *digest.Repo
}

func NewDigestNightlyHandler(pool *pgxpool.Pool) *DigestNightlyHandler {
	return &DigestNightlyHandler{
		pool:     pool,
		features: features.NewRepo(pool),
		digest:   digest.NewRepo(pool),
	}
}

func (h *DigestNightlyHandler) Handle(ctx context.Context, _ jobs.Job) error {
	users, err := h.features.EntitledUserIDs(ctx, "revision_digest")
	if err != nil {
		return fmt.Errorf("handlers.digest_nightly: entitled users: %w", err)
	}
	if len(users) == 0 {
		return nil
	}

	now := time.Now().UTC()
	enqueued := 0

	for _, u := range users {
		if optedOut(u.Notifications, notifKeyRevisionDigest) {
			continue
		}

		loc, err := time.LoadLocation(u.Timezone)
		if err != nil {
			loc = time.UTC
		}
		local := now.In(loc)
		if local.Hour() != digestSendHourLocal {
			continue
		}

		alreadySent, err := h.digest.AlreadySent(ctx, u.UserID, local)
		if err != nil {
			return fmt.Errorf("handlers.digest_nightly: already sent check (user %s): %w", u.UserID, err)
		}
		if alreadySent {
			continue
		}

		dayStart := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, loc)
		hasActivityToday, err := h.digest.HasActivity(ctx, u.UserID, u.OrgID, dayStart, local)
		if err != nil {
			return fmt.Errorf("handlers.digest_nightly: activity check (user %s): %w", u.UserID, err)
		}
		hasDueCards, err := h.digest.HasDueCards(ctx, u.UserID)
		if err != nil {
			return fmt.Errorf("handlers.digest_nightly: due cards check (user %s): %w", u.UserID, err)
		}

		anchor, err := h.digest.AnchorDate(ctx, u.UserID)
		if err != nil {
			return fmt.Errorf("handlers.digest_nightly: anchor date (user %s): %w", u.UserID, err)
		}
		due := digest.DueCadences(anchor, local)

		worthSending := hasActivityToday || hasDueCards
		if !worthSending {
			worthSending, err = h.quietDayWorthSending(ctx, u, dayStart, local)
			if err != nil {
				return err
			}
		}
		cadences := digest.MergeCadences(worthSending, due)
		if !digest.ShouldSend(cadences) {
			continue
		}

		count, err := h.enqueue(ctx, u, local.Format("2006-01-02"), cadences)
		if err != nil {
			return fmt.Errorf("handlers.digest_nightly: enqueue (user %s): %w", u.UserID, err)
		}
		enqueued += count
	}

	slog.InfoContext(ctx, "handlers.digest_nightly: digest.user jobs enqueued",
		"enqueued", enqueued, "entitled_users", len(users))
	return nil
}

func (h *DigestNightlyHandler) quietDayWorthSending(ctx context.Context, u features.EntitledUser, dayStart, local time.Time) (bool, error) {
	recent, err := h.digest.HasActivity(ctx, u.UserID, u.OrgID, dayStart.AddDate(0, 0, -digestQuietLookbackDays), local)
	if err != nil {
		return false, fmt.Errorf("handlers.digest_nightly: recent activity check (user %s): %w", u.UserID, err)
	}
	if !recent {
		return false, nil
	}
	planned, err := h.digest.HasPlanTomorrow(ctx, u.UserID, u.OrgID, local, local.Location())
	if err != nil {
		return false, fmt.Errorf("handlers.digest_nightly: plan check (user %s): %w", u.UserID, err)
	}
	return planned, nil
}

func (h *DigestNightlyHandler) enqueue(ctx context.Context, u features.EntitledUser, localDate string, cadences []digest.Cadence) (int, error) {
	cadenceStrs := make([]string, len(cadences))
	for i, c := range cadences {
		cadenceStrs[i] = string(c)
	}
	payload, err := json.Marshal(DigestUserPayload{
		UserID: u.UserID, OrgID: u.OrgID, DigestDate: localDate, Cadences: cadenceStrs, Timezone: u.Timezone,
	})
	if err != nil {
		return 0, fmt.Errorf("marshal payload for user %s: %w", u.UserID, err)
	}

	idemKey := fmt.Sprintf("revision_digest:%s:%s", localDate, u.UserID)
	tag, err := h.pool.Exec(ctx,
		`INSERT INTO jobs (handler, status, priority, payload, idempotency_key)
		 VALUES ($1, 'queued', $2, $3, $4)
		 ON CONFLICT (idempotency_key) DO NOTHING`,
		HandlerDigestUser, jobs.PriorityNormal, payload, idemKey,
	)
	if err != nil {
		return 0, fmt.Errorf("insert digest.user job for user %s: %w", u.UserID, err)
	}
	return int(tag.RowsAffected()), nil
}

const (
	notifKeyRevisionDigest = "revision_digest"
	notifKeyWeeklyRecap    = "weekly_recap"
)

func optedOut(notifications map[string]any, key string) bool {
	v, ok := notifications[key]
	if !ok {
		return false
	}
	enabled, ok := v.(bool)
	return ok && !enabled
}
