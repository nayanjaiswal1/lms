package mentoring

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/tickets"
	"github.com/nayanjaiswal1/kit/pagination"
)

var (
	ErrNotFound = errors.New("mentoring: not found")

	ErrForbidden = errors.New("mentoring: forbidden")

	ErrTicketAlreadyClaimed = errors.New("mentoring: ticket already claimed")

	ErrChangeRequestPending = &conflictErr{msg: "mentoring: a change request is already pending for this ticket"}

	ErrAlreadyPurchased = &conflictErr{msg: "mentoring: course already purchased"}

	ErrAlreadyHasMentor = &conflictErr{msg: "mentoring: you already have an active mentor request"}
)

type conflictErr struct{ msg string }

func (e *conflictErr) Error() string    { return e.msg }
func (e *conflictErr) IsConflict() bool { return true }

type clientErr struct{ msg string }

func (e *clientErr) Error() string       { return e.msg }
func (e *clientErr) IsClientError() bool { return true }

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

func (r *Repo) tx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mentoring: begin tx: %w", err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return fmt.Errorf("mentoring.tx: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("mentoring: commit tx: %w", err)
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

const purchaseColumns = `id, org_id, user_id, course_id, amount_cents, discount_cents, currency,
	provider, provider_ref, payment_ref, coupon_id, status, receipt_number, purchased_at, updated_at,
	country, applied_ppp_percent, original_amount_cents, discount_type, failure_reason`

func scanPurchase(row rowScanner) (Purchase, error) {
	var p Purchase
	err := row.Scan(&p.ID, &p.OrgID, &p.UserID, &p.CourseID, &p.AmountCents, &p.DiscountCents, &p.Currency,
		&p.Provider, &p.ProviderRef, &p.PaymentRef, &p.CouponID, &p.Status, &p.ReceiptNumber, &p.PurchasedAt, &p.UpdatedAt,
		&p.Country, &p.AppliedPPPPercent, &p.OriginalAmountCents, &p.DiscountType, &p.FailureReason)
	return p, err
}

func (r *Repo) CreatePurchase(ctx context.Context, p Purchase) (Purchase, error) {
	return createPurchase(ctx, r.pool, p)
}

func (r *Repo) CreatePurchaseTx(ctx context.Context, tx pgx.Tx, p Purchase) (Purchase, error) {
	return createPurchase(ctx, tx, p)
}

type dbtx interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func createPurchase(ctx context.Context, db dbtx, p Purchase) (Purchase, error) {
	p.Status = PurchaseStatusPending
	created, err := scanPurchase(db.QueryRow(ctx,
		`INSERT INTO purchases (org_id, user_id, course_id, amount_cents, discount_cents, currency, provider, provider_ref, coupon_id, status, product_type,
		                        country, applied_ppp_percent, original_amount_cents, discount_type)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)
		 RETURNING `+purchaseColumns,
		p.OrgID, p.UserID, p.CourseID, p.AmountCents, p.DiscountCents, p.Currency, p.Provider, p.ProviderRef, p.CouponID, p.Status, "course",
		p.Country, p.AppliedPPPPercent, p.OriginalAmountCents, p.DiscountType,
	))
	if err != nil {
		return Purchase{}, fmt.Errorf("mentoring: create purchase: %w", err)
	}
	return created, nil
}

type couponLock struct {
	redeemed, held, maxPerUser, userOpen int
}

func (r *Repo) LockCouponForCheckoutTx(ctx context.Context, tx pgx.Tx, couponID, userID string) (couponLock, error) {
	var l couponLock
	if err := tx.QueryRow(ctx, `SELECT redeemed_count, max_per_user FROM coupons WHERE id = $1 FOR UPDATE`, couponID).Scan(&l.redeemed, &l.maxPerUser); err != nil {
		return couponLock{}, fmt.Errorf("mentoring: lock coupon: %w", err)
	}
	err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FILTER (WHERE status = $2 AND purchased_at > now() - interval '`+purchaseHoldWindow+`'),
		        COUNT(*) FILTER (WHERE user_id = $3 AND (status = $4 OR (status = $2 AND purchased_at > now() - interval '`+purchaseHoldWindow+`')))
		 FROM purchases WHERE coupon_id = $1 AND product_type = 'course'`,
		couponID, PurchaseStatusPending, userID, PurchaseStatusCompleted,
	).Scan(&l.held, &l.userOpen)
	if err != nil {
		return couponLock{}, fmt.Errorf("mentoring: count coupon holds: %w", err)
	}
	return l, nil
}

const purchaseHoldWindow = "30 minutes"

func (r *Repo) ExpireStaleCouponHolds(ctx context.Context, userID, couponID string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE purchases SET status = $3, updated_at = now()
		 WHERE user_id = $1 AND coupon_id = $2 AND status = $4 AND product_type = 'course'
		   AND purchased_at < now() - interval '`+purchaseHoldWindow+`'`,
		userID, couponID, PurchaseStatusFailed, PurchaseStatusPending)
	if err != nil {
		return fmt.Errorf("mentoring: expire stale coupon holds: %w", err)
	}
	return nil
}

func (r *Repo) GetLivePendingPurchase(ctx context.Context, userID, courseID, provider string, couponID *string, amountCents int) (Purchase, error) {
	p, err := scanPurchase(r.pool.QueryRow(ctx,
		`SELECT `+purchaseColumns+` FROM purchases
		 WHERE user_id = $1 AND course_id = $2 AND provider = $3 AND status = $4 AND product_type = 'course'
		   AND (coupon_id = $5 OR (coupon_id IS NULL AND $5 IS NULL)) AND amount_cents = $6
		   AND purchased_at > now() - interval '`+purchaseHoldWindow+`'
		 ORDER BY purchased_at DESC LIMIT 1`,
		userID, courseID, provider, PurchaseStatusPending, couponID, amountCents,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Purchase{}, ErrNotFound
		}
		return Purchase{}, fmt.Errorf("mentoring: get live pending purchase: %w", err)
	}
	return p, nil
}

func (r *Repo) SetProviderRef(ctx context.Context, id, providerRef string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE purchases SET provider_ref = $2, updated_at = now() WHERE id = $1`, id, providerRef)
	if err != nil {
		return fmt.Errorf("mentoring: set provider ref: %w", err)
	}
	return nil
}

func (r *Repo) GetPurchaseByProviderRef(ctx context.Context, provider, providerRef string) (Purchase, error) {
	p, err := scanPurchase(r.pool.QueryRow(ctx,
		`SELECT `+purchaseColumns+` FROM purchases WHERE provider = $1 AND provider_ref = $2 AND product_type = 'course'`,
		provider, providerRef,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Purchase{}, ErrNotFound
		}
		return Purchase{}, fmt.Errorf("mentoring: get purchase by provider ref: %w", err)
	}
	return p, nil
}

func (r *Repo) MarkPurchaseCompletedTx(ctx context.Context, tx pgx.Tx, id, paymentRef string) (Purchase, bool, error) {
	p, err := scanPurchase(tx.QueryRow(ctx,
		`UPDATE purchases
		 SET status = $2, payment_ref = $3, purchased_at = now(), updated_at = now(),
		     coupon_id = CASE WHEN status = $5 AND (
		         SELECT COUNT(*) FROM purchases o
		         WHERE o.coupon_id = purchases.coupon_id AND o.user_id = purchases.user_id
		           AND o.id <> purchases.id AND o.status IN ($4, $2)
		     ) >= (SELECT c.max_per_user FROM coupons c WHERE c.id = purchases.coupon_id) THEN NULL ELSE coupon_id END,
		     receipt_number = 'MF-' || extract(year from now())::text || '-' || lpad(nextval('receipt_number_seq')::text, 6, '0')
		 WHERE id = $1 AND status IN ($4, $5)
		 RETURNING `+purchaseColumns,
		id, PurchaseStatusCompleted, paymentRef, PurchaseStatusPending, PurchaseStatusFailed,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Purchase{}, false, nil
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return Purchase{}, false, ErrAlreadyPurchased
		}
		return Purchase{}, false, fmt.Errorf("mentoring: mark purchase completed: %w", err)
	}
	return p, true, nil
}

func (r *Repo) MarkPurchaseFailed(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE purchases SET status = $2, updated_at = now() WHERE id = $1 AND status = $3`,
		id, PurchaseStatusFailed, PurchaseStatusPending)
	if err != nil {
		return fmt.Errorf("mentoring: mark purchase failed: %w", err)
	}
	return nil
}

func (r *Repo) GetPurchase(ctx context.Context, orgID, id string) (Purchase, error) {
	p, err := scanPurchase(r.pool.QueryRow(ctx,
		`SELECT `+purchaseColumns+` FROM purchases WHERE id = $1 AND org_id = $2`,
		id, orgID,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Purchase{}, ErrNotFound
		}
		return Purchase{}, fmt.Errorf("mentoring: get purchase: %w", err)
	}
	return p, nil
}

func (r *Repo) MarkPurchaseRefundedTx(ctx context.Context, tx pgx.Tx, id string) (Purchase, bool, error) {
	p, err := scanPurchase(tx.QueryRow(ctx,
		`UPDATE purchases SET status = $2, refunded_at = COALESCE(refunded_at, now()), updated_at = now()
		 WHERE id = $1 AND status IN ($3, $4)
		 RETURNING `+purchaseColumns,
		id, PurchaseStatusRefunded, PurchaseStatusCompleted, PurchaseStatusRefunding,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Purchase{}, false, nil
		}
		return Purchase{}, false, fmt.Errorf("mentoring: mark purchase refunded: %w", err)
	}
	return p, true, nil
}

func (r *Repo) MarkPurchaseRefunding(ctx context.Context, id string) (bool, error) {
	tag, err := r.pool.Exec(ctx,
		`UPDATE purchases SET status = $2, updated_at = now() WHERE id = $1 AND status IN ($3, $2)`,
		id, PurchaseStatusRefunding, PurchaseStatusCompleted)
	if err != nil {
		return false, fmt.Errorf("mentoring: mark purchase refunding: %w", err)
	}
	return tag.RowsAffected() == 1, nil
}

func (r *Repo) InsertPaymentEvent(ctx context.Context, provider, eventID, eventType, providerRef string, purchaseID *string, payload []byte) (id string, shouldProcess bool, err error) {
	var processed bool
	err = r.pool.QueryRow(ctx,
		`INSERT INTO payment_events (provider, event_id, event_type, provider_ref, purchase_id, payload)
		 VALUES ($1,$2,$3,$4,$5,$6)
		 ON CONFLICT (provider, event_id) DO UPDATE SET delivery_count = payment_events.delivery_count + 1
		 RETURNING id, processed_at IS NOT NULL`,
		provider, eventID, eventType, providerRef, purchaseID, payload,
	).Scan(&id, &processed)
	if err != nil {
		return "", false, fmt.Errorf("mentoring: insert payment event: %w", err)
	}
	return id, !processed, nil
}

func (r *Repo) MarkPaymentEventProcessedTx(ctx context.Context, tx pgx.Tx, eventRowID, purchaseID string) error {
	_, err := tx.Exec(ctx,
		`UPDATE payment_events SET processed_at = now(), purchase_id = $2 WHERE id = $1`, eventRowID, purchaseID)
	if err != nil {
		return fmt.Errorf("mentoring: mark payment event processed: %w", err)
	}
	return nil
}

func (r *Repo) MarkPaymentEventError(ctx context.Context, eventRowID, msg string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE payment_events SET processed_at = now(), error = $2 WHERE id = $1`, eventRowID, msg)
	if err != nil {
		return fmt.Errorf("mentoring: mark payment event error: %w", err)
	}
	return nil
}

func (r *Repo) RecordPaymentEventFailure(ctx context.Context, eventRowID, msg string) error {
	_, err := r.pool.Exec(ctx, `UPDATE payment_events SET error = $2 WHERE id = $1`, eventRowID, msg)
	if err != nil {
		return fmt.Errorf("mentoring: record payment event failure: %w", err)
	}
	return nil
}

func (r *Repo) GetPurchaseByPaymentRef(ctx context.Context, provider, paymentRef string) (Purchase, error) {
	p, err := scanPurchase(r.pool.QueryRow(ctx,
		`SELECT `+purchaseColumns+` FROM purchases WHERE provider = $1 AND payment_ref = $2 AND product_type = 'course'`,
		provider, paymentRef,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Purchase{}, ErrNotFound
		}
		return Purchase{}, fmt.Errorf("mentoring: get purchase by payment ref: %w", err)
	}
	return p, nil
}

type StalePendingPurchase struct {
	ID, Provider, ProviderRef string
	PurchasedAt               time.Time
}
type StuckPaymentEvent struct {
	ID, Provider, EventID, EventType string
	Error                            *string
	ReceivedAt                       time.Time
}

func (r *Repo) ListStalePendingPurchases(ctx context.Context, olderThan time.Duration) ([]StalePendingPurchase, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, provider, provider_ref, purchased_at FROM purchases
		 WHERE status = 'pending' AND purchased_at < now() - make_interval(secs => $1)
		 ORDER BY purchased_at LIMIT 500`, olderThan.Seconds())
	if err != nil {
		return nil, fmt.Errorf("mentoring: list stale pending purchases: %w", err)
	}
	defer rows.Close()
	var out []StalePendingPurchase
	for rows.Next() {
		var p StalePendingPurchase
		if err := rows.Scan(&p.ID, &p.Provider, &p.ProviderRef, &p.PurchasedAt); err != nil {
			return nil, fmt.Errorf("mentoring: scan stale purchase: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *Repo) ListStuckPaymentEvents(ctx context.Context, olderThan time.Duration) ([]StuckPaymentEvent, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, provider, event_id, event_type, error, received_at FROM payment_events
		 WHERE processed_at IS NULL AND received_at < now() - make_interval(secs => $1)
		 ORDER BY received_at LIMIT 500`, olderThan.Seconds())
	if err != nil {
		return nil, fmt.Errorf("mentoring: list stuck payment events: %w", err)
	}
	defer rows.Close()
	var out []StuckPaymentEvent
	for rows.Next() {
		var e StuckPaymentEvent
		if err := rows.Scan(&e.ID, &e.Provider, &e.EventID, &e.EventType, &e.Error, &e.ReceivedAt); err != nil {
			return nil, fmt.Errorf("mentoring: scan stuck event: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (r *Repo) MarkPaymentEventProcessed(ctx context.Context, eventRowID string) error {
	_, err := r.pool.Exec(ctx, `UPDATE payment_events SET processed_at = now() WHERE id = $1`, eventRowID)
	if err != nil {
		return fmt.Errorf("mentoring: mark payment event processed: %w", err)
	}
	return nil
}

func (r *Repo) GetLatestPurchase(ctx context.Context, orgID, userID, courseID string) (Purchase, error) {
	p, err := scanPurchase(r.pool.QueryRow(ctx,
		`SELECT `+purchaseColumns+` FROM purchases
		 WHERE org_id = $1 AND user_id = $2 AND course_id = $3
		 ORDER BY purchased_at DESC LIMIT 1`,
		orgID, userID, courseID,
	))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Purchase{}, ErrNotFound
		}
		return Purchase{}, fmt.Errorf("mentoring: get latest purchase: %w", err)
	}
	return p, nil
}

func (r *Repo) HasActiveMentor(ctx context.Context, tx pgx.Tx, orgID, studentID string) (bool, error) {
	var exists bool
	err := tx.QueryRow(ctx,
		`SELECT EXISTS(
		   SELECT 1 FROM conversations
		   WHERE org_id = $1 AND requester_id = $2 AND kind = 'mentorship' AND status IN ('open','assigned')
		 )`, orgID, studentID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("mentoring: has active mentor: %w", err)
	}
	return exists, nil
}

func (r *Repo) HasBeenMentoredBy(ctx context.Context, orgID, studentID, mentorID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(
		   SELECT 1 FROM conversations
		   WHERE org_id = $1 AND requester_id = $2 AND kind = 'mentorship' AND assigned_to = $3
		 )`, orgID, studentID, mentorID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("mentoring: has been mentored by: %w", err)
	}
	return exists, nil
}

func (r *Repo) HasCompletedPurchase(ctx context.Context, userID, courseID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(
		   SELECT 1 FROM purchases
		   WHERE user_id = $1 AND course_id = $2 AND status = $3
		 )`, userID, courseID, PurchaseStatusCompleted,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("mentoring: has completed purchase: %w", err)
	}
	return exists, nil
}

func (r *Repo) ClaimTicket(ctx context.Context, orgID, ticketID, mentorID string) (tickets.Ticket, error) {
	var t tickets.Ticket
	err := r.tx(ctx, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx,
			`UPDATE conversations
			 SET status = 'assigned', assigned_to = $1
			 WHERE id = $2 AND org_id = $3 AND kind = 'mentorship' AND status = 'open'
			 RETURNING `+tickets.TicketColumns,
			mentorID, ticketID, orgID)
		var txErr error
		t, txErr = tickets.ScanTicket(row)
		if txErr != nil {
			if errors.Is(txErr, pgx.ErrNoRows) {
				return ErrTicketAlreadyClaimed
			}
			return txErr
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, ErrTicketAlreadyClaimed) {
			return tickets.Ticket{}, ErrTicketAlreadyClaimed
		}
		return tickets.Ticket{}, fmt.Errorf("mentoring: claim ticket: %w", err)
	}
	return t, nil
}

func (r *Repo) AssignTicket(ctx context.Context, orgID, ticketID, mentorID, assignedBy string) (tickets.Ticket, error) {
	var t tickets.Ticket
	err := r.tx(ctx, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx,
			`UPDATE conversations
			 SET status = 'assigned', assigned_to = $1
			 WHERE id = $2 AND org_id = $3 AND kind = 'mentorship' AND status = 'open'
			 RETURNING `+tickets.TicketColumns,
			mentorID, ticketID, orgID)
		var txErr error
		t, txErr = tickets.ScanTicket(row)
		if txErr != nil {
			if errors.Is(txErr, pgx.ErrNoRows) {
				return ErrTicketAlreadyClaimed
			}
			return txErr
		}
		return nil
	})
	if err != nil {
		if errors.Is(err, ErrTicketAlreadyClaimed) {
			return tickets.Ticket{}, ErrTicketAlreadyClaimed
		}
		return tickets.Ticket{}, fmt.Errorf("mentoring: assign ticket: %w", err)
	}
	return t, nil
}

func (r *Repo) IsMentor(ctx context.Context, orgID, userID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM org_members WHERE org_id = $1 AND user_id = $2 AND role = 'mentor')`,
		orgID, userID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("mentoring: is mentor: %w", err)
	}
	return exists, nil
}

func (r *Repo) CloseTicket(ctx context.Context, orgID, ticketID string) (tickets.Ticket, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE conversations
		 SET status = 'closed', closed_at = now()
		 WHERE id = $1 AND org_id = $2 AND kind = 'mentorship' AND status != 'closed'
		 RETURNING `+tickets.TicketColumns,
		ticketID, orgID)
	t, err := tickets.ScanTicket(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return tickets.Ticket{}, ErrNotFound
		}
		return tickets.Ticket{}, fmt.Errorf("mentoring: close ticket: %w", err)
	}
	return t, nil
}

func (r *Repo) ListMentorDirectory(ctx context.Context, orgID string) ([]MentorDirectoryEntry, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT u.id, u.name, u.email, u.avatar_url, u.created_at,
		        COALESCE(mt.mentee_count, 0) AS mentee_count,
		        fb.avg_rating, COALESCE(fb.rating_count, 0) AS rating_count,
		        p.bio, p.current_role, p.years_of_experience
		 FROM org_members om
		 JOIN users u ON u.id = om.user_id
		 LEFT JOIN user_profiles p ON p.user_id = u.id
		 LEFT JOIN (
		   SELECT assigned_to, COUNT(*) AS mentee_count
		   FROM conversations
		   WHERE kind = 'mentorship' AND status = 'assigned'
		   GROUP BY assigned_to
		 ) mt ON mt.assigned_to = u.id
		 LEFT JOIN (
		   SELECT subject_id, AVG(rating) AS avg_rating, COUNT(rating) AS rating_count
		   FROM feedback
		   WHERE subject_type = 'mentor' AND rating IS NOT NULL
		   GROUP BY subject_id
		 ) fb ON fb.subject_id = u.id
		 WHERE om.org_id = $1 AND om.role = 'mentor'
		 ORDER BY u.name`, orgID)
	if err != nil {
		return nil, fmt.Errorf("mentoring: list mentor directory: %w", err)
	}
	defer rows.Close()

	out := []MentorDirectoryEntry{}
	for rows.Next() {
		var m MentorDirectoryEntry
		if err := rows.Scan(
			&m.UserID, &m.Name, &m.Email, &m.AvatarURL, &m.JoinedAt, &m.MenteeCount, &m.AvgRating, &m.RatingCount,
			&m.Bio, &m.CurrentRole, &m.YearsOfExperience,
		); err != nil {
			return nil, fmt.Errorf("mentoring: scan mentor directory entry: %w", err)
		}
		m.Skills = []string{}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (r *Repo) GetMentorProfile(ctx context.Context, orgID, mentorID string) (MentorProfile, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT u.id, u.name, u.email, u.avatar_url, u.created_at,
		        COALESCE(mt.mentee_count, 0) AS mentee_count,
		        fb.avg_rating, COALESCE(fb.rating_count, 0) AS rating_count,
		        p.bio, p.current_role, p.years_of_experience,
		        COALESCE(p.mentor_verified, false) AS mentor_verified, p.mentor_verified_at,
		        u.last_active_at, p.linkedin_url, p.github_url, p.portfolio_url
		 FROM org_members om
		 JOIN users u ON u.id = om.user_id
		 LEFT JOIN user_profiles p ON p.user_id = u.id
		 LEFT JOIN (
		   SELECT assigned_to, COUNT(*) AS mentee_count
		   FROM conversations
		   WHERE kind = 'mentorship' AND status = 'assigned'
		   GROUP BY assigned_to
		 ) mt ON mt.assigned_to = u.id
		 LEFT JOIN (
		   SELECT subject_id, AVG(rating) AS avg_rating, COUNT(rating) AS rating_count
		   FROM feedback
		   WHERE subject_type = 'mentor' AND rating IS NOT NULL
		   GROUP BY subject_id
		 ) fb ON fb.subject_id = u.id
		 WHERE om.org_id = $1 AND om.role = 'mentor' AND u.id = $2`,
		orgID, mentorID)

	var m MentorProfile
	if err := row.Scan(
		&m.UserID, &m.Name, &m.Email, &m.AvatarURL, &m.JoinedAt, &m.MenteeCount, &m.AvgRating, &m.RatingCount,
		&m.Bio, &m.CurrentRole, &m.YearsOfExperience, &m.Verified, &m.VerifiedAt,
		&m.LastActiveAt, &m.LinkedIn, &m.GitHub, &m.Portfolio,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return MentorProfile{}, ErrNotFound
		}
		return MentorProfile{}, fmt.Errorf("mentoring: get mentor profile: %w", err)
	}
	m.Skills = []string{}

	respErr := r.pool.QueryRow(ctx,
		`WITH thread AS (
		   SELECT c.id,
		          MIN(m.created_at) FILTER (WHERE m.sender_id = c.requester_id) AS student_first,
		          MIN(m.created_at) FILTER (WHERE m.sender_id = c.assigned_to) AS mentor_first
		   FROM messages m
		   JOIN conversations c ON c.id = m.thread_id
		   WHERE c.org_id = $1 AND c.assigned_to = $2 AND c.kind = 'mentorship' AND m.thread_type = 'mentor_ticket'
		   GROUP BY c.id
		 )
		 SELECT AVG(EXTRACT(EPOCH FROM (mentor_first - student_first)) / 60)
		 FROM thread
		 WHERE student_first IS NOT NULL AND mentor_first IS NOT NULL AND mentor_first > student_first`,
		orgID, mentorID).Scan(&m.AvgResponseMinutes)
	if respErr != nil {
		return MentorProfile{}, fmt.Errorf("mentoring: get mentor avg response time: %w", respErr)
	}

	hoursErr := r.pool.QueryRow(ctx,
		`SELECT SUM(EXTRACT(EPOCH FROM (ce.ends_at - ce.starts_at)) / 3600)
		 FROM calendar_events ce
		 JOIN calendar_event_attendees cea ON cea.event_id = ce.id
		 WHERE ce.org_id = $1 AND cea.user_id = $2 AND ce.event_type = 'mentor_session'
		   AND ce.status != 'cancelled' AND ce.ends_at IS NOT NULL AND ce.starts_at < now()`,
		orgID, mentorID).Scan(&m.TotalMentorshipHours)
	if hoursErr != nil {
		return MentorProfile{}, fmt.Errorf("mentoring: get mentor total hours: %w", hoursErr)
	}

	rankErr := r.pool.QueryRow(ctx,
		`WITH monthly AS (
		   SELECT om.user_id,
		     (SELECT COUNT(DISTINCT ce.id) FROM calendar_events ce
		        JOIN calendar_event_attendees cea ON cea.event_id = ce.id
		        WHERE cea.user_id = om.user_id AND ce.org_id = om.org_id AND ce.event_type = 'mentor_session'
		          AND ce.status != 'cancelled'
		          AND ce.starts_at >= date_trunc('month', now())
		          AND ce.starts_at < date_trunc('month', now()) + interval '1 month'
		     ) AS session_count,
		     (SELECT COUNT(*) FROM feedback fb
		        WHERE fb.subject_id = om.user_id AND fb.subject_type = 'mentor' AND fb.rating IS NOT NULL
		          AND fb.created_at >= date_trunc('month', now())
		          AND fb.created_at < date_trunc('month', now()) + interval '1 month'
		     ) AS rating_count
		   FROM org_members om
		   WHERE om.org_id = $1 AND om.role = 'mentor'
		 ),
		 active AS (
		   SELECT user_id, PERCENT_RANK() OVER (ORDER BY session_count DESC, rating_count DESC) AS pct_rank
		   FROM monthly
		   WHERE session_count > 0 OR rating_count > 0
		 )
		 SELECT pct_rank FROM active WHERE user_id = $2`,
		orgID, mentorID).Scan(&m.PercentileRank)
	if rankErr != nil && !errors.Is(rankErr, pgx.ErrNoRows) {
		return MentorProfile{}, fmt.Errorf("mentoring: get mentor percentile rank: %w", rankErr)
	}

	return m, nil
}

func (r *Repo) SetMentorVerified(ctx context.Context, mentorID string, verified bool, verifiedBy string) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO user_profiles (user_id, mentor_verified, mentor_verified_at, mentor_verified_by)
		 VALUES ($1, $2, CASE WHEN $2 THEN now() ELSE NULL END, $3)
		 ON CONFLICT (user_id) DO UPDATE SET
		   mentor_verified = EXCLUDED.mentor_verified,
		   mentor_verified_at = EXCLUDED.mentor_verified_at,
		   mentor_verified_by = EXCLUDED.mentor_verified_by`,
		mentorID, verified, verifiedBy)
	if err != nil {
		return fmt.Errorf("mentoring: set mentor verified: %w", err)
	}
	return nil
}

const reportColumns = `id, org_id, content_id, reporter_id, reason, description, status,
	resolved_by, resolution_note, resolved_at, created_at`

func scanReport(row rowScanner) (Report, error) {
	var rep Report
	err := row.Scan(&rep.ID, &rep.OrgID, &rep.MentorID, &rep.ReporterID, &rep.Reason,
		&rep.Description, &rep.Status, &rep.ResolvedBy, &rep.ResolutionNote, &rep.ResolvedAt, &rep.CreatedAt)

	return rep, err
}

func (r *Repo) CreateReport(ctx context.Context, rep Report) (Report, error) {
	rep.Status = ReportStatusOpen
	row := r.pool.QueryRow(ctx,
		`INSERT INTO content_reports (org_id, reporter_id, content_type, content_id, reason, description, status)
		 VALUES ($1,$2,'mentor',$3,$4,$5,$6)
		 RETURNING `+reportColumns,
		rep.OrgID, rep.ReporterID, rep.MentorID, rep.Reason, rep.Description, rep.Status)
	created, err := scanReport(row)
	if err != nil {
		return Report{}, fmt.Errorf("mentoring: create report: %w", err)
	}
	return created, nil
}

func (r *Repo) ListReports(ctx context.Context, orgID string, status *string) ([]Report, error) {
	args := []any{orgID}
	where := "WHERE org_id = $1 AND content_type = 'mentor'"
	if status != nil && *status != "" {
		where += " AND status = $2"
		args = append(args, *status)
	}
	rows, err := r.pool.Query(ctx, `SELECT `+reportColumns+` FROM content_reports `+where+` ORDER BY created_at DESC`, args...)
	if err != nil {
		return nil, fmt.Errorf("mentoring: list reports: %w", err)
	}
	defer rows.Close()
	out := []Report{}
	for rows.Next() {
		rep, err := scanReport(rows)
		if err != nil {
			return nil, fmt.Errorf("mentoring: scan report: %w", err)
		}
		out = append(out, rep)
	}
	return out, rows.Err()
}

func (r *Repo) ResolveReport(ctx context.Context, orgID, reportID, resolvedBy, status, note string) (Report, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE content_reports
		 SET status = $1, resolved_by = $2, resolution_note = $3, resolved_at = now()
		 WHERE id = $4 AND org_id = $5 AND content_type = 'mentor'
		 RETURNING `+reportColumns,
		status, resolvedBy, note, reportID, orgID)
	rep, err := scanReport(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Report{}, ErrNotFound
		}
		return Report{}, fmt.Errorf("mentoring: resolve report: %w", err)
	}
	return rep, nil
}

func (r *Repo) ListReportsByTicket(ctx context.Context, ticketID string) ([]Report, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT cr.id, cr.org_id, cr.content_id, cr.reporter_id, cr.reason, cr.description, cr.status,
		        cr.resolved_by, cr.resolution_note, cr.resolved_at, cr.created_at
		 FROM content_reports cr
		 JOIN conversations c ON c.id = $1
		 WHERE cr.content_type = 'mentor' AND cr.content_id = c.assigned_to
		 ORDER BY cr.created_at DESC`, ticketID)
	if err != nil {
		return nil, fmt.Errorf("mentoring: list reports by ticket: %w", err)
	}
	defer rows.Close()
	out := []Report{}
	for rows.Next() {
		rep, err := scanReport(rows)
		if err != nil {
			return nil, fmt.Errorf("mentoring: scan report: %w", err)
		}
		out = append(out, rep)
	}
	return out, rows.Err()
}

const mentorConversationColumns = `id, org_id, requester_id, counterpart_id, created_at, created_at`

func scanMentorConversation(row rowScanner) (MentorConversation, error) {
	var c MentorConversation
	var createdAt1, createdAt2 time.Time
	err := row.Scan(&c.ID, &c.OrgID, &c.StudentID, &c.MentorID, &createdAt1, &createdAt2)
	if err == nil {
		c.CreatedAt = createdAt1
		c.UpdatedAt = createdAt2
	}
	return c, err
}

func (r *Repo) GetOrCreateConversation(ctx context.Context, orgID, studentID, mentorID string) (MentorConversation, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO conversations (org_id, kind, requester_id, counterpart_id, status)
		 VALUES ($1,'direct',$2,$3,'open')
		 ON CONFLICT (org_id, requester_id, counterpart_id) WHERE kind = 'direct' DO UPDATE SET created_at = created_at
		 RETURNING `+mentorConversationColumns,
		orgID, studentID, mentorID)
	c, err := scanMentorConversation(row)
	if err != nil {
		return MentorConversation{}, fmt.Errorf("mentoring: get or create conversation: %w", err)
	}
	return c, nil
}

func (r *Repo) GetConversation(ctx context.Context, orgID, conversationID string) (MentorConversation, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+mentorConversationColumns+` FROM conversations WHERE id = $1 AND org_id = $2 AND kind = 'direct'`,
		conversationID, orgID)
	c, err := scanMentorConversation(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return MentorConversation{}, ErrNotFound
		}
		return MentorConversation{}, fmt.Errorf("mentoring: get conversation: %w", err)
	}
	return c, nil
}

func (r *Repo) ListMyConversations(ctx context.Context, orgID, userID string, p pagination.Params) (pagination.Page[MentorConversation], error) {
	page, err := pagination.Query(ctx, r.pool, p, pagination.Keyset[MentorConversation]{
		Select: `SELECT ` + mentorConversationColumns + ` FROM conversations
		 WHERE org_id = $1 AND kind = 'direct' AND (requester_id = $2 OR counterpart_id = $2)`,
		Args:    []any{orgID, userID},
		TimeCol: "created_at",
		IDCol:   "id",
		Scan:    func(row pgx.Rows) (MentorConversation, error) { return scanMentorConversation(row) },
		Key:     func(c MentorConversation) (time.Time, string) { return c.CreatedAt, c.ID },
	})
	if err != nil {
		return pagination.Page[MentorConversation]{}, fmt.Errorf("mentoring: list my conversations: %w", err)
	}
	return page, nil
}

const directMessageColumns = `id, org_id, thread_id, sender_id, body, created_at`

func scanDirectMessage(row rowScanner) (DirectMessage, error) {
	var m DirectMessage
	err := row.Scan(&m.ID, &m.OrgID, &m.ConversationID, &m.SenderID, &m.Body, &m.CreatedAt)
	return m, err
}

func (r *Repo) CreateDirectMessage(ctx context.Context, orgID, conversationID, senderID, body string) (DirectMessage, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO messages (org_id, thread_type, thread_id, sender_id, body)
		 VALUES ($1,'mentor_conversation',$2,$3,$4)
		 RETURNING `+directMessageColumns,
		orgID, conversationID, senderID, body)
	m, err := scanDirectMessage(row)
	if err != nil {
		return DirectMessage{}, fmt.Errorf("mentoring: create direct message: %w", err)
	}
	return m, nil
}

func (r *Repo) ListDirectMessages(ctx context.Context, orgID, conversationID string, p pagination.Params) (pagination.Page[DirectMessage], error) {
	page, err := pagination.Query(ctx, r.pool, p, pagination.Keyset[DirectMessage]{
		Select: `SELECT ` + directMessageColumns + ` FROM messages
		 WHERE org_id = $1 AND thread_type = 'mentor_conversation' AND thread_id = $2`,
		Args:    []any{orgID, conversationID},
		TimeCol: "created_at",
		IDCol:   "id",
		Scan:    func(row pgx.Rows) (DirectMessage, error) { return scanDirectMessage(row) },
		Key:     func(m DirectMessage) (time.Time, string) { return m.CreatedAt, m.ID },
	})
	if err != nil {
		return pagination.Page[DirectMessage]{}, fmt.Errorf("mentoring: list direct messages: %w", err)
	}
	return page, nil
}

const changeRequestColumns = `id, org_id, subject_id, requester_id, requested_change->>'reason' as reason, status,
	reviewed_by, review_note, reviewed_at, created_at`

func scanChangeRequest(row rowScanner) (ChangeRequest, error) {
	var cr ChangeRequest
	err := row.Scan(&cr.ID, &cr.OrgID, &cr.TicketID, &cr.StudentID, &cr.Reason, &cr.Status,
		&cr.ReviewedBy, &cr.ReviewNote, &cr.ReviewedAt, &cr.CreatedAt)
	return cr, err
}

func (r *Repo) CreateChangeRequest(ctx context.Context, cr ChangeRequest) (ChangeRequest, error) {
	cr.Status = ChangeRequestStatusPending
	requestedChange, _ := json.Marshal(map[string]string{"reason": cr.Reason})
	row := r.pool.QueryRow(ctx,
		`INSERT INTO change_requests (org_id, kind, requester_id, subject_type, subject_id, requested_change, status)
		 VALUES ($1,'mentor_reassignment',$2,'mentor_ticket',$3,$4,$5)
		 RETURNING id, org_id, subject_id, requester_id, requested_change->>'reason' as reason, status,
		          reviewed_by, review_note, reviewed_at, created_at`,
		cr.OrgID, cr.StudentID, cr.TicketID, requestedChange, cr.Status)
	created, err := scanChangeRequest(row)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ChangeRequest{}, ErrChangeRequestPending
		}
		return ChangeRequest{}, fmt.Errorf("mentoring: create change request: %w", err)
	}
	return created, nil
}

func (r *Repo) ListChangeRequests(ctx context.Context, orgID string, status *string, p pagination.Params) (pagination.Page[ChangeRequest], error) {
	query := `SELECT id, org_id, subject_id, requester_id, requested_change->>'reason' as reason, status,
		        reviewed_by, review_note, reviewed_at, created_at
		 FROM change_requests WHERE org_id = $1 AND kind = 'mentor_reassignment'`
	args := []any{orgID}
	if status != nil && *status != "" {
		args = append(args, *status)
		query += fmt.Sprintf(" AND status = $%d", len(args))
	}
	page, err := pagination.Query(ctx, r.pool, p, pagination.Keyset[ChangeRequest]{
		Select:  query,
		Args:    args,
		TimeCol: "created_at",
		IDCol:   "id",
		Scan:    func(row pgx.Rows) (ChangeRequest, error) { return scanChangeRequest(row) },
		Key:     func(c ChangeRequest) (time.Time, string) { return c.CreatedAt, c.ID },
	})
	if err != nil {
		return pagination.Page[ChangeRequest]{}, fmt.Errorf("mentoring: list change requests: %w", err)
	}
	return page, nil
}

func (r *Repo) ListChangeRequestsByTicket(ctx context.Context, ticketID string) ([]ChangeRequest, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, org_id, subject_id, requester_id, requested_change->>'reason' as reason, status,
		        reviewed_by, review_note, reviewed_at, created_at
		 FROM change_requests
		 WHERE kind = 'mentor_reassignment' AND subject_type = 'mentor_ticket' AND subject_id = $1
		 ORDER BY created_at DESC`, ticketID)
	if err != nil {
		return nil, fmt.Errorf("mentoring: list change requests by ticket: %w", err)
	}
	defer rows.Close()
	out := []ChangeRequest{}
	for rows.Next() {
		cr, err := scanChangeRequest(rows)
		if err != nil {
			return nil, fmt.Errorf("mentoring: scan change request: %w", err)
		}
		out = append(out, cr)
	}
	return out, rows.Err()
}

func (r *Repo) GetChangeRequest(ctx context.Context, orgID, requestID string) (ChangeRequest, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT id, org_id, subject_id, requester_id, requested_change->>'reason' as reason, status,
		        reviewed_by, review_note, reviewed_at, created_at
		 FROM change_requests
		 WHERE id = $1 AND org_id = $2 AND kind = 'mentor_reassignment'`, requestID, orgID)
	cr, err := scanChangeRequest(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ChangeRequest{}, ErrNotFound
		}
		return ChangeRequest{}, fmt.Errorf("mentoring: get change request: %w", err)
	}
	return cr, nil
}

func (r *Repo) DenyChangeRequest(ctx context.Context, orgID, requestID, reviewedBy, note string) (ChangeRequest, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE change_requests
		 SET status = $1, reviewed_by = $2, review_note = $3, reviewed_at = now()
		 WHERE id = $4 AND org_id = $5 AND kind = 'mentor_reassignment' AND status = $6
		 RETURNING id, org_id, subject_id, requester_id, requested_change->>'reason' as reason, status,
		          reviewed_by, review_note, reviewed_at, created_at`,
		ChangeRequestStatusDenied, reviewedBy, note, requestID, orgID, ChangeRequestStatusPending)
	cr, err := scanChangeRequest(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ChangeRequest{}, ErrNotFound
		}
		return ChangeRequest{}, fmt.Errorf("mentoring: deny change request: %w", err)
	}
	return cr, nil
}

func (r *Repo) ApproveChangeRequest(ctx context.Context, orgID, requestID, reviewedBy, note string) (ChangeRequest, tickets.Ticket, error) {
	var cr ChangeRequest
	var t tickets.Ticket
	err := r.tx(ctx, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx,
			`UPDATE change_requests
			 SET status = $1, reviewed_by = $2, review_note = $3, reviewed_at = now()
			 WHERE id = $4 AND org_id = $5 AND kind = 'mentor_reassignment' AND status = $6
			 RETURNING id, org_id, subject_id, requester_id, requested_change->>'reason' as reason, status,
			          reviewed_by, review_note, reviewed_at, created_at`,
			ChangeRequestStatusApproved, reviewedBy, note, requestID, orgID, ChangeRequestStatusPending)
		var txErr error
		cr, txErr = scanChangeRequest(row)
		if txErr != nil {
			if errors.Is(txErr, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("update change request: %w", txErr)
		}

		ticketRow := tx.QueryRow(ctx,
			`UPDATE conversations
			 SET status = 'open', assigned_to = NULL, escalation_level = 0
			 WHERE id = $1 AND org_id = $2 AND kind = 'mentorship'
			 RETURNING `+tickets.TicketColumns,
			cr.TicketID, orgID)
		t, txErr = tickets.ScanTicket(ticketRow)
		if txErr != nil {
			return fmt.Errorf("reopen ticket %s: %w", cr.TicketID, txErr)
		}
		return nil
	})
	if err != nil {
		return ChangeRequest{}, tickets.Ticket{}, err
	}
	return cr, t, nil
}

type StoredPaymentEvent struct {
	Provider, EventID string
	Payload           []byte
}

func (r *Repo) ClaimPaymentEventForReplay(ctx context.Context, eventRowID string) (StoredPaymentEvent, error) {
	var e StoredPaymentEvent
	err := r.pool.QueryRow(ctx,
		`UPDATE payment_events SET processed_at = NULL, error = NULL
		  WHERE id = $1 AND (processed_at IS NULL OR error IS NOT NULL)
		  RETURNING provider, event_id, payload`, eventRowID,
	).Scan(&e.Provider, &e.EventID, &e.Payload)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StoredPaymentEvent{}, ErrNotReplayable
		}
		return StoredPaymentEvent{}, fmt.Errorf("mentoring: claim payment event for replay: %w", err)
	}
	return e, nil
}

func (r *Repo) PaymentEventOutcome(ctx context.Context, eventRowID string) (string, error) {
	var msg *string
	if err := r.pool.QueryRow(ctx, `SELECT error FROM payment_events WHERE id = $1`, eventRowID).Scan(&msg); err != nil {
		return "", fmt.Errorf("mentoring: payment event outcome: %w", err)
	}
	if msg == nil {
		return "", nil
	}
	return *msg, nil
}

func (r *Repo) MarkPurchaseCountryMismatch(ctx context.Context, id, paymentRef, reason string) error {
	if _, err := r.pool.Exec(ctx,
		`UPDATE purchases SET status = $2, payment_ref = $3, failure_reason = $4, updated_at = now()
		 WHERE id = $1 AND status IN ($5, $6, $2)`,
		id, PurchaseStatusRefunding, paymentRef, reason, PurchaseStatusPending, PurchaseStatusFailed); err != nil {
		return fmt.Errorf("mentoring: mark country mismatch: %w", err)
	}
	return nil
}
