package platformpayments

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/billing"
	"github.com/mindforge/backend/internal/platformaudit"
	"github.com/nayanjaiswal1/kit/pagination"
)

const (
	actionRefundRequested = "payment.refund_requested"
	actionRefunded        = "payment.refunded"
	actionReplayed        = "payment.webhook_replayed"

	productCourse      = "course"
	productSessionPack = "session_pack"

	statusCompleted = "completed"
	statusRefunding = "refunding"
	statusRefunded  = "refunded"
)

var (
	ErrNotFound      = errors.New("platformpayments: not found")
	ErrNotRefundable = errors.New("platformpayments: purchase cannot be refunded")
	ErrNotReplayable = errors.New("platformpayments: event is not replayable")
)

type Refunder interface {
	Refund(ctx context.Context, orgID, purchaseID string) error
}

type RefundFunc func(ctx context.Context, orgID, purchaseID string) error

func (f RefundFunc) Refund(ctx context.Context, orgID, purchaseID string) error {
	return f(ctx, orgID, purchaseID)
}

type Replayer interface {
	ReplayEvent(ctx context.Context, eventID string) (string, error)
}

type Service struct {
	pool     *pgxpool.Pool
	courses  Refunder
	packs    Refunder
	replayer Replayer

	notReplayable func(error) bool
}

func New(pool *pgxpool.Pool, courses, packs Refunder, replayer Replayer, notReplayable func(error) bool) *Service {
	return &Service{pool: pool, courses: courses, packs: packs, replayer: replayer, notReplayable: notReplayable}
}

type PurchaseFilter struct {
	Search   string
	Status   string
	Provider string
}

type Purchase struct {
	ID            string     `json:"id"`
	OrgID         string     `json:"org_id"`
	OrgName       string     `json:"org_name"`
	UserID        string     `json:"user_id"`
	UserEmail     string     `json:"user_email"`
	ProductType   string     `json:"product_type"`
	ProductName   string     `json:"product_name"`
	AmountCents   int        `json:"amount_cents"`
	DiscountCents int        `json:"discount_cents"`
	Currency      string     `json:"currency"`
	Provider      string     `json:"provider"`
	ProviderRef   string     `json:"provider_ref"`
	PaymentRef    *string    `json:"payment_ref"`
	Status        string     `json:"status"`
	CreatedAt     time.Time  `json:"created_at"`
	PurchasedAt   time.Time  `json:"purchased_at"`
	RefundedAt    *time.Time `json:"refunded_at"`
}

const purchaseSelect = `SELECT p.id::text, p.org_id::text, o.name, p.user_id::text, u.email, p.product_type,
	       COALESCE(c.title, cp.name, ''), p.amount_cents, p.discount_cents, p.currency, p.provider,
	       p.provider_ref, p.payment_ref, p.status, p.created_at, p.purchased_at, p.refunded_at
	  FROM purchases p
	  JOIN organizations o ON o.id = p.org_id
	  JOIN users u ON u.id = p.user_id
	  LEFT JOIN courses c ON c.id = p.course_id
	  LEFT JOIN session_credit_packs cp ON cp.id = p.pack_id`

func scanPurchase(rows pgx.Row) (Purchase, error) {
	var p Purchase
	err := rows.Scan(&p.ID, &p.OrgID, &p.OrgName, &p.UserID, &p.UserEmail, &p.ProductType, &p.ProductName,
		&p.AmountCents, &p.DiscountCents, &p.Currency, &p.Provider, &p.ProviderRef, &p.PaymentRef,
		&p.Status, &p.CreatedAt, &p.PurchasedAt, &p.RefundedAt)
	return p, err
}

func (s *Service) ListPurchases(ctx context.Context, p pagination.Params, f PurchaseFilter) (pagination.Page[Purchase], error) {
	search := strings.TrimSpace(f.Search)
	var asUUID *string
	if _, err := uuid.Parse(search); err == nil {
		asUUID = &search
	}
	page, err := pagination.Query(ctx, s.pool, p, pagination.Keyset[Purchase]{
		Select: purchaseSelect + `
		 WHERE ($1 = '' OR u.email = lower($1) OR p.provider_ref = $1 OR p.payment_ref = $1
		        OR ($2::uuid IS NOT NULL AND (p.id = $2::uuid OR p.user_id = $2::uuid)))
		   AND ($3 = '' OR p.status = $3)
		   AND ($4 = '' OR p.provider = $4)`,
		Args:    []any{search, asUUID, f.Status, f.Provider},
		TimeCol: "p.created_at",
		IDCol:   "p.id",
		Scan:    func(rows pgx.Rows) (Purchase, error) { return scanPurchase(rows) },
		Key:     func(p Purchase) (time.Time, string) { return p.CreatedAt, p.ID },
	})
	if err != nil {
		return page, fmt.Errorf("platformpayments: list purchases: %w", err)
	}
	return page, nil
}

type Event struct {
	ID            string     `json:"id"`
	Provider      string     `json:"provider"`
	EventID       string     `json:"event_id"`
	EventType     string     `json:"event_type"`
	ProviderRef   *string    `json:"provider_ref"`
	PurchaseID    *string    `json:"purchase_id"`
	ReceivedAt    time.Time  `json:"received_at"`
	ProcessedAt   *time.Time `json:"processed_at"`
	Error         *string    `json:"error"`
	DeliveryCount int        `json:"delivery_count"`

	Replayable bool `json:"replayable"`
}

const eventSelect = `SELECT e.id::text, e.provider, e.event_id, e.event_type, e.provider_ref, e.purchase_id::text,
	       e.received_at, e.processed_at, e.error, e.delivery_count,
	       (e.processed_at IS NULL OR e.error IS NOT NULL)
	  FROM payment_events e`

func scanEvent(rows pgx.Row) (Event, error) {
	var e Event
	err := rows.Scan(&e.ID, &e.Provider, &e.EventID, &e.EventType, &e.ProviderRef, &e.PurchaseID,
		&e.ReceivedAt, &e.ProcessedAt, &e.Error, &e.DeliveryCount, &e.Replayable)
	return e, err
}

type PurchaseDetail struct {
	Purchase
	Events []Event `json:"events"`
}

func (s *Service) GetPurchase(ctx context.Context, id string) (*PurchaseDetail, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrNotFound
	}
	p, err := scanPurchase(s.pool.QueryRow(ctx, purchaseSelect+` WHERE p.id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("platformpayments: get purchase: %w", err)
	}
	d := PurchaseDetail{Purchase: p, Events: []Event{}}
	rows, err := s.pool.Query(ctx, eventSelect+`
		 WHERE e.purchase_id = $1 OR (e.provider = $2 AND e.provider_ref = $3)
		 ORDER BY e.received_at, e.id LIMIT 100`, p.ID, p.Provider, p.ProviderRef)
	if err != nil {
		return nil, fmt.Errorf("platformpayments: purchase events: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		e, err := scanEvent(rows)
		if err != nil {
			return nil, fmt.Errorf("platformpayments: scan event: %w", err)
		}
		d.Events = append(d.Events, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("platformpayments: purchase events: %w", err)
	}
	return &d, nil
}

const (
	EventsFailed    = "failed"
	EventsDuplicate = "duplicate"
	EventsAll       = "all"
)

const inFlight = time.Minute

func (s *Service) ListEvents(ctx context.Context, p pagination.Params, filter string) (pagination.Page[Event], error) {
	var where string
	switch filter {
	case EventsFailed:
		where = ` WHERE (e.error IS NOT NULL OR (e.processed_at IS NULL AND e.received_at < now() - interval '1 minute'))`
	case EventsDuplicate:
		where = ` WHERE e.delivery_count > 1`
	case EventsAll, "":
		where = ` WHERE TRUE`
	default:
		return pagination.Page[Event]{}, fmt.Errorf("platformpayments: unknown event filter %q", filter)
	}
	page, err := pagination.Query(ctx, s.pool, p, pagination.Keyset[Event]{
		Select:  eventSelect + where,
		TimeCol: "e.received_at",
		IDCol:   "e.id",
		Scan:    func(rows pgx.Rows) (Event, error) { return scanEvent(rows) },
		Key:     func(e Event) (time.Time, string) { return e.ReceivedAt, e.ID },
	})
	if err != nil {
		return page, fmt.Errorf("platformpayments: list events: %w", err)
	}
	return page, nil
}

type RefundResult struct {
	Status string `json:"status"`

	AlreadyRefunded bool `json:"already_refunded"`
}

type refundTarget struct {
	orgID, productType, status, provider string
	paymentRef                           *string
	amountCents                          int
}

func (s *Service) Refund(ctx context.Context, actorID, purchaseID, reason string) (RefundResult, error) {
	if _, err := uuid.Parse(purchaseID); err != nil {
		return RefundResult{}, ErrNotFound
	}
	var t refundTarget
	err := s.pool.QueryRow(ctx,
		`SELECT org_id::text, product_type, status, provider, payment_ref, amount_cents FROM purchases WHERE id = $1`,
		purchaseID).Scan(&t.orgID, &t.productType, &t.status, &t.provider, &t.paymentRef, &t.amountCents)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return RefundResult{}, ErrNotFound
		}
		return RefundResult{}, fmt.Errorf("platformpayments: load purchase: %w", err)
	}
	if t.status == statusRefunded {
		return RefundResult{Status: statusRefunded, AlreadyRefunded: true}, nil
	}
	if t.status != statusCompleted && t.status != statusRefunding {
		return RefundResult{}, fmt.Errorf("%w: only a completed purchase can be refunded", ErrNotRefundable)
	}
	refunder := s.courses
	if t.productType == productSessionPack {
		refunder = s.packs
	}

	entry := platformaudit.Entry{
		ActorID: actorID, TargetType: platformaudit.TargetPurchase, TargetID: purchaseID,
		Before: map[string]any{"status": t.status},
	}
	entry.Action, entry.After = actionRefundRequested, map[string]any{"reason": reason, "amount_cents": t.amountCents, "provider": t.provider}
	if err := platformaudit.Record(ctx, s.pool, entry); err != nil {
		return RefundResult{}, err
	}
	if err := refunder.Refund(ctx, t.orgID, purchaseID); err != nil {
		return RefundResult{}, fmt.Errorf("platformpayments: refund: %w", err)
	}
	entry.Action, entry.After = actionRefunded, map[string]any{"status": statusRefunded, "reason": reason}
	if err := platformaudit.Record(ctx, s.pool, entry); err != nil {
		return RefundResult{}, err
	}
	return RefundResult{Status: statusRefunded}, nil
}

type ReplayResult struct {
	Error string `json:"error"`
}

func (s *Service) Replay(ctx context.Context, actorID, eventID string) (ReplayResult, error) {
	if _, err := uuid.Parse(eventID); err != nil {
		return ReplayResult{}, ErrNotFound
	}
	outcome, err := s.replayer.ReplayEvent(ctx, eventID)
	if err != nil {
		if s.notReplayable(err) {
			return ReplayResult{}, ErrNotReplayable
		}
		return ReplayResult{}, fmt.Errorf("platformpayments: replay: %w", err)
	}
	if err := platformaudit.Record(ctx, s.pool, platformaudit.Entry{
		ActorID: actorID, Action: actionReplayed, TargetType: platformaudit.TargetPaymentEvent, TargetID: eventID,
		After: map[string]any{"error": outcome},
	}); err != nil {
		return ReplayResult{}, err
	}
	return ReplayResult{Error: outcome}, nil
}

const (
	ByDay  = "day"
	ByWeek = "week"
)

type RevenuePoint struct {
	Bucket       time.Time `json:"bucket"`
	Currency     string    `json:"currency"`
	GrossCents   int64     `json:"gross_cents"`
	RefundCents  int64     `json:"refund_cents"`
	NetCents     int64     `json:"net_cents"`
	Sales        int       `json:"sales"`
	RefundsCount int       `json:"refunds"`
}

func (s *Service) Revenue(ctx context.Context, granularity string, days int) ([]RevenuePoint, error) {
	if granularity != ByDay && granularity != ByWeek {
		return nil, fmt.Errorf("platformpayments: unknown granularity %q", granularity)
	}
	rows, err := s.pool.Query(ctx, `
		WITH sales AS (
		  SELECT date_trunc($1, purchased_at AT TIME ZONE 'UTC') AS bucket, currency,
		         sum(amount_cents - tax_cents)::bigint AS cents, count(*)::int AS n, 0::bigint AS rcents, 0 AS rn
		    FROM purchases
		   WHERE status IN ('completed', 'refunding', 'refunded')
		     AND purchased_at >= date_trunc($1, (now() - make_interval(days => $2)) AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'
		   GROUP BY 1, 2
		), refunds AS (
		  SELECT date_trunc($1, r.at AT TIME ZONE 'UTC') AS bucket, r.currency, 0::bigint, 0, sum(r.cents)::bigint, count(*)::int
		    FROM (
		      SELECT i.issued_at AS at, p.currency, i.total_cents - i.tax_cents AS cents
		        FROM invoices i JOIN purchases p ON p.id = i.purchase_id
		       WHERE i.kind = 'credit_note'
		      UNION ALL
		      SELECT p.refunded_at, p.currency, p.amount_cents - p.tax_cents - `+billing.CreditedCentsSQL+`
		        FROM purchases p
		       WHERE p.status = 'refunded' AND p.refunded_at IS NOT NULL
		    ) r
		   WHERE r.cents > 0 AND r.at >= date_trunc($1, (now() - make_interval(days => $2)) AT TIME ZONE 'UTC') AT TIME ZONE 'UTC'
		   GROUP BY 1, 2
		)
		SELECT bucket AT TIME ZONE 'UTC', currency, sum(cents)::bigint, sum(rcents)::bigint, sum(n)::int, sum(rn)::int
		  FROM (SELECT * FROM sales UNION ALL SELECT * FROM refunds) u
		 GROUP BY bucket, currency
		 ORDER BY bucket DESC, currency`, granularity, days)
	if err != nil {
		return nil, fmt.Errorf("platformpayments: revenue: %w", err)
	}
	defer rows.Close()
	out := []RevenuePoint{}
	for rows.Next() {
		var r RevenuePoint
		if err := rows.Scan(&r.Bucket, &r.Currency, &r.GrossCents, &r.RefundCents, &r.Sales, &r.RefundsCount); err != nil {
			return nil, fmt.Errorf("platformpayments: scan revenue: %w", err)
		}
		r.NetCents = r.GrossCents - r.RefundCents
		out = append(out, r)
	}
	return out, rows.Err()
}

func parseDays(raw string) (int, bool) {
	n, err := strconv.Atoi(raw)
	return n, err == nil && n >= 1 && n <= maxDays
}
