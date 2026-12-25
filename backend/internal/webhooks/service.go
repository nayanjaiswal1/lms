package webhooks

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nayanjaiswal1/kit/pagination"
	"github.com/nayanjaiswal1/kit/secrets"
)

const (
	EventTest    = "webhook.test"
	secretPrefix = "whsec_"
	maxEndpoints = 10
	maxURLLen    = 500
	maxDescLen   = 200
)

var Events = []string{
	"enrollment.created", "course.completed", "certificate.issued", "payment.completed", "payment.refunded",
}

var (
	ErrNotFound = errors.New("webhooks: not found")
	ErrLimit    = errors.New("webhooks: endpoint limit reached")
)

type Endpoint struct {
	ID          string    `json:"id"`
	URL         string    `json:"url"`
	Description string    `json:"description"`
	Events      []string  `json:"events"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
	Secret      string    `json:"secret,omitempty"`
}

type Delivery struct {
	ID             string          `json:"id"`
	EventID        string          `json:"event_id"`
	EventType      string          `json:"event_type"`
	Status         string          `json:"status"`
	Attempts       int             `json:"attempts"`
	NextAttemptAt  *time.Time      `json:"next_attempt_at"`
	ResponseStatus *int            `json:"response_status"`
	LastError      *string         `json:"last_error"`
	DeliveredAt    *time.Time      `json:"delivered_at"`
	CreatedAt      time.Time       `json:"created_at"`
	Payload        json.RawMessage `json:"payload"`
}

type Input struct {
	URL         string   `json:"url"`
	Description string   `json:"description"`
	Events      []string `json:"events"`
	Active      *bool    `json:"active"`
}

func (in *Input) Validate() map[string]string {
	fields := map[string]string{}
	in.URL = strings.TrimSpace(in.URL)
	in.Description = strings.TrimSpace(in.Description)
	u, err := url.Parse(in.URL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || len(in.URL) > maxURLLen {
		fields["url"] = "Enter a full https:// address without a username or password."
	}
	if utf8.RuneCountInString(in.Description) > maxDescLen {
		fields["description"] = "Use 200 characters or fewer."
	}
	slices.Sort(in.Events)
	in.Events = slices.Compact(in.Events)
	if len(in.Events) == 0 {
		fields["events"] = "Choose at least one event."
	}
	for _, e := range in.Events {
		if !slices.Contains(Events, e) {
			fields["events"] = "Unknown event: " + e
		}
	}
	return fields
}

type Service struct {
	pool  *pgxpool.Pool
	vault *secrets.Vault
}

func NewService(pool *pgxpool.Pool, vault *secrets.Vault) *Service {
	return &Service{pool: pool, vault: vault}
}

func (s *Service) newSecret() (string, []byte, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, fmt.Errorf("webhooks: generate secret: %w", err)
	}
	secret := secretPrefix + base64.StdEncoding.EncodeToString(raw)
	sealed, err := s.vault.Encrypt(raw)
	if err != nil {
		return "", nil, fmt.Errorf("webhooks: seal secret: %w", err)
	}
	return secret, sealed, nil
}

func audit(ctx context.Context, tx pgx.Tx, orgID, actor, action, id string, after any) error {
	state, err := json.Marshal(after)
	if err != nil {
		return fmt.Errorf("webhooks: audit state: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO audit_logs (org_id, actor_user_id, action, target_type, target_id, after_state)
		 VALUES ($1, $2, $3, 'webhook_endpoint', $4, $5)`, orgID, actor, action, id, state); err != nil {
		return fmt.Errorf("webhooks: write audit: %w", err)
	}
	return nil
}

const endpointCols = `id, url, description, events, active, created_at`

func scanEndpoint(row pgx.Row) (Endpoint, error) {
	var e Endpoint
	err := row.Scan(&e.ID, &e.URL, &e.Description, &e.Events, &e.Active, &e.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Endpoint{}, ErrNotFound
	}
	if err != nil {
		return Endpoint{}, fmt.Errorf("webhooks: read endpoint: %w", err)
	}
	return e, nil
}

func (s *Service) List(ctx context.Context, orgID string) ([]Endpoint, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT `+endpointCols+` FROM webhook_endpoints WHERE org_id = $1 ORDER BY created_at DESC, id DESC LIMIT $2`,
		orgID, maxEndpoints)
	if err != nil {
		return nil, fmt.Errorf("webhooks: list: %w", err)
	}
	defer rows.Close()
	out := []Endpoint{}
	for rows.Next() {
		e, err := scanEndpoint(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Service) Create(ctx context.Context, orgID, userID string, in Input) (Endpoint, error) {
	secret, sealed, err := s.newSecret()
	if err != nil {
		return Endpoint{}, err
	}
	var e Endpoint
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM organizations WHERE id = $1 FOR UPDATE`, orgID); err != nil {
			return fmt.Errorf("webhooks: lock org: %w", err)
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM webhook_endpoints WHERE org_id = $1`, orgID).Scan(&n); err != nil {
			return fmt.Errorf("webhooks: count: %w", err)
		}
		if n >= maxEndpoints {
			return ErrLimit
		}
		e, err = scanEndpoint(tx.QueryRow(ctx,
			`INSERT INTO webhook_endpoints (org_id, url, description, events, secret_ciphertext, active, created_by)
			 VALUES ($1, $2, $3, $4, $5, COALESCE($6, true), $7) RETURNING `+endpointCols,
			orgID, in.URL, in.Description, in.Events, sealed, in.Active, userID))
		if err != nil {
			return err
		}
		return audit(ctx, tx, orgID, userID, "webhook.created", e.ID, e)
	})
	if err != nil {
		return Endpoint{}, err
	}
	e.Secret = secret
	return e, nil
}

func (s *Service) Update(ctx context.Context, orgID, userID, id string, in Input) (Endpoint, error) {
	var e Endpoint
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		e, err = scanEndpoint(tx.QueryRow(ctx,
			`UPDATE webhook_endpoints SET url = $3, description = $4, events = $5, active = COALESCE($6, active)
			 WHERE id = $1 AND org_id = $2 RETURNING `+endpointCols,
			id, orgID, in.URL, in.Description, in.Events, in.Active))
		if err != nil {
			return err
		}
		return audit(ctx, tx, orgID, userID, "webhook.updated", e.ID, e)
	})
	return e, err
}

func (s *Service) RotateSecret(ctx context.Context, orgID, userID, id string) (Endpoint, error) {
	secret, sealed, err := s.newSecret()
	if err != nil {
		return Endpoint{}, err
	}
	var e Endpoint
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		e, err = scanEndpoint(tx.QueryRow(ctx,
			`UPDATE webhook_endpoints SET secret_ciphertext = $3 WHERE id = $1 AND org_id = $2 RETURNING `+endpointCols,
			id, orgID, sealed))
		if err != nil {
			return err
		}
		return audit(ctx, tx, orgID, userID, "webhook.secret_rotated", e.ID, e)
	})
	if err != nil {
		return Endpoint{}, err
	}
	e.Secret = secret
	return e, nil
}

func (s *Service) Delete(ctx context.Context, orgID, userID, id string) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		e, err := scanEndpoint(tx.QueryRow(ctx,
			`DELETE FROM webhook_endpoints WHERE id = $1 AND org_id = $2 RETURNING `+endpointCols, id, orgID))
		if err != nil {
			return err
		}
		return audit(ctx, tx, orgID, userID, "webhook.deleted", e.ID, e)
	})
}

func (s *Service) SendTest(ctx context.Context, orgID, id string) error {
	eventID := uuid.NewString()
	tag, err := s.pool.Exec(ctx,
		`INSERT INTO webhook_deliveries (endpoint_id, org_id, event_id, event_type, payload)
		 SELECT id, org_id, $3::uuid, $4::text,
		        jsonb_build_object('id', $3::text, 'type', $4::text, 'created_at', now(), 'data', '{}'::jsonb)
		 FROM webhook_endpoints WHERE id = $1 AND org_id = $2 AND active`, id, orgID, eventID, EventTest)
	if err != nil {
		return fmt.Errorf("webhooks: queue test: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Service) Deliveries(ctx context.Context, orgID, endpointID string, p pagination.Params) (pagination.Page[Delivery], error) {
	var exists bool
	if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM webhook_endpoints WHERE id = $1 AND org_id = $2)`,
		endpointID, orgID).Scan(&exists); err != nil {
		return pagination.Page[Delivery]{}, fmt.Errorf("webhooks: find endpoint: %w", err)
	}
	if !exists {
		return pagination.Page[Delivery]{}, ErrNotFound
	}
	return pagination.Query(ctx, s.pool, p, pagination.Keyset[Delivery]{
		Select: `SELECT id, event_id, event_type, status, attempts,
		                CASE WHEN status = 'pending' THEN next_attempt_at END,
		                response_status, last_error, delivered_at, created_at, payload
		         FROM webhook_deliveries WHERE endpoint_id = $1 AND org_id = $2`,
		Args: []any{endpointID, orgID}, TimeCol: "created_at", IDCol: "id",
		Scan: func(rows pgx.Rows) (Delivery, error) {
			var d Delivery
			err := rows.Scan(&d.ID, &d.EventID, &d.EventType, &d.Status, &d.Attempts, &d.NextAttemptAt,
				&d.ResponseStatus, &d.LastError, &d.DeliveredAt, &d.CreatedAt, &d.Payload)
			return d, err
		},
		Key: func(d Delivery) (time.Time, string) { return d.CreatedAt, d.ID },
	})
}

func (s *Service) Replay(ctx context.Context, orgID, deliveryID string) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE webhook_deliveries SET status = 'pending', attempts = 0, next_attempt_at = now(), last_error = NULL
		 WHERE id = $1 AND org_id = $2 AND status <> 'pending'`, deliveryID, orgID)
	if err != nil {
		return fmt.Errorf("webhooks: replay: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
