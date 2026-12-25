package billing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nayanjaiswal1/kit/pagination"
)

const (
	kindInvoice    = "invoice"
	kindCreditNote = "credit_note"
)

const (
	CreditedCentsSQL = `COALESCE((SELECT sum(cn.total_cents - cn.tax_cents) FROM invoices cn WHERE cn.purchase_id = p.id AND cn.kind = 'credit_note'), 0)`
	RefundedCentsSQL = `CASE WHEN p.status = 'refunded' THEN p.amount_cents - p.tax_cents ELSE ` + CreditedCentsSQL + ` END`
)

var numberPrefix = map[string]string{kindInvoice: "INV", kindCreditNote: "CN"}

type Invoice struct {
	ID         string          `json:"id" db:"id"`
	Kind       string          `json:"kind" db:"kind"`
	Number     string          `json:"number" db:"number"`
	ForNumber  *string         `json:"for_number" db:"for_number"`
	TotalCents int             `json:"total_cents" db:"total_cents"`
	TaxCents   int             `json:"tax_cents" db:"tax_cents"`
	Currency   string          `json:"currency" db:"currency"`
	Details    json.RawMessage `json:"details" db:"details"`
	IssuedAt   time.Time       `json:"issued_at" db:"issued_at"`
}

type purchase struct {
	ID, OrgID, UserID, ProductType, Currency string
	CourseID                                 *string
	AmountCents, TaxCents, RateBP            int
	TaxName                                  *string
	Billing                                  json.RawMessage
	Item                                     string
	InstructorID                             *string
}

func loadPurchase(ctx context.Context, tx pgx.Tx, id string) (purchase, error) {
	p := purchase{ID: id}
	if err := tx.QueryRow(ctx,
		`SELECT p.org_id::text, p.user_id::text, p.product_type, p.currency, p.course_id::text, p.amount_cents, p.tax_cents, p.tax_rate_bp, p.tax_name, p.billing,
		        COALESCE(c.title, k.name, 'Purchase'), c.creator_id::text
		   FROM purchases p LEFT JOIN courses c ON c.id = p.course_id LEFT JOIN session_credit_packs k ON k.id = p.pack_id WHERE p.id = $1 FOR UPDATE OF p`, id).
		Scan(&p.OrgID, &p.UserID, &p.ProductType, &p.Currency, &p.CourseID, &p.AmountCents, &p.TaxCents, &p.RateBP, &p.TaxName, &p.Billing, &p.Item, &p.InstructorID); err != nil {
		return p, fmt.Errorf("billing: load purchase: %w", err)
	}
	return p, nil
}

func nextNumber(ctx context.Context, tx pgx.Tx, kind string) (string, error) {
	var year, n int
	if err := tx.QueryRow(ctx,
		`INSERT INTO invoice_counters (kind, year, last_number) VALUES ($1, extract(year FROM now())::int, 1)
		 ON CONFLICT (kind, year) DO UPDATE SET last_number = invoice_counters.last_number + 1 RETURNING year, last_number`, kind).Scan(&year, &n); err != nil {
		return "", fmt.Errorf("billing: next number: %w", err)
	}
	return fmt.Sprintf("%s-%d-%06d", numberPrefix[kind], year, n), nil
}

func issueInvoice(ctx context.Context, tx pgx.Tx, p purchase, seller Seller) error {
	if seller.Name == "" {
		if err := tx.QueryRow(ctx, `SELECT name FROM organizations WHERE id = $1`, p.OrgID).Scan(&seller.Name); err != nil {
			return fmt.Errorf("billing: seller: %w", err)
		}
	}
	buyer := p.Billing
	if len(buyer) == 0 {
		var name string
		if err := tx.QueryRow(ctx, `SELECT name FROM users WHERE id = $1`, p.UserID).Scan(&name); err != nil {
			return fmt.Errorf("billing: buyer: %w", err)
		}
		buyer, _ = json.Marshal(Profile{Name: name})
	}
	number, err := nextNumber(ctx, tx, kindInvoice)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO invoices (org_id, user_id, purchase_id, kind, number, total_cents, tax_cents, currency, details) VALUES ($1, $2, $3, 'invoice', $4, $5, $6, $7, $8)`,
		p.OrgID, p.UserID, p.ID, number, p.AmountCents, p.TaxCents, p.Currency,
		map[string]any{"seller": seller, "buyer": buyer, "item": p.Item, "tax_name": p.TaxName, "tax_rate_bp": p.RateBP}); err != nil {
		return fmt.Errorf("billing: issue invoice: %w", err)
	}
	return nil
}

func (s *Service) Credited(ctx context.Context, purchaseID string) (cents int, err error) {
	if err := s.pool.QueryRow(ctx, `SELECT COALESCE(sum(total_cents), 0)::int FROM invoices WHERE purchase_id = $1 AND kind = 'credit_note'`, purchaseID).Scan(&cents); err != nil {
		return 0, fmt.Errorf("billing: credited so far: %w", err)
	}
	return cents, nil
}

type creditNote struct {
	ID            string
	CreditedCents int
}

func issueCreditNote(ctx context.Context, tx pgx.Tx, p purchase, refund func(credited int) int) (*creditNote, error) {
	var invoiceID string
	var credited, creditedTax int
	var details json.RawMessage
	err := tx.QueryRow(ctx,
		`SELECT i.id::text, i.details, COALESCE(sum(c.total_cents), 0)::int, COALESCE(sum(c.tax_cents), 0)::int
		   FROM invoices i LEFT JOIN invoices c ON c.invoice_id = i.id WHERE i.purchase_id = $1 AND i.kind = 'invoice' GROUP BY i.id`, p.ID).
		Scan(&invoiceID, &details, &credited, &creditedTax)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("billing: invoice to credit: %w", err)
	}
	amount := min(refund(credited), p.AmountCents-credited)
	if amount <= 0 {
		return nil, nil
	}
	total := credited + amount
	number, err := nextNumber(ctx, tx, kindCreditNote)
	if err != nil {
		return nil, err
	}
	note := creditNote{CreditedCents: total}
	if err := tx.QueryRow(ctx,
		`INSERT INTO invoices (org_id, user_id, purchase_id, invoice_id, kind, number, total_cents, tax_cents, currency, details)
		 VALUES ($1, $2, $3, $4, 'credit_note', $5, $6, $7, $8, $9) RETURNING id::text`,
		p.OrgID, p.UserID, p.ID, invoiceID, number, amount, portion(p.TaxCents, total, p.AmountCents)-creditedTax, p.Currency, details).Scan(&note.ID); err != nil {
		return nil, fmt.Errorf("billing: issue credit note: %w", err)
	}
	return &note, nil
}

func portion(value, part, whole int) int {
	return int((int64(value)*int64(part) + int64(whole)/2) / int64(whole))
}

const invoiceSQL = `SELECT i.id::text, i.kind, i.number, o.number AS for_number, i.total_cents, i.tax_cents, i.currency, i.details, i.issued_at
	FROM invoices i LEFT JOIN invoices o ON o.id = i.invoice_id`

func (s *Service) MyInvoices(ctx context.Context, userID string, p pagination.Params) (pagination.Page[Invoice], error) {
	return pagination.Query(ctx, s.pool, p, pagination.Keyset[Invoice]{
		Select: invoiceSQL + ` WHERE i.user_id = $1`, Args: []any{userID}, TimeCol: "i.issued_at", IDCol: "i.id",
		Scan: func(rows pgx.Rows) (Invoice, error) { return pgx.RowToStructByName[Invoice](rows) },
		Key:  func(i Invoice) (time.Time, string) { return i.IssuedAt, i.ID },
	})
}

func (s *Service) Invoice(ctx context.Context, orgID, userID, id string, orgWide bool) (Invoice, error) {
	rows, err := s.pool.Query(ctx, invoiceSQL+` WHERE i.id = $1 AND (i.user_id = $2 OR ($3 AND i.org_id = $4))`, id, userID, orgWide, orgID)
	if err != nil {
		return Invoice{}, fmt.Errorf("billing: invoice: %w", err)
	}
	i, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[Invoice])
	if errors.Is(err, pgx.ErrNoRows) {
		return Invoice{}, ErrNotFound
	}
	if err != nil {
		return Invoice{}, fmt.Errorf("billing: invoice row: %w", err)
	}
	return i, nil
}
