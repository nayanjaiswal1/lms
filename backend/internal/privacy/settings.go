package privacy

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrAIConsentRequired = errors.New("privacy: AI processing consent required")

var ErrInvalidNominee = errors.New("privacy: invalid nominee")

const maxNomineeFieldLen = 200

type Nominee struct {
	Name         string `json:"name"`
	Relationship string `json:"relationship"`
	Contact      string `json:"contact"`
}

type Settings struct {
	AIConsent   bool       `json:"ai_consent"`
	AIConsentAt *time.Time `json:"ai_consent_at"`
	Nominee     *Nominee   `json:"nominee"`
}

type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func HasAIConsent(ctx context.Context, q rowQuerier, userID string) (bool, error) {
	var ok bool
	if err := q.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM user_privacy_settings WHERE user_id = $1 AND ai_consent_at IS NOT NULL)`,
		userID,
	).Scan(&ok); err != nil {
		return false, fmt.Errorf("privacy: check ai consent: %w", err)
	}
	return ok, nil
}

func RequireAIConsent(ctx context.Context, q rowQuerier, userID string) error {
	ok, err := HasAIConsent(ctx, q, userID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrAIConsentRequired
	}
	return nil
}

func (r *Repo) GetSettings(ctx context.Context, userID string) (Settings, error) {
	var s Settings
	var name, rel, contact *string
	err := r.pool.QueryRow(ctx,
		`SELECT ai_consent_at, nominee_name, nominee_relationship, nominee_contact
		 FROM user_privacy_settings WHERE user_id = $1`, userID,
	).Scan(&s.AIConsentAt, &name, &rel, &contact)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, nil
	}
	if err != nil {
		return s, fmt.Errorf("privacy: get settings: %w", err)
	}
	s.AIConsent = s.AIConsentAt != nil
	if name != nil && rel != nil && contact != nil {
		s.Nominee = &Nominee{Name: *name, Relationship: *rel, Contact: *contact}
	}
	return s, nil
}

func (r *Repo) SetAIConsent(ctx context.Context, userID string, consent bool) error {
	if _, err := r.pool.Exec(ctx,
		`INSERT INTO user_privacy_settings (user_id, ai_consent_at)
		 VALUES ($1, CASE WHEN $2 THEN now() END)
		 ON CONFLICT (user_id) DO UPDATE
		 SET ai_consent_at = CASE WHEN $2 THEN COALESCE(user_privacy_settings.ai_consent_at, now()) END,
		     updated_at = now()`,
		userID, consent,
	); err != nil {
		return fmt.Errorf("privacy: set ai consent: %w", err)
	}
	return nil
}

func (r *Repo) SetNominee(ctx context.Context, userID string, n *Nominee) error {
	var name, rel, contact *string
	if n != nil {
		name, rel, contact = &n.Name, &n.Relationship, &n.Contact
	}
	if _, err := r.pool.Exec(ctx,
		`INSERT INTO user_privacy_settings (user_id, nominee_name, nominee_relationship, nominee_contact)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (user_id) DO UPDATE
		 SET nominee_name = $2, nominee_relationship = $3, nominee_contact = $4, updated_at = now()`,
		userID, name, rel, contact,
	); err != nil {
		return fmt.Errorf("privacy: set nominee: %w", err)
	}
	return nil
}

func normalizeNominee(n *Nominee) (*Nominee, error) {
	if n == nil {
		return nil, nil
	}
	out := Nominee{
		Name:         strings.TrimSpace(n.Name),
		Relationship: strings.TrimSpace(n.Relationship),
		Contact:      strings.TrimSpace(n.Contact),
	}
	if out == (Nominee{}) {
		return nil, nil
	}
	for _, v := range []string{out.Name, out.Relationship, out.Contact} {
		if v == "" || len(v) > maxNomineeFieldLen {
			return nil, fmt.Errorf("%w: name, relationship and contact are all required (max %d characters each)", ErrInvalidNominee, maxNomineeFieldLen)
		}
	}
	if !nomineeEmail.MatchString(out.Contact) && !nomineePhone.MatchString(out.Contact) {
		return nil, fmt.Errorf("%w: contact must be an email address or a phone number", ErrInvalidNominee)
	}
	return &out, nil
}

var (
	nomineeEmail = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	nomineePhone = regexp.MustCompile(`^\+?[0-9][0-9 ()-]{6,19}$`)
)
