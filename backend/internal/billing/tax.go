package billing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nayanjaiswal1/kit/pagination"
)

var (
	countryPattern = regexp.MustCompile(`^[A-Z]{2}$`)
	regionPattern  = regexp.MustCompile(`^[A-Z0-9]{0,3}$`)
)

type Profile struct {
	Name    string `json:"name" db:"name"`
	Address string `json:"address" db:"address"`
	Region  string `json:"region" db:"region"`
	Country string `json:"country" db:"country"`
	TaxID   string `json:"tax_id" db:"tax_id"`
}

func (p *Profile) validate() error {
	p.Name, p.Address, p.TaxID = strings.TrimSpace(p.Name), strings.TrimSpace(p.Address), strings.TrimSpace(p.TaxID)
	p.Country, p.Region = strings.ToUpper(strings.TrimSpace(p.Country)), strings.ToUpper(strings.TrimSpace(p.Region))
	f := FieldError{}
	if p.Name == "" || len(p.Name) > 200 {
		f["name"] = "Enter the name for the invoice."
	}
	if p.Address == "" || len(p.Address) > 500 {
		f["address"] = "Enter the billing address."
	}
	if !countryPattern.MatchString(p.Country) {
		f["country"] = "Choose a country."
	}
	if !regionPattern.MatchString(p.Region) {
		f["region"] = "Use the short state code, such as CA."
	}
	if len(p.TaxID) > 40 {
		f["tax_id"] = "This tax number is too long."
	}
	if len(f) > 0 {
		return f
	}
	return nil
}

func (s *Service) Profile(ctx context.Context, userID string) (*Profile, error) {
	rows, err := s.pool.Query(ctx, `SELECT name, address, COALESCE(region, '') AS region, country, COALESCE(tax_id, '') AS tax_id FROM billing_profiles WHERE user_id = $1`, userID)
	if err != nil {
		return nil, fmt.Errorf("billing: profile: %w", err)
	}
	p, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[Profile])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("billing: profile row: %w", err)
	}
	return p, nil
}

func (s *Service) SaveProfile(ctx context.Context, userID string, p Profile) (Profile, error) {
	if err := p.validate(); err != nil {
		return Profile{}, err
	}
	if _, err := s.pool.Exec(ctx,
		`INSERT INTO billing_profiles (user_id, name, address, region, country, tax_id) VALUES ($1, $2, $3, NULLIF($4, ''), $5, NULLIF($6, ''))
		 ON CONFLICT (user_id) DO UPDATE SET name = EXCLUDED.name, address = EXCLUDED.address, region = EXCLUDED.region,
		   country = EXCLUDED.country, tax_id = EXCLUDED.tax_id, updated_at = now()`,
		userID, p.Name, p.Address, p.Region, p.Country, p.TaxID); err != nil {
		return Profile{}, fmt.Errorf("billing: save profile: %w", err)
	}
	return p, nil
}

type Quote struct {
	SubtotalCents int             `json:"subtotal_cents"`
	TaxCents      int             `json:"tax_cents"`
	TotalCents    int             `json:"total_cents"`
	RateBP        int             `json:"rate_bp"`
	TaxName       string          `json:"tax_name"`
	NeedsAddress  bool            `json:"needs_address"`
	Billing       json.RawMessage `json:"-"`
}

func taxOf(cents, rateBP int) int {
	return int((int64(cents)*int64(rateBP) + basisPoints/2) / basisPoints)
}

func (s *Service) Quote(ctx context.Context, userID string, subtotal int) (Quote, error) {
	q := Quote{SubtotalCents: subtotal, TotalCents: subtotal}
	if subtotal <= 0 {
		return q, nil
	}
	profile, err := s.Profile(ctx, userID)
	if err != nil {
		return q, err
	}
	if profile == nil {
		if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM tax_rates WHERE active AND valid_from <= now())`).Scan(&q.NeedsAddress); err != nil {
			return q, fmt.Errorf("billing: tax in use: %w", err)
		}
		return q, nil
	}
	if q.Billing, err = json.Marshal(profile); err != nil {
		return q, fmt.Errorf("billing: encode profile: %w", err)
	}
	err = s.pool.QueryRow(ctx,
		`SELECT name, rate_bp FROM tax_rates WHERE active AND country = $1 AND (region IS NULL OR region = $2) AND valid_from <= now()
		 ORDER BY region IS NULL, valid_from DESC, created_at DESC LIMIT 1`, profile.Country, profile.Region).Scan(&q.TaxName, &q.RateBP)
	if errors.Is(err, pgx.ErrNoRows) {
		return q, nil
	}
	if err != nil {
		return q, fmt.Errorf("billing: tax rate: %w", err)
	}
	q.TaxCents = taxOf(subtotal, q.RateBP)
	q.TotalCents = subtotal + q.TaxCents
	return q, nil
}

func (s *Service) CheckoutQuote(ctx context.Context, userID string, subtotal int) (Quote, error) {
	q, err := s.Quote(ctx, userID, subtotal)
	if err == nil && q.NeedsAddress {
		return q, ErrAddressNeeded
	}
	return q, err
}

func (s *Service) AttachQuote(ctx context.Context, purchaseID string, q Quote) error {
	if _, err := s.pool.Exec(ctx, `UPDATE purchases SET tax_cents = $2, tax_rate_bp = $3, tax_name = NULLIF($4, ''), billing = $5 WHERE id = $1 AND status = 'pending'`,
		purchaseID, q.TaxCents, q.RateBP, q.TaxName, q.Billing); err != nil {
		return fmt.Errorf("billing: attach tax: %w", err)
	}
	return nil
}

type TaxRate struct {
	ID        string    `json:"id" db:"id"`
	Country   string    `json:"country" db:"country"`
	Region    *string   `json:"region" db:"region"`
	Name      string    `json:"name" db:"name"`
	RateBP    int       `json:"rate_bp" db:"rate_bp"`
	Active    bool      `json:"active" db:"active"`
	ValidFrom time.Time `json:"valid_from" db:"valid_from"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

const taxRateCols = `id::text, country, region, name, rate_bp, active, valid_from, created_at`

func (s *Service) TaxRates(ctx context.Context, p pagination.Params) (pagination.Page[TaxRate], error) {
	return pagination.Query(ctx, s.pool, p, pagination.Keyset[TaxRate]{
		Select: `SELECT ` + taxRateCols + ` FROM tax_rates WHERE true`, TimeCol: "created_at", IDCol: "id",
		Scan: func(rows pgx.Rows) (TaxRate, error) { return pgx.RowToStructByName[TaxRate](rows) },
		Key:  func(t TaxRate) (time.Time, string) { return t.CreatedAt, t.ID },
	})
}

type TaxRateInput struct {
	Country   string     `json:"country"`
	Region    string     `json:"region"`
	Name      string     `json:"name"`
	RateBP    int        `json:"rate_bp"`
	ValidFrom *time.Time `json:"valid_from"`
}

func (s *Service) AddTaxRate(ctx context.Context, orgID, actorID string, in TaxRateInput) (TaxRate, error) {
	in.Country, in.Region, in.Name = strings.ToUpper(strings.TrimSpace(in.Country)), strings.ToUpper(strings.TrimSpace(in.Region)), strings.TrimSpace(in.Name)
	f := FieldError{}
	if !countryPattern.MatchString(in.Country) {
		f["country"] = "Use a two-letter country code."
	}
	if !regionPattern.MatchString(in.Region) {
		f["region"] = "Use the short state code."
	}
	if in.Name == "" || len(in.Name) > 40 {
		f["name"] = "Name the tax, such as GST."
	}
	if in.RateBP < 0 || in.RateBP > basisPoints {
		f["rate_bp"] = "Use 0 to 100%."
	}
	if len(f) > 0 {
		return TaxRate{}, f
	}
	var out TaxRate
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `INSERT INTO tax_rates (country, region, name, rate_bp, active, valid_from) VALUES ($1, NULLIF($2, ''), $3, $4, true, COALESCE($5, now())) RETURNING `+taxRateCols,
			in.Country, in.Region, in.Name, in.RateBP, in.ValidFrom)
		if err != nil {
			return fmt.Errorf("billing: add tax rate: %w", err)
		}
		if out, err = pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[TaxRate]); err != nil {
			return fmt.Errorf("billing: add tax rate row: %w", err)
		}
		return audit(ctx, tx, orgID, actorID, "billing.tax_rate_added", "tax_rate", out.ID, nil, out)
	})
	return out, err
}

func (s *Service) SetTaxRateActive(ctx context.Context, orgID, actorID, id string, active bool) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE tax_rates SET active = $2 WHERE id = $1`, id, active)
		if err != nil {
			return fmt.Errorf("billing: tax rate status: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return audit(ctx, tx, orgID, actorID, "billing.tax_rate_status", "tax_rate", id, nil, map[string]bool{"active": active})
	})
}
