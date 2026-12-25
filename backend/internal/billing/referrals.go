package billing

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/nayanjaiswal1/kit/authtoken"
)

const (
	ProductGift = "gift"

	giftLifetime    = "1 year"
	maxGiftMessage  = 500
	handlerEmail    = "email.send"
	referralCodeLen = 10
	giftCodeLen     = 16
)

func newCode(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("billing: random code: %w", err)
	}
	return base32.StdEncoding.EncodeToString(buf)[:n], nil
}

type Affiliate struct {
	Enabled        bool   `json:"enabled"`
	Code           string `json:"code"`
	Link           string `json:"link"`
	Clicks         int    `json:"clicks"`
	Signups        int    `json:"signups"`
	Conversions    int    `json:"conversions"`
	CommissionType string `json:"commission_type"`
	Commission     int    `json:"commission_value"`
	CookieDays     int    `json:"cookie_days"`
}

func (s *Service) Affiliate(ctx context.Context, orgID, userID string) (Affiliate, error) {
	cfg, err := s.Settings(ctx, orgID)
	if err != nil {
		return Affiliate{}, err
	}
	a := Affiliate{Enabled: cfg.ReferralsEnabled, CommissionType: cfg.CommissionType, Commission: cfg.CommissionValue, CookieDays: cfg.CookieDays}
	err = s.pool.QueryRow(ctx,
		`SELECT a.code, (SELECT count(*)::int FROM referral_clicks WHERE affiliate_id = a.id), (SELECT count(*)::int FROM referrals WHERE affiliate_id = a.id AND is_signup),
		        (SELECT count(*)::int FROM earnings WHERE org_id = a.org_id AND user_id = a.user_id AND source = 'affiliate' AND kind = 'sale')
		   FROM affiliates a WHERE a.org_id = $1 AND a.user_id = $2`, orgID, userID).Scan(&a.Code, &a.Clicks, &a.Signups, &a.Conversions)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, nil
	}
	if err != nil {
		return a, fmt.Errorf("billing: affiliate: %w", err)
	}
	a.Link = s.frontendURL + "/r/" + a.Code
	return a, nil
}

func (s *Service) JoinReferrals(ctx context.Context, orgID, userID string) (Affiliate, error) {
	cfg, err := s.Settings(ctx, orgID)
	if err != nil {
		return Affiliate{}, err
	}
	if !cfg.ReferralsEnabled {
		return Affiliate{}, ErrReferralsOff
	}
	code, err := newCode(referralCodeLen)
	if err != nil {
		return Affiliate{}, err
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO affiliates (org_id, user_id, code) VALUES ($1, $2, $3) ON CONFLICT (org_id, user_id) DO NOTHING`, orgID, userID, code); err != nil {
		return Affiliate{}, fmt.Errorf("billing: join referrals: %w", err)
	}
	return s.Affiliate(ctx, orgID, userID)
}

func (s *Service) affiliateByCode(ctx context.Context, code string) (id, orgID, userID string, err error) {
	err = s.pool.QueryRow(ctx, `SELECT id::text, org_id::text, user_id::text FROM affiliates WHERE code = $1`, strings.ToUpper(strings.TrimSpace(code))).Scan(&id, &orgID, &userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", "", ErrNotFound
	}
	if err != nil {
		return "", "", "", fmt.Errorf("billing: referral code: %w", err)
	}
	return id, orgID, userID, nil
}

func (s *Service) Click(ctx context.Context, code, visitor string) (cookieDays int, err error) {
	id, orgID, _, err := s.affiliateByCode(ctx, code)
	if err != nil {
		return 0, err
	}
	cfg, err := s.Settings(ctx, orgID)
	if err != nil {
		return 0, err
	}
	if !cfg.ReferralsEnabled {
		return 0, ErrReferralsOff
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO referral_clicks (affiliate_id, visitor_hash) VALUES ($1, $2) ON CONFLICT DO NOTHING`, id, authtoken.Hash(id+"|"+visitor)); err != nil {
		return 0, fmt.Errorf("billing: record click: %w", err)
	}
	return cfg.CookieDays, nil
}

func (s *Service) ClaimReferral(ctx context.Context, orgID, userID, code string) error {
	id, codeOrg, affiliateUser, err := s.affiliateByCode(ctx, code)
	if err != nil {
		return err
	}
	if codeOrg != orgID || affiliateUser == userID {
		return nil
	}
	cfg, err := s.Settings(ctx, orgID)
	if err != nil {
		return err
	}
	if !cfg.ReferralsEnabled {
		return nil
	}
	if _, err := s.pool.Exec(ctx,
		`INSERT INTO referrals (org_id, user_id, affiliate_id, is_signup, expires_at)
		 SELECT $1, u.id, $3, u.created_at > now() - make_interval(days => $4), now() + make_interval(days => $4) FROM users u
		  WHERE u.id = $2 AND NOT EXISTS (SELECT 1 FROM device_accounts mine JOIN device_accounts theirs USING (device_hash) WHERE mine.user_id = u.id AND theirs.user_id = $5)
		 ON CONFLICT (org_id, user_id) DO NOTHING`, orgID, userID, id, cfg.CookieDays, affiliateUser); err != nil {
		return fmt.Errorf("billing: claim referral: %w", err)
	}
	return nil
}

type GiftInput struct {
	RecipientEmail string `json:"recipient_email"`
	Message        string `json:"message"`
}

func (g *GiftInput) Validate() error {
	g.RecipientEmail, g.Message = strings.ToLower(strings.TrimSpace(g.RecipientEmail)), strings.TrimSpace(g.Message)
	if at := strings.IndexByte(g.RecipientEmail, '@'); at < 1 || at == len(g.RecipientEmail)-1 || len(g.RecipientEmail) > 254 || strings.ContainsAny(g.RecipientEmail, " \r\n<>") {
		return FieldError{"recipient_email": "Enter the email of the person you are buying for."}
	}
	if len(g.Message) > maxGiftMessage {
		return FieldError{"message": "Keep the message under 500 characters."}
	}
	return nil
}

func (s *Service) AddGiftTx(ctx context.Context, tx pgx.Tx, purchaseID, orgID, courseID string, g GiftInput) error {
	code, err := newCode(giftCodeLen)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO gifts (purchase_id, org_id, course_id, code, recipient_email, message) VALUES ($1, $2, $3, $4, $5, $6)`,
		purchaseID, orgID, courseID, code, g.RecipientEmail, g.Message); err != nil {
		return fmt.Errorf("billing: add gift: %w", err)
	}
	return nil
}

func (s *Service) activateGift(ctx context.Context, tx pgx.Tx, p purchase) error {
	var id, code, email, message, from string
	if err := tx.QueryRow(ctx,
		`UPDATE gifts g SET status = 'active', expires_at = now() + interval '`+giftLifetime+`' FROM users u
		  WHERE g.purchase_id = $1 AND g.status = 'pending' AND u.id = $2 RETURNING g.id::text, g.code, g.recipient_email, g.message, u.name`, p.ID, p.UserID).
		Scan(&id, &code, &email, &message, &from); err != nil {
		return fmt.Errorf("billing: activate gift: %w", err)
	}
	body := fmt.Sprintf("%s gave you the course \"%s\".\n\n%s\n\nOpen this link to start: %s/redeem?code=%s\n\nThe gift is valid for one year.", from, p.Item, message, s.frontendURL, code)
	if _, err := tx.Exec(ctx,
		`INSERT INTO jobs (handler, status, priority, payload, idempotency_key, org_id)
		 VALUES ($1, 'queued', $2, jsonb_build_object('type', 'notification', 'to', $3::text, 'to_name', $3::text,
		         'template_data', jsonb_build_object('subject', $4::text, 'body', $5::text)), $6, $7) ON CONFLICT (idempotency_key) DO NOTHING`,
		handlerEmail, jobs.PriorityHigh, email, from+" sent you a course", body, "gift:"+id, p.OrgID); err != nil {
		return fmt.Errorf("billing: queue gift email: %w", err)
	}
	return nil
}

func (s *Service) VoidGiftTx(ctx context.Context, tx pgx.Tx, purchaseID string) (redeemedBy *string, err error) {
	if err := tx.QueryRow(ctx, `UPDATE gifts SET status = 'void' WHERE purchase_id = $1 RETURNING redeemed_by::text`, purchaseID).Scan(&redeemedBy); err != nil {
		return nil, fmt.Errorf("billing: void gift: %w", err)
	}
	return redeemedBy, nil
}

func (s *Service) GiftUsed(ctx context.Context, purchaseID string) (used bool, err error) {
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM gifts WHERE purchase_id = $1 AND status = 'redeemed')`, purchaseID).Scan(&used); err != nil {
		return false, fmt.Errorf("billing: gift used: %w", err)
	}
	return used, nil
}

type Enroller func(ctx context.Context, tx pgx.Tx, userID, courseID string) (created bool, err error)

func (s *Service) RedeemGift(ctx context.Context, orgID, userID, code string, enroll Enroller) (slug string, err error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var courseID string
		err := tx.QueryRow(ctx,
			`UPDATE gifts g SET status = 'redeemed', redeemed_by = $2, redeemed_at = now() FROM courses c
			  WHERE g.code = $1 AND g.org_id = $3 AND g.status = 'active' AND g.expires_at > now() AND c.id = g.course_id RETURNING c.id::text, c.slug`, code, userID, orgID).Scan(&courseID, &slug)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrGiftInvalid
		}
		if err != nil {
			return fmt.Errorf("billing: redeem gift: %w", err)
		}
		created, err := enroll(ctx, tx, userID, courseID)
		if err != nil {
			return err
		}
		if !created {
			return ErrAlreadyOwned
		}
		return nil
	})
	return slug, err
}

type Gift struct {
	ID             string     `json:"id" db:"id"`
	CourseTitle    string     `json:"course_title" db:"course_title"`
	Code           string     `json:"code" db:"code"`
	RecipientEmail string     `json:"recipient_email" db:"recipient_email"`
	Status         string     `json:"status" db:"status"`
	ExpiresAt      *time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
}

const maxGiftsListed = 100

func (s *Service) MyGifts(ctx context.Context, orgID, userID string) ([]Gift, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT g.id::text, c.title AS course_title, g.code, g.recipient_email, g.status, g.expires_at, g.created_at
		   FROM gifts g JOIN purchases p ON p.id = g.purchase_id JOIN courses c ON c.id = g.course_id
		  WHERE p.user_id = $1 AND g.org_id = $2 AND g.status <> 'pending' ORDER BY g.created_at DESC LIMIT $3`, userID, orgID, maxGiftsListed)
	if err != nil {
		return nil, fmt.Errorf("billing: gifts: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByName[Gift])
	if err != nil {
		return nil, fmt.Errorf("billing: gift rows: %w", err)
	}
	return out, nil
}
