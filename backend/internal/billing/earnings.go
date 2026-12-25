package billing

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nayanjaiswal1/kit/pagination"
)

type Share struct {
	UserID  string `json:"user_id" db:"user_id"`
	Name    string `json:"name" db:"name"`
	ShareBP int    `json:"share_bp" db:"share_bp"`
}

func cut(base, shareBP int) int { return int(int64(base) * int64(shareBP) / basisPoints) }

func courseShares(ctx context.Context, tx pgx.Tx, p purchase, fallbackBP int) ([]Share, error) {
	rows, err := tx.Query(ctx, `SELECT user_id::text, '' AS name, share_bp FROM course_revenue_shares WHERE course_id = $1 ORDER BY user_id`, p.CourseID)
	if err != nil {
		return nil, fmt.Errorf("billing: course shares: %w", err)
	}
	shares, err := pgx.CollectRows(rows, pgx.RowToStructByName[Share])
	if err != nil {
		return nil, fmt.Errorf("billing: course share rows: %w", err)
	}
	if len(shares) == 0 && p.InstructorID != nil {
		shares = []Share{{UserID: *p.InstructorID, ShareBP: fallbackBP}}
	}
	return shares, nil
}

func addSale(ctx context.Context, tx pgx.Tx, p purchase, source, userID string, base, shareBP, amount, holdDays int) error {
	if amount <= 0 {
		return nil
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO earnings (org_id, user_id, source, kind, purchase_id, course_id, base_cents, share_bp, amount_cents, currency, available_at)
		 VALUES ($1, $2, $3, 'sale', $4, $5, $6, $7, $8, $9, now() + make_interval(days => $10)) ON CONFLICT DO NOTHING`,
		p.OrgID, userID, source, p.ID, p.CourseID, base, shareBP, amount, p.Currency, holdDays); err != nil {
		return fmt.Errorf("billing: record %s sale: %w", source, err)
	}
	return nil
}

func (s *Service) CompletedTx(ctx context.Context, tx pgx.Tx, purchaseID string) error {
	p, err := loadPurchase(ctx, tx, purchaseID)
	if err != nil {
		return err
	}
	if p.ProductType == ProductGift {
		if err := s.activateGift(ctx, tx, p); err != nil {
			return err
		}
	}
	if p.AmountCents == 0 {
		return nil
	}
	cfg, err := settings(ctx, tx, p.OrgID)
	if err != nil {
		return err
	}
	if err := issueInvoice(ctx, tx, p, cfg.Seller); err != nil {
		return err
	}
	if p.CourseID == nil {
		return nil
	}
	base := p.AmountCents - p.TaxCents
	if cfg.ShareEnabled {
		shares, err := courseShares(ctx, tx, p, cfg.ShareBP)
		if err != nil {
			return err
		}
		for _, sh := range shares {
			if err := addSale(ctx, tx, p, SourceInstructor, sh.UserID, base, sh.ShareBP, cut(base, sh.ShareBP), cfg.HoldDays); err != nil {
				return err
			}
		}
	}
	if !cfg.ReferralsEnabled {
		return nil
	}
	var affiliate string
	err = tx.QueryRow(ctx, `SELECT a.user_id::text FROM referrals r JOIN affiliates a ON a.id = r.affiliate_id
		WHERE r.org_id = $1 AND r.user_id = $2 AND r.expires_at > now() AND a.user_id <> r.user_id`, p.OrgID, p.UserID).Scan(&affiliate)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("billing: referral of buyer: %w", err)
	}
	amount, bp := min(cfg.CommissionValue, base), 0
	if cfg.CommissionType == commissionPercent {
		amount, bp = cut(base, cfg.CommissionValue), cfg.CommissionValue
	}
	return addSale(ctx, tx, p, SourceAffiliate, affiliate, base, bp, amount, cfg.ReferralHoldDays)
}

func (s *Service) RefundedTx(ctx context.Context, tx pgx.Tx, purchaseID string, refund func(credited int) int) (full bool, err error) {
	p, err := loadPurchase(ctx, tx, purchaseID)
	if err != nil {
		return false, err
	}
	note, err := issueCreditNote(ctx, tx, p, refund)
	if err != nil || note == nil {
		return false, err
	}
	rows, err := tx.Query(ctx,
		`SELECT s.user_id::text, s.source, s.base_cents, s.share_bp, s.amount_cents, s.available_at,
		        COALESCE(sum(r.amount_cents), 0)::int, COALESCE(sum(r.base_cents), 0)::int
		   FROM earnings s LEFT JOIN earnings r ON r.purchase_id = s.purchase_id AND r.user_id = s.user_id AND r.source = s.source AND r.kind = 'refund'
		  WHERE s.purchase_id = $1 AND s.kind = 'sale' GROUP BY s.id`, p.ID)
	if err != nil {
		return false, fmt.Errorf("billing: sales to reverse: %w", err)
	}
	type sale struct {
		userID, source                                string
		base, shareBP, amount, reversed, reversedBase int
		availableAt                                   time.Time
	}
	sales, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (sale, error) {
		var v sale
		return v, row.Scan(&v.userID, &v.source, &v.base, &v.shareBP, &v.amount, &v.availableAt, &v.reversed, &v.reversedBase)
	})
	if err != nil {
		return false, fmt.Errorf("billing: sales to reverse rows: %w", err)
	}
	for _, v := range sales {
		amount := -portion(v.amount, note.CreditedCents, p.AmountCents) - v.reversed
		base := -portion(v.base, note.CreditedCents, p.AmountCents) - v.reversedBase
		if _, err := tx.Exec(ctx,
			`INSERT INTO earnings (org_id, user_id, source, kind, purchase_id, credit_note_id, course_id, base_cents, share_bp, amount_cents, currency, available_at)
			 VALUES ($1, $2, $3, 'refund', $4, $5, $6, $7, $8, $9, $10, $11)`,
			p.OrgID, v.userID, v.source, p.ID, note.ID, p.CourseID, base, v.shareBP, amount, p.Currency, v.availableAt); err != nil {
			return false, fmt.Errorf("billing: reverse sale: %w", err)
		}
	}
	return note.CreditedCents == p.AmountCents, nil
}

type Balance struct {
	Source         string `json:"source" db:"source"`
	Currency       string `json:"currency" db:"currency"`
	EarnedCents    int    `json:"earned_cents" db:"earned_cents"`
	HeldCents      int    `json:"held_cents" db:"held_cents"`
	AvailableCents int    `json:"available_cents" db:"available_cents"`
	PaidCents      int    `json:"paid_cents" db:"paid_cents"`
}

func (s *Service) Balances(ctx context.Context, orgID, userID string) ([]Balance, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT source, currency, sum(amount_cents)::int AS earned_cents,
		        COALESCE(sum(amount_cents) FILTER (WHERE payout_id IS NULL AND available_at > now()), 0)::int AS held_cents,
		        COALESCE(sum(amount_cents) FILTER (WHERE payout_id IS NULL AND available_at <= now()), 0)::int AS available_cents,
		        COALESCE(sum(amount_cents) FILTER (WHERE payout_id IS NOT NULL), 0)::int AS paid_cents
		   FROM earnings WHERE org_id = $1 AND user_id = $2 GROUP BY source, currency ORDER BY source, currency`, orgID, userID)
	if err != nil {
		return nil, fmt.Errorf("billing: balances: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByName[Balance])
	if err != nil {
		return nil, fmt.Errorf("billing: balance rows: %w", err)
	}
	return out, nil
}

type Entry struct {
	ID          string    `json:"id" db:"id"`
	Source      string    `json:"source" db:"source"`
	Kind        string    `json:"kind" db:"kind"`
	CourseTitle *string   `json:"course_title" db:"course_title"`
	BaseCents   int       `json:"base_cents" db:"base_cents"`
	ShareBP     int       `json:"share_bp" db:"share_bp"`
	AmountCents int       `json:"amount_cents" db:"amount_cents"`
	Currency    string    `json:"currency" db:"currency"`
	AvailableAt time.Time `json:"available_at" db:"available_at"`
	InPayout    bool      `json:"in_payout" db:"in_payout"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}

func (s *Service) Entries(ctx context.Context, orgID, userID string, p pagination.Params) (pagination.Page[Entry], error) {
	return pagination.Query(ctx, s.pool, p, pagination.Keyset[Entry]{
		Select: `SELECT e.id::text, e.source, e.kind, c.title AS course_title, e.base_cents, e.share_bp, e.amount_cents, e.currency, e.available_at,
			e.payout_id IS NOT NULL AS in_payout, e.created_at FROM earnings e LEFT JOIN courses c ON c.id = e.course_id WHERE e.org_id = $1 AND e.user_id = $2`,
		Args: []any{orgID, userID}, TimeCol: "e.created_at", IDCol: "e.id",
		Scan: func(rows pgx.Rows) (Entry, error) { return pgx.RowToStructByName[Entry](rows) },
		Key:  func(e Entry) (time.Time, string) { return e.CreatedAt, e.ID },
	})
}

func (s *Service) CourseShares(ctx context.Context, orgID, courseID string) ([]Share, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT r.user_id::text, u.name, r.share_bp FROM course_revenue_shares r JOIN courses c ON c.id = r.course_id AND c.org_id = $2 JOIN users u ON u.id = r.user_id
		 WHERE r.course_id = $1 ORDER BY u.name, r.user_id`, courseID, orgID)
	if err != nil {
		return nil, fmt.Errorf("billing: list shares: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByName[Share])
	if err != nil {
		return nil, fmt.Errorf("billing: list share rows: %w", err)
	}
	return out, nil
}

func (s *Service) SetCourseShares(ctx context.Context, orgID, actorID, courseID string, shares []Share) error {
	total, ids := 0, make([]string, 0, len(shares))
	for _, sh := range shares {
		if sh.ShareBP < 1 || sh.ShareBP > basisPoints {
			return FieldError{"shares": "Each share must be above 0% and at most 100%."}
		}
		total += sh.ShareBP
		ids = append(ids, sh.UserID)
	}
	if total > basisPoints {
		return ErrSharesTooLarge
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var found bool
		var members int
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM courses WHERE id = $1 AND org_id = $2),
			(SELECT count(DISTINCT user_id)::int FROM org_members WHERE org_id = $2 AND user_id::text = ANY($3) AND status = 'active')`, courseID, orgID, ids).Scan(&found, &members); err != nil {
			return fmt.Errorf("billing: check shares: %w", err)
		}
		if !found {
			return ErrNotFound
		}
		if members != len(ids) {
			return FieldError{"shares": "Choose each person once, from your organization."}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM course_revenue_shares WHERE course_id = $1`, courseID); err != nil {
			return fmt.Errorf("billing: clear shares: %w", err)
		}
		for _, sh := range shares {
			if _, err := tx.Exec(ctx, `INSERT INTO course_revenue_shares (course_id, user_id, share_bp) VALUES ($1, $2, $3)`, courseID, sh.UserID, sh.ShareBP); err != nil {
				return fmt.Errorf("billing: save share: %w", err)
			}
		}
		return audit(ctx, tx, orgID, actorID, "billing.course_shares_updated", "course", courseID, nil, shares)
	})
}

type Payout struct {
	ID          string     `json:"id" db:"id"`
	UserID      string     `json:"user_id" db:"user_id"`
	UserName    string     `json:"user_name" db:"user_name"`
	Source      string     `json:"source" db:"source"`
	AmountCents int        `json:"amount_cents" db:"amount_cents"`
	Currency    string     `json:"currency" db:"currency"`
	PeriodStart time.Time  `json:"period_start" db:"period_start"`
	PeriodEnd   time.Time  `json:"period_end" db:"period_end"`
	Status      string     `json:"status" db:"status"`
	Note        *string    `json:"note" db:"note"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	SettledAt   *time.Time `json:"settled_at" db:"settled_at"`
	PayTo       string     `json:"pay_to,omitempty" db:"-"`
	DetailsEnc  []byte     `json:"-" db:"details_enc"`
}

func (s *Service) Payouts(ctx context.Context, orgID, userID string, p pagination.Params) (pagination.Page[Payout], error) {
	return pagination.Query(ctx, s.pool, p, pagination.Keyset[Payout]{
		Select: `SELECT p.id::text, p.user_id::text, u.name AS user_name, p.source, p.amount_cents, p.currency, p.period_start, p.period_end, p.status, p.note, p.created_at, p.settled_at,
			m.details_enc FROM payouts p JOIN users u ON u.id = p.user_id LEFT JOIN payout_methods m ON m.org_id = p.org_id AND m.user_id = p.user_id
			WHERE p.org_id = $1 AND ($2 = '' OR p.user_id::text = $2)`,
		Args: []any{orgID, userID}, TimeCol: "p.created_at", IDCol: "p.id",
		Scan: func(rows pgx.Rows) (Payout, error) {
			out, err := pgx.RowToStructByName[Payout](rows)
			if err != nil || userID != "" || len(out.DetailsEnc) == 0 {
				return out, err
			}
			plain, err := s.vault.Decrypt(out.DetailsEnc)
			out.PayTo = string(plain)
			return out, err
		},
		Key: func(p Payout) (time.Time, string) { return p.CreatedAt, p.ID },
	})
}

func (s *Service) SetPayoutMethod(ctx context.Context, orgID, userID, details string) error {
	details = strings.TrimSpace(details)
	if details == "" || len(details) > 500 {
		return FieldError{"details": "Enter where to send the money, in up to 500 characters."}
	}
	enc, err := s.vault.Encrypt([]byte(details))
	if err != nil {
		return fmt.Errorf("billing: encrypt payout method: %w", err)
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO payout_methods (org_id, user_id, details_enc) VALUES ($1, $2, $3)
		ON CONFLICT (org_id, user_id) DO UPDATE SET details_enc = EXCLUDED.details_enc, updated_at = now()`, orgID, userID, enc); err != nil {
		return fmt.Errorf("billing: save payout method: %w", err)
	}
	return nil
}

func (s *Service) HasPayoutMethod(ctx context.Context, orgID, userID string) (ok bool, err error) {
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM payout_methods WHERE org_id = $1 AND user_id = $2)`, orgID, userID).Scan(&ok); err != nil {
		return false, fmt.Errorf("billing: payout method: %w", err)
	}
	return ok, nil
}

func (s *Service) CreatePayout(ctx context.Context, orgID, userID, actorID, source, currency string) (string, error) {
	var id string
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('payout:' || $1 || ':' || $2 || ':' || $3 || ':' || $4, 0))`, orgID, userID, source, currency); err != nil {
			return fmt.Errorf("billing: lock balance: %w", err)
		}
		cfg, err := settings(ctx, tx, orgID)
		if err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `SELECT id::text, amount_cents, created_at FROM earnings
			WHERE org_id = $1 AND user_id = $2 AND source = $3 AND currency = $4 AND payout_id IS NULL AND available_at <= now() ORDER BY created_at FOR UPDATE`, orgID, userID, source, currency)
		if err != nil {
			return fmt.Errorf("billing: unpaid entries: %w", err)
		}
		var ids []string
		var total int
		var from, to, at time.Time
		var entry string
		var amount int
		if _, err := pgx.ForEachRow(rows, []any{&entry, &amount, &at}, func() error {
			if len(ids) == 0 {
				from = at
			}
			ids, total, to = append(ids, entry), total+amount, at
			return nil
		}); err != nil {
			return fmt.Errorf("billing: unpaid entry rows: %w", err)
		}
		if total <= 0 || total < cfg.MinPayoutCents {
			return ErrBelowMinimum
		}
		if err := tx.QueryRow(ctx, `INSERT INTO payouts (org_id, user_id, source, amount_cents, currency, period_start, period_end) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id::text`,
			orgID, userID, source, total, currency, from, to).Scan(&id); err != nil {
			return fmt.Errorf("billing: create payout: %w", err)
		}
		if _, err := tx.Exec(ctx, `UPDATE earnings SET payout_id = $1 WHERE id::text = ANY($2)`, id, ids); err != nil {
			return fmt.Errorf("billing: claim entries: %w", err)
		}
		return audit(ctx, tx, orgID, actorID, "billing.payout_created", "payout", id, nil, map[string]any{"amount_cents": total, "currency": currency, "source": source})
	})
	return id, err
}

func (s *Service) RequestPayout(ctx context.Context, orgID, userID, source string) error {
	if source != SourceAffiliate && source != SourceInstructor {
		return FieldError{"source": "Choose what to pay out."}
	}
	ok, err := s.HasPayoutMethod(ctx, orgID, userID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNoMethod
	}
	balances, err := s.Balances(ctx, orgID, userID)
	if err != nil {
		return err
	}
	created := false
	for _, b := range balances {
		if b.Source != source || b.AvailableCents <= 0 {
			continue
		}
		_, err := s.CreatePayout(ctx, orgID, userID, userID, source, b.Currency)
		if err != nil && !errors.Is(err, ErrBelowMinimum) {
			return err
		}
		created = created || err == nil
	}
	if !created {
		return ErrBelowMinimum
	}
	return nil
}

func (s *Service) MonthlyPayouts(ctx context.Context) (int, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT e.org_id::text, e.user_id::text, e.currency FROM earnings e JOIN payout_methods m ON m.org_id = e.org_id AND m.user_id = e.user_id
		  WHERE e.source = 'instructor' AND e.payout_id IS NULL AND e.available_at <= now()
		  GROUP BY e.org_id, e.user_id, e.currency HAVING sum(e.amount_cents) > 0 ORDER BY 1, 2, 3`)
	if err != nil {
		return 0, fmt.Errorf("billing: due payouts: %w", err)
	}
	due, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (v [3]string, err error) {
		return v, row.Scan(&v[0], &v[1], &v[2])
	})
	if err != nil {
		return 0, fmt.Errorf("billing: due payout rows: %w", err)
	}
	created := 0
	var failed error
	for _, d := range due {
		_, err := s.CreatePayout(ctx, d[0], d[1], "", SourceInstructor, d[2])
		switch {
		case err == nil:
			created++
		case !errors.Is(err, ErrBelowMinimum):
			slog.ErrorContext(ctx, "billing: payout failed", "org_id", d[0], "user_id", d[1], "error", err)
			failed = errors.Join(failed, err)
		}
	}
	return created, failed
}

func (s *Service) SettlePayout(ctx context.Context, orgID, actorID, id string, paid bool, note string) error {
	status := "failed"
	if paid {
		status = "paid"
	}
	note = strings.TrimSpace(note)
	if len(note) > 500 || (!paid && note == "") {
		return FieldError{"note": "Say why the payout failed, in up to 500 characters."}
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE payouts SET status = $3, note = NULLIF($4, ''), settled_at = now(), settled_by = $5 WHERE id = $1 AND org_id = $2 AND status = 'processing'`,
			id, orgID, status, note, actorID)
		if err != nil {
			return fmt.Errorf("billing: settle payout: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrSettled
		}
		if !paid {
			if _, err := tx.Exec(ctx, `UPDATE earnings SET payout_id = NULL WHERE payout_id = $1`, id); err != nil {
				return fmt.Errorf("billing: release entries: %w", err)
			}
		}
		return audit(ctx, tx, orgID, actorID, "billing.payout_"+status, "payout", id, nil, map[string]string{"note": note})
	})
}
