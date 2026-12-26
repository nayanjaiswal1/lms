package sessions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/mindforge/backend/internal/coupons"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/billing"
)

var (
	ErrNotFound = errors.New("sessions: not found")

	ErrForbidden = errors.New("sessions: forbidden")

	ErrInvalid = errors.New("sessions: invalid input")

	ErrSlotTaken = errors.New("sessions: slot no longer available")

	ErrInsufficientCredits = errors.New("sessions: insufficient session credits")

	ErrBookingDisabled = errors.New("sessions: booking is disabled for this organization")

	ErrTooManyUpcoming = errors.New("sessions: too many upcoming sessions")

	ErrPackSold = errors.New("sessions: pack has purchases")

	ErrFreePackClaimed = errors.New("sessions: free pack already claimed")
)

func exclusionViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && (pgErr.Code == "23P01" || pgErr.Code == "40P01")
}

func uniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

type Repo struct {
	pool    *pgxpool.Pool
	billing *billing.Service
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) tx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("sessions: begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("sessions: commit tx: %w", err)
	}
	return nil
}

func (r *Repo) GetConfig(ctx context.Context, orgID string) (Config, error) {
	cfg := DefaultConfig(orgID)

	var raw []byte
	err := r.pool.QueryRow(ctx,
		`SELECT COALESCE(session_booking, '{}'::jsonb) FROM org_settings WHERE org_id = $1`,
		orgID,
	).Scan(&raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return cfg, nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("sessions: get config: %w", err)
	}

	type sessionBookingJSON struct {
		Enabled               *bool  `json:"enabled"`
		RequireCredits        *bool  `json:"require_credits"`
		CancelCutoffHours     *int   `json:"cancel_cutoff_hours"`
		MinNoticeHours        *int   `json:"min_notice_hours"`
		BookingHorizonDays    *int   `json:"booking_horizon_days"`
		MaxUpcomingPerStudent *int   `json:"max_upcoming_per_student"`
		DefaultDuration       *int   `json:"default_duration_minutes"`
		MeetingURL            string `json:"meeting_url"`
		PaymentNote           string `json:"payment_note"`
	}

	var parsed sessionBookingJSON
	if len(raw) > 2 {
		if err := json.Unmarshal(raw, &parsed); err != nil {
			return Config{}, fmt.Errorf("sessions: unmarshal session booking config: %w", err)
		}
	}

	if parsed.Enabled != nil {
		cfg.Enabled = *parsed.Enabled
	}
	if parsed.RequireCredits != nil {
		cfg.RequireCredits = *parsed.RequireCredits
	}
	if parsed.CancelCutoffHours != nil {
		cfg.CancelCutoffHours = *parsed.CancelCutoffHours
	}
	if parsed.MinNoticeHours != nil {
		cfg.MinNoticeHours = *parsed.MinNoticeHours
	}
	if parsed.BookingHorizonDays != nil {
		cfg.BookingHorizonDays = *parsed.BookingHorizonDays
	}
	if parsed.MaxUpcomingPerStudent != nil {
		cfg.MaxUpcomingPerStudent = *parsed.MaxUpcomingPerStudent
	}
	if parsed.DefaultDuration != nil {
		cfg.DefaultDuration = *parsed.DefaultDuration
	}
	cfg.MeetingURL, cfg.PaymentNote = parsed.MeetingURL, parsed.PaymentNote

	return cfg, nil
}

func (r *Repo) UpsertConfig(ctx context.Context, c Config) (Config, error) {
	cfgJSON, err := json.Marshal(map[string]interface{}{
		"enabled":                  c.Enabled,
		"require_credits":          c.RequireCredits,
		"cancel_cutoff_hours":      c.CancelCutoffHours,
		"min_notice_hours":         c.MinNoticeHours,
		"booking_horizon_days":     c.BookingHorizonDays,
		"max_upcoming_per_student": c.MaxUpcomingPerStudent,
		"default_duration_minutes": c.DefaultDuration,
		"meeting_url":              c.MeetingURL,
		"payment_note":             c.PaymentNote,
	})
	if err != nil {
		return Config{}, fmt.Errorf("sessions: marshal config: %w", err)
	}

	err = r.pool.QueryRow(ctx,
		`INSERT INTO org_settings (org_id, session_booking, updated_at)
		 VALUES ($1, $2::jsonb, now())
		 ON CONFLICT (org_id) DO UPDATE SET session_booking = EXCLUDED.session_booking, updated_at = now()
		 RETURNING updated_at`,
		c.OrgID, string(cfgJSON),
	).Scan(&c.UpdatedAt)
	if err != nil {
		return Config{}, fmt.Errorf("sessions: upsert config: %w", err)
	}
	return c, nil
}

func (r *Repo) ListRules(ctx context.Context, orgID, mentorID string) ([]AvailabilityRule, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, org_id, mentor_id, weekday, start_minute, end_minute,
		        slot_minutes, timezone, active, created_at, updated_at
		   FROM mentor_availability_rules
		  WHERE org_id = $1 AND mentor_id = $2
		  ORDER BY weekday, start_minute`,
		orgID, mentorID,
	)
	if err != nil {
		return nil, fmt.Errorf("sessions: list rules: %w", err)
	}
	defer rows.Close()

	out := []AvailabilityRule{}
	for rows.Next() {
		var a AvailabilityRule
		if err := rows.Scan(&a.ID, &a.OrgID, &a.MentorID, &a.Weekday, &a.StartMinute, &a.EndMinute,
			&a.SlotMinutes, &a.Timezone, &a.Active, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, fmt.Errorf("sessions: scan rule: %w", err)
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *Repo) ReplaceRules(ctx context.Context, orgID, mentorID string, rules []AvailabilityRule) ([]AvailabilityRule, error) {
	err := r.tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`DELETE FROM mentor_availability_rules WHERE org_id = $1 AND mentor_id = $2`,
			orgID, mentorID,
		); err != nil {
			return fmt.Errorf("sessions: clear rules: %w", err)
		}
		for _, rule := range rules {
			if _, err := tx.Exec(ctx,
				`INSERT INTO mentor_availability_rules
				   (org_id, mentor_id, weekday, start_minute, end_minute, slot_minutes, timezone, active)
				 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
				orgID, mentorID, rule.Weekday, rule.StartMinute, rule.EndMinute,
				rule.SlotMinutes, rule.Timezone, rule.Active,
			); err != nil {
				return fmt.Errorf("sessions: insert rule: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return r.ListRules(ctx, orgID, mentorID)
}

func (r *Repo) ListExceptions(ctx context.Context, orgID, mentorID string, from time.Time, to *time.Time) ([]AvailabilityException, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, org_id, mentor_id, to_char(on_date, 'YYYY-MM-DD'), start_minute, end_minute,
		        is_blocked, slot_minutes, timezone, note, created_at
		   FROM mentor_availability_exceptions
		  WHERE org_id = $1 AND mentor_id = $2
		    AND on_date >= ($3::timestamptz - interval '1 day')::date
		    AND ($4::timestamptz IS NULL OR on_date <= ($4::timestamptz + interval '1 day')::date)
		  ORDER BY on_date, start_minute NULLS FIRST`,
		orgID, mentorID, from, to,
	)
	if err != nil {
		return nil, fmt.Errorf("sessions: list exceptions: %w", err)
	}
	defer rows.Close()

	out := []AvailabilityException{}
	for rows.Next() {
		var e AvailabilityException
		if err := rows.Scan(&e.ID, &e.OrgID, &e.MentorID, &e.OnDate, &e.StartMinute, &e.EndMinute,
			&e.IsBlocked, &e.SlotMinutes, &e.Timezone, &e.Note, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("sessions: scan exception: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repo) CreateException(ctx context.Context, e AvailabilityException) (AvailabilityException, error) {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO mentor_availability_exceptions
		   (org_id, mentor_id, on_date, start_minute, end_minute, is_blocked, slot_minutes, timezone, note)
		 VALUES ($1, $2, $3::date, $4, $5, $6, $7, $8, $9)
		 RETURNING id, created_at`,
		e.OrgID, e.MentorID, e.OnDate, e.StartMinute, e.EndMinute, e.IsBlocked, e.SlotMinutes, e.Timezone, e.Note,
	).Scan(&e.ID, &e.CreatedAt)
	if err != nil {
		return AvailabilityException{}, fmt.Errorf("sessions: create exception: %w", err)
	}
	return e, nil
}

func (r *Repo) DeleteException(ctx context.Context, orgID, mentorID, id string) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM mentor_availability_exceptions WHERE id = $1 AND org_id = $2 AND mentor_id = $3`,
		id, orgID, mentorID,
	)
	if err != nil {
		return fmt.Errorf("sessions: delete exception: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) BusyRanges(ctx context.Context, orgID, mentorID string, from, to time.Time) ([]timeRange, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT starts_at, ends_at
		   FROM mentor_sessions
		  WHERE org_id = $1 AND mentor_id = $2 AND status = 'scheduled'
		    AND starts_at < $4 AND ends_at > $3`,
		orgID, mentorID, from, to,
	)
	if err != nil {
		return nil, fmt.Errorf("sessions: busy ranges: %w", err)
	}
	defer rows.Close()

	out := []timeRange{}
	for rows.Next() {
		var tr timeRange
		if err := rows.Scan(&tr.Start, &tr.End); err != nil {
			return nil, fmt.Errorf("sessions: scan busy range: %w", err)
		}
		out = append(out, tr)
	}
	return out, rows.Err()
}

func (r *Repo) lockUserCredits(ctx context.Context, tx pgx.Tx, orgID, userID string) error {
	if _, err := tx.Exec(ctx,
		`SELECT pg_advisory_xact_lock(hashtextextended($1 || ':' || $2, 0))`,
		userID, orgID,
	); err != nil {
		return fmt.Errorf("sessions: lock credits: %w", err)
	}
	return nil
}

func (r *Repo) CreditBalance(ctx context.Context, orgID, userID string) (int, error) {
	var balance int
	err := r.pool.QueryRow(ctx,
		`SELECT COALESCE(SUM(delta), 0) FROM session_credit_ledger WHERE org_id = $1 AND user_id = $2`,
		orgID, userID,
	).Scan(&balance)
	if err != nil {
		return 0, fmt.Errorf("sessions: credit balance: %w", err)
	}
	return balance, nil
}

func (r *Repo) creditBalanceTx(ctx context.Context, tx pgx.Tx, orgID, userID string) (int, error) {
	var balance int
	err := tx.QueryRow(ctx,
		`SELECT COALESCE(SUM(delta), 0) FROM session_credit_ledger WHERE org_id = $1 AND user_id = $2`,
		orgID, userID,
	).Scan(&balance)
	if err != nil {
		return 0, fmt.Errorf("sessions: credit balance: %w", err)
	}
	return balance, nil
}

func (r *Repo) insertLedgerTx(ctx context.Context, tx pgx.Tx, orgID, userID string, delta int, reason string, sessionID, purchaseID, note, createdBy *string) (bool, error) {
	_, err := tx.Exec(ctx,
		`INSERT INTO session_credit_ledger
		   (org_id, user_id, delta, reason, session_id, purchase_id, note, created_by)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		orgID, userID, delta, reason, sessionID, purchaseID, note, createdBy,
	)
	if uniqueViolation(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("sessions: insert ledger: %w", err)
	}
	return true, nil
}

func (r *Repo) GrantCredits(ctx context.Context, orgID, userID string, delta int, note, actorID string) (int, error) {
	reason := ReasonAdminGrant
	if delta < 0 {
		reason = ReasonAdminRevoke
	}
	var balance int
	err := r.tx(ctx, func(tx pgx.Tx) error {
		if err := r.lockUserCredits(ctx, tx, orgID, userID); err != nil {
			return err
		}
		current, err := r.creditBalanceTx(ctx, tx, orgID, userID)
		if err != nil {
			return err
		}

		if current+delta < 0 {
			return fmt.Errorf("%w: cannot revoke more credits than the balance of %d", ErrInvalid, current)
		}
		var notePtr *string
		if note != "" {
			notePtr = &note
		}
		if _, err := r.insertLedgerTx(ctx, tx, orgID, userID, delta, reason, nil, nil, notePtr, &actorID); err != nil {
			return err
		}
		balance = current + delta
		return nil
	})
	return balance, err
}

func (r *Repo) RecordPayment(ctx context.Context, orgID, userID string, credits, amountCents int, currency string, note *string, actorID string) (int, error) {
	var balance int
	err := r.tx(ctx, func(tx pgx.Tx) error {
		if err := r.lockUserCredits(ctx, tx, orgID, userID); err != nil {
			return err
		}
		current, err := r.creditBalanceTx(ctx, tx, orgID, userID)
		if err != nil {
			return err
		}
		var paid int
		if err := tx.QueryRow(ctx,
			`SELECT COALESCE(SUM(amount_cents), 0) FROM session_credit_ledger WHERE org_id = $1 AND user_id = $2 AND currency = $3`,
			orgID, userID, currency).Scan(&paid); err != nil {
			return fmt.Errorf("sessions: total paid: %w", err)
		}
		if current+credits < 0 {
			return fmt.Errorf("%w: this student has only %d classes left to take back", ErrInvalid, current)
		}
		if paid+amountCents < 0 {
			return fmt.Errorf("%w: that is more than this student has paid", ErrInvalid)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO session_credit_ledger (org_id, user_id, delta, reason, amount_cents, currency, note, created_by)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			orgID, userID, credits, ReasonOfflinePayment, amountCents, currency, note, actorID); err != nil {
			return fmt.Errorf("sessions: record payment: %w", err)
		}
		balance = current + credits
		return nil
	})
	return balance, err
}

func (r *Repo) ListLedger(ctx context.Context, orgID, userID string, limit int) ([]LedgerEntry, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, delta, reason, session_id, note, created_at, amount_cents, currency
		   FROM session_credit_ledger
		  WHERE org_id = $1 AND user_id = $2
		  ORDER BY created_at DESC
		  LIMIT $3`,
		orgID, userID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("sessions: list ledger: %w", err)
	}
	defer rows.Close()

	out := []LedgerEntry{}
	for rows.Next() {
		var e LedgerEntry
		if err := rows.Scan(&e.ID, &e.Delta, &e.Reason, &e.SessionID, &e.Note, &e.CreatedAt, &e.AmountCents, &e.Currency); err != nil {
			return nil, fmt.Errorf("sessions: scan ledger entry: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repo) ListPacks(ctx context.Context, orgID string, activeOnly bool) ([]CreditPack, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, org_id, name, description, sessions, price_cents, currency, active, created_at
		   FROM session_credit_packs
		  WHERE org_id = $1 AND (NOT $2 OR active)
		  ORDER BY price_cents`,
		orgID, activeOnly,
	)
	if err != nil {
		return nil, fmt.Errorf("sessions: list packs: %w", err)
	}
	defer rows.Close()

	out := []CreditPack{}
	for rows.Next() {
		var p CreditPack
		if err := rows.Scan(&p.ID, &p.OrgID, &p.Name, &p.Description, &p.Sessions,
			&p.PriceCents, &p.Currency, &p.Active, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("sessions: scan pack: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *Repo) DeletePack(ctx context.Context, orgID, packID string) error {
	return r.tx(ctx, func(tx pgx.Tx) error {
		var sold bool
		err := tx.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM purchases WHERE pack_id = p.id)
			   FROM session_credit_packs p WHERE p.id = $1 AND p.org_id = $2 FOR UPDATE`,
			packID, orgID).Scan(&sold)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("sessions: lock pack: %w", err)
		}
		if sold {
			return ErrPackSold
		}
		if _, err := tx.Exec(ctx, `DELETE FROM session_credit_packs WHERE id = $1 AND org_id = $2`, packID, orgID); err != nil {
			return fmt.Errorf("sessions: delete pack: %w", err)
		}
		return nil
	})
}

func (r *Repo) GetPack(ctx context.Context, orgID, packID string) (CreditPack, error) {
	var p CreditPack
	err := r.pool.QueryRow(ctx,
		`SELECT id, org_id, name, description, sessions, price_cents, currency, active, created_at
		   FROM session_credit_packs WHERE id = $1 AND org_id = $2`,
		packID, orgID,
	).Scan(&p.ID, &p.OrgID, &p.Name, &p.Description, &p.Sessions, &p.PriceCents, &p.Currency, &p.Active, &p.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return CreditPack{}, ErrNotFound
	}
	if err != nil {
		return CreditPack{}, fmt.Errorf("sessions: get pack: %w", err)
	}
	return p, nil
}

func (r *Repo) UpsertPack(ctx context.Context, p CreditPack, actorID string) (CreditPack, error) {
	if p.ID == "" {
		err := r.pool.QueryRow(ctx,
			`INSERT INTO session_credit_packs
			   (org_id, name, description, sessions, price_cents, currency, active, created_by)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			 RETURNING id, created_at`,
			p.OrgID, p.Name, p.Description, p.Sessions, p.PriceCents, p.Currency, p.Active, actorID,
		).Scan(&p.ID, &p.CreatedAt)
		if err != nil {
			return CreditPack{}, fmt.Errorf("sessions: create pack: %w", err)
		}
		return p, nil
	}

	tag, err := r.pool.Exec(ctx,
		`UPDATE session_credit_packs
		    SET name = $3, description = $4, sessions = $5, price_cents = $6,
		        currency = $7, active = $8, updated_at = now()
		  WHERE id = $1 AND org_id = $2`,
		p.ID, p.OrgID, p.Name, p.Description, p.Sessions, p.PriceCents, p.Currency, p.Active,
	)
	if err != nil {
		return CreditPack{}, fmt.Errorf("sessions: update pack: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return CreditPack{}, ErrNotFound
	}
	return p, nil
}

func (r *Repo) CreatePackPurchase(ctx context.Context, p PackPurchase) (PackPurchase, error) {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO purchases
		   (org_id, user_id, product_type, pack_id, amount_cents, currency, provider, provider_ref, status, granted)
		 VALUES ($1, $2, 'session_pack', $3, $4, $5, $6, $7, 'pending', jsonb_build_object('sessions', $8::int))
		 RETURNING id, status`,
		p.OrgID, p.UserID, p.PackID, p.AmountCents, p.Currency, p.Provider, p.ProviderRef, p.Sessions,
	).Scan(&p.ID, &p.Status)
	if err != nil {
		return PackPurchase{}, fmt.Errorf("sessions: create pack purchase: %w", err)
	}
	return p, nil
}

// CreateFreePackPurchase creates a pending purchase for a zero-price pack, once per user and pack.
// The per-user credit lock serialises concurrent claims.
func (r *Repo) CreateFreePackPurchase(ctx context.Context, p PackPurchase) (PackPurchase, error) {
	err := r.tx(ctx, func(tx pgx.Tx) error {
		if err := r.lockUserCredits(ctx, tx, p.OrgID, p.UserID); err != nil {
			return err
		}
		var claimed bool
		if err := tx.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM purchases
			  WHERE user_id = $1 AND pack_id = $2 AND product_type = 'session_pack'
			    AND amount_cents = 0 AND status IN ('completed', 'refunding', 'refunded'))`,
			p.UserID, p.PackID).Scan(&claimed); err != nil {
			return fmt.Errorf("sessions: check free pack claim: %w", err)
		}
		if claimed {
			return ErrFreePackClaimed
		}
		return tx.QueryRow(ctx,
			`INSERT INTO purchases
			   (org_id, user_id, product_type, pack_id, amount_cents, currency, provider, provider_ref, status, granted)
			 VALUES ($1, $2, 'session_pack', $3, 0, $4, $5, $6, 'pending', jsonb_build_object('sessions', $7::int))
			 RETURNING id, status`,
			p.OrgID, p.UserID, p.PackID, p.Currency, p.Provider, p.ProviderRef, p.Sessions,
		).Scan(&p.ID, &p.Status)
	})
	if err != nil {
		return PackPurchase{}, err
	}
	return p, nil
}

func (r *Repo) SetPurchaseProviderRef(ctx context.Context, purchaseID, provider, providerRef string) error {
	if _, err := r.pool.Exec(ctx,
		`UPDATE purchases SET provider = $2, provider_ref = $3 WHERE id = $1 AND product_type = 'session_pack'`,
		purchaseID, provider, providerRef,
	); err != nil {
		return fmt.Errorf("sessions: set provider ref: %w", err)
	}
	return nil
}

func (r *Repo) GetPurchaseByProviderRef(ctx context.Context, provider, providerRef string) (PackPurchase, error) {
	var p PackPurchase
	err := r.pool.QueryRow(ctx,
		`SELECT id, org_id, user_id, pack_id, amount_cents, currency, provider, provider_ref, status
		   FROM purchases WHERE provider = $1 AND provider_ref = $2 AND product_type = 'session_pack'`,
		provider, providerRef,
	).Scan(&p.ID, &p.OrgID, &p.UserID, &p.PackID, &p.AmountCents,
		&p.Currency, &p.Provider, &p.ProviderRef, &p.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return PackPurchase{}, ErrNotFound
	}
	if err != nil {
		return PackPurchase{}, fmt.Errorf("sessions: get purchase by provider ref: %w", err)
	}
	return p, nil
}

func (r *Repo) MarkPurchaseFailed(ctx context.Context, purchaseID string) error {
	if _, err := r.pool.Exec(ctx,
		`UPDATE purchases SET status = 'failed' WHERE id = $1 AND status = 'pending' AND product_type = 'session_pack'`,
		purchaseID,
	); err != nil {
		return fmt.Errorf("sessions: mark purchase failed: %w", err)
	}
	return nil
}

func (r *Repo) CompletePurchase(ctx context.Context, purchaseID, paymentRef string) (bool, error) {
	var transitioned bool
	err := r.tx(ctx, func(tx pgx.Tx) error {
		var p PackPurchase
		err := tx.QueryRow(ctx,
			`UPDATE purchases
			    SET status = 'completed', completed_at = now(), payment_ref = NULLIF($2, '')
			  WHERE id = $1 AND status IN ('pending', 'failed') AND product_type = 'session_pack'
			  RETURNING id, org_id, user_id, (granted->>'sessions')::int as sessions`,
			purchaseID, paymentRef,
		).Scan(&p.ID, &p.OrgID, &p.UserID, &p.Sessions)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("sessions: complete purchase: %w", err)
		}

		if err := r.lockUserCredits(ctx, tx, p.OrgID, p.UserID); err != nil {
			return err
		}
		if _, err := r.insertLedgerTx(ctx, tx, p.OrgID, p.UserID, p.Sessions,
			ReasonPurchase, nil, &p.ID, nil, nil); err != nil {
			return err
		}
		if r.billing != nil {
			if err := r.billing.CompletedTx(ctx, tx, p.ID); err != nil {
				return err
			}
		}
		transitioned = true
		return nil
	})
	return transitioned, err
}

type ReverseOutcome struct {
	Reversed   bool
	ClawedBack int
	Shortfall  int
}

const packPurchaseSelect = `SELECT id, org_id, user_id, pack_id, amount_cents, currency, provider, provider_ref,
	        COALESCE(payment_ref, ''), status, COALESCE((granted->>'sessions')::int, 0)
	   FROM purchases WHERE product_type = 'session_pack' AND `

func (r *Repo) getPackPurchase(ctx context.Context, where string, args ...any) (PackPurchase, error) {
	var p PackPurchase
	err := r.pool.QueryRow(ctx, packPurchaseSelect+where, args...).Scan(&p.ID, &p.OrgID, &p.UserID, &p.PackID,
		&p.AmountCents, &p.Currency, &p.Provider, &p.ProviderRef, &p.PaymentRef, &p.Status, &p.Sessions)
	if errors.Is(err, pgx.ErrNoRows) {
		return PackPurchase{}, ErrNotFound
	}
	if err != nil {
		return PackPurchase{}, fmt.Errorf("sessions: get pack purchase: %w", err)
	}
	return p, nil
}

func (r *Repo) GetPurchaseByPaymentRef(ctx context.Context, provider, paymentRef string) (PackPurchase, error) {
	return r.getPackPurchase(ctx, `provider = $1 AND payment_ref = $2`, provider, paymentRef)
}

func (r *Repo) GetOrgPurchase(ctx context.Context, orgID, purchaseID string) (PackPurchase, error) {
	return r.getPackPurchase(ctx, `id = $1 AND org_id = $2`, purchaseID, orgID)
}

func (r *Repo) MarkPurchaseRefunding(ctx context.Context, purchaseID string) (bool, error) {
	tag, err := r.pool.Exec(ctx,
		`UPDATE purchases SET status = 'refunding', updated_at = now()
		  WHERE id = $1 AND product_type = 'session_pack' AND status IN ('completed', 'refunding')`,
		purchaseID)
	if err != nil {
		return false, fmt.Errorf("sessions: mark purchase refunding: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

func (r *Repo) ReversePurchase(ctx context.Context, purchaseID string) (ReverseOutcome, error) {
	var out ReverseOutcome
	err := r.tx(ctx, func(tx pgx.Tx) error {
		var orgID, userID string
		var sessions int
		err := tx.QueryRow(ctx,
			`UPDATE purchases SET status = 'refunded', refunded_at = COALESCE(refunded_at, now()), updated_at = now()
			  WHERE id = $1 AND product_type = 'session_pack' AND status IN ('completed', 'refunding')
			  RETURNING org_id, user_id, COALESCE((granted->>'sessions')::int, 0)`,
			purchaseID,
		).Scan(&orgID, &userID, &sessions)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("sessions: reverse purchase: %w", err)
		}
		if r.billing != nil {
			if _, err := r.billing.RefundedTx(ctx, tx, purchaseID, func(int) int { return math.MaxInt32 }); err != nil {
				return err
			}
		}
		if err := r.lockUserCredits(ctx, tx, orgID, userID); err != nil {
			return err
		}
		balance, err := r.creditBalanceTx(ctx, tx, orgID, userID)
		if err != nil {
			return err
		}
		claw := min(sessions, max(balance, 0))
		out = ReverseOutcome{Reversed: true, ClawedBack: claw, Shortfall: sessions - claw}
		if claw > 0 {
			note := fmt.Sprintf("refund/dispute reversal: clawed back %d of %d credits, shortfall %d", claw, sessions, out.Shortfall)
			if _, err := r.insertLedgerTx(ctx, tx, orgID, userID, -claw, ReasonPurchaseReversal, nil, &purchaseID, &note, nil); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx,
			`UPDATE purchases SET granted = granted || jsonb_build_object('reversal_shortfall', $2::int) WHERE id = $1`,
			purchaseID, out.Shortfall); err != nil {
			return fmt.Errorf("sessions: record reversal shortfall: %w", err)
		}
		return coupons.ReleaseTx(ctx, tx, purchaseID)
	})
	return out, err
}
