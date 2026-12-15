package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repo struct {
	pool *pgxpool.Pool
}

func NewRepo(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

var ErrNotFound = errors.New("notifications: not found")

const notificationColumns = `
	id, org_id, user_id, type, title, body, link_url, entity_type, entity_id,
	actor_user_id, priority, dedupe_key, read_at, created_at`

func scanNotification(row pgx.Row) (*Notification, error) {
	var n Notification
	err := row.Scan(
		&n.ID, &n.OrgID, &n.UserID, &n.Type, &n.Title, &n.Body, &n.LinkURL, &n.EntityType, &n.EntityID,
		&n.ActorUserID, &n.Priority, &n.DedupeKey, &n.ReadAt, &n.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("notifications: scan: %w", err)
	}
	return &n, nil
}

func (r *Repo) Insert(ctx context.Context, tx pgx.Tx, n New) (string, error) {
	var id string
	err := tx.QueryRow(ctx,
		`INSERT INTO notifications
			(org_id, user_id, type, title, body, link_url, entity_type, entity_id, actor_user_id, priority, dedupe_key)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		 ON CONFLICT (user_id, dedupe_key) DO NOTHING
		 RETURNING id::text`,
		n.OrgID, n.UserID, n.Type, n.Title, n.Body, n.LinkURL, n.EntityType, n.EntityID, n.ActorUserID, n.Priority, n.DedupeKey,
	).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("notifications: insert: %w", err)
	}
	return id, nil
}

type deliveryTarget struct {
	prefs    Prefs
	timezone string
	hasPush  bool
}

func (r *Repo) deliveryTarget(ctx context.Context, tx pgx.Tx, userID string) (deliveryTarget, error) {
	var t deliveryTarget
	var raw []byte
	err := tx.QueryRow(ctx,
		`SELECT p.notifications, COALESCE(p.timezone, ''),
		        EXISTS (SELECT 1 FROM push_subscriptions s WHERE s.user_id = u.id AND s.active)
		   FROM users u LEFT JOIN user_profiles p ON p.user_id = u.id
		  WHERE u.id = $1`, userID).Scan(&raw, &t.timezone, &t.hasPush)
	if err != nil {
		return t, fmt.Errorf("notifications: load delivery prefs: %w", err)
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &t.prefs); err != nil {
			return t, fmt.Errorf("notifications: decode delivery prefs: %w", err)
		}
	}
	return t, nil
}

type pushSubscription struct {
	ID       string
	Endpoint string
	P256dh   string
	Auth     string
}

func (r *Repo) activePushSubscriptions(ctx context.Context, userID string) ([]pushSubscription, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id::text, endpoint, p256dh, auth FROM push_subscriptions
		  WHERE user_id = $1 AND active ORDER BY created_at`, userID)
	if err != nil {
		return nil, fmt.Errorf("notifications: list push subscriptions: %w", err)
	}
	subs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (pushSubscription, error) {
		var s pushSubscription
		err := row.Scan(&s.ID, &s.Endpoint, &s.P256dh, &s.Auth)
		return s, err
	})
	if err != nil {
		return nil, fmt.Errorf("notifications: scan push subscriptions: %w", err)
	}
	return subs, nil
}

func (r *Repo) recordPushFailure(ctx context.Context, id string, deactivate bool, detail string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE push_subscriptions SET last_error = $2, active = active AND NOT $3, updated_at = now() WHERE id = $1`,
		id, detail, deactivate)
	if err != nil {
		return fmt.Errorf("notifications: record push failure: %w", err)
	}
	return nil
}

func (r *Repo) upsertPushSubscription(ctx context.Context, userID string, in PushSubscriptionInput, userAgent string) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO push_subscriptions (user_id, endpoint, p256dh, auth, user_agent)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (user_id, endpoint) DO UPDATE
		 SET p256dh = EXCLUDED.p256dh, auth = EXCLUDED.auth, user_agent = EXCLUDED.user_agent,
		     active = true, last_error = NULL, updated_at = now()`,
		userID, in.Endpoint, in.Keys.P256dh, in.Keys.Auth, userAgent)
	if err != nil {
		return fmt.Errorf("notifications: save push subscription: %w", err)
	}
	return nil
}

func (r *Repo) deletePushSubscription(ctx context.Context, userID, endpoint string) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM push_subscriptions WHERE user_id = $1 AND endpoint = $2`, userID, endpoint); err != nil {
		return fmt.Errorf("notifications: delete push subscription: %w", err)
	}
	return nil
}

func (r *Repo) userContact(ctx context.Context, userID string) (email, name string, err error) {
	err = r.pool.QueryRow(ctx, `SELECT email, name FROM users WHERE id = $1`, userID).Scan(&email, &name)
	if err != nil {
		return "", "", fmt.Errorf("notifications: resolve user contact: %w", err)
	}
	return email, name, nil
}

func (r *Repo) List(ctx context.Context, userID string, limit int) ([]Notification, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+notificationColumns+` FROM notifications WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2`,
		userID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("notifications: list: %w", err)
	}
	defer rows.Close()

	out := []Notification{}
	for rows.Next() {
		n, err := scanNotification(rows)
		if err != nil {
			return nil, fmt.Errorf("notifications.List: %w", err)
		}
		out = append(out, *n)
	}
	return out, rows.Err()
}

func (r *Repo) UnreadCount(ctx context.Context, userID string) (int, error) {
	var count int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND read_at IS NULL`, userID).Scan(&count); err != nil {
		return 0, fmt.Errorf("notifications: unread count: %w", err)
	}
	return count, nil
}

func (r *Repo) MarkRead(ctx context.Context, userID, id string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE notifications SET read_at = now() WHERE id = $1 AND user_id = $2 AND read_at IS NULL`,
		id, userID,
	)
	if err != nil {
		return fmt.Errorf("notifications: mark read: %w", err)
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	var exists bool
	if err := r.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM notifications WHERE id = $1 AND user_id = $2)`, id, userID).Scan(&exists); err != nil {
		return fmt.Errorf("notifications: mark read: check existence: %w", err)
	}
	if !exists {
		return ErrNotFound
	}

	return nil
}

func (r *Repo) MarkAllRead(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx, `UPDATE notifications SET read_at = now() WHERE user_id = $1 AND read_at IS NULL`, userID)
	if err != nil {
		return fmt.Errorf("notifications: mark all read: %w", err)
	}
	return nil
}

func (r *Repo) Delete(ctx context.Context, userID, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM notifications WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return fmt.Errorf("notifications: delete: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) DeleteAll(ctx context.Context, userID string) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM notifications WHERE user_id = $1`, userID); err != nil {
		return fmt.Errorf("notifications: delete all: %w", err)
	}
	return nil
}
