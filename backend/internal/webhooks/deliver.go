package webhooks

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/nayanjaiswal1/kit/netguard"
	"github.com/nayanjaiswal1/kit/secrets"
)

const (
	HandlerDeliver = "webhooks.deliver"
	sendTimeout    = 10 * time.Second
	batchSize      = 20
	maxErrLen      = 300
)

var backoff = []time.Duration{
	time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour, 6 * time.Hour, 12 * time.Hour, 24 * time.Hour,
}

func Sign(key []byte, id string, at time.Time, body []byte) string {
	mac := hmac.New(sha256.New, key)
	_, _ = fmt.Fprintf(mac, "%s.%d.", id, at.Unix())
	mac.Write(body)
	return "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

type Deliverer struct {
	pool   *pgxpool.Pool
	vault  *secrets.Vault
	client *http.Client
}

func NewDeliverer(pool *pgxpool.Pool, vault *secrets.Vault) *Deliverer {
	client := netguard.NewHTTPClient(sendTimeout)
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Deliverer{pool: pool, vault: vault, client: client}
}

type due struct {
	id, eventID, url string
	attempts         int
	payload, sealed  []byte
}

func (d *Deliverer) Handle(ctx context.Context, _ jobs.Job) error {
	for {
		batch, err := d.claim(ctx)
		if err != nil {
			return err
		}
		var wg sync.WaitGroup
		for _, item := range batch {
			wg.Go(func() {
				status, sendErr := d.send(ctx, item)
				if err := d.record(ctx, item, status, sendErr); err != nil {
					slog.ErrorContext(ctx, "webhooks: record delivery", "delivery", item.id, "error", err)
				}
			})
		}
		wg.Wait()
		if len(batch) < batchSize {
			return nil
		}
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("webhooks: deliver: %w", err)
		}
	}
}

func (d *Deliverer) claim(ctx context.Context) ([]due, error) {
	rows, err := d.pool.Query(ctx,
		`UPDATE webhook_deliveries w SET attempts = w.attempts + 1, next_attempt_at = now() + interval '5 minutes'
		 FROM (SELECT wd.id FROM webhook_deliveries wd JOIN webhook_endpoints we ON we.id = wd.endpoint_id AND we.active
		       WHERE wd.status = 'pending' AND wd.next_attempt_at <= now()
		       ORDER BY wd.next_attempt_at LIMIT $1 FOR UPDATE OF wd SKIP LOCKED) c, webhook_endpoints e
		 WHERE w.id = c.id AND e.id = w.endpoint_id
		 RETURNING w.id, w.event_id::text, e.url, w.attempts, w.payload::text::bytea, e.secret_ciphertext`, batchSize)
	if err != nil {
		return nil, fmt.Errorf("webhooks: claim: %w", err)
	}
	batch, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (due, error) {
		var x due
		err := row.Scan(&x.id, &x.eventID, &x.url, &x.attempts, &x.payload, &x.sealed)
		return x, err
	})
	if err != nil {
		return nil, fmt.Errorf("webhooks: claim rows: %w", err)
	}
	return batch, nil
}

func (d *Deliverer) send(ctx context.Context, x due) (int, error) {
	key, err := d.vault.Decrypt(x.sealed)
	if err != nil {
		return 0, fmt.Errorf("open signing secret: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, x.url, bytes.NewReader(x.payload))
	if err != nil {
		return 0, fmt.Errorf("build request: %w", err)
	}
	now := time.Now()
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Webhook-Id", x.eventID)
	req.Header.Set("Webhook-Timestamp", strconv.FormatInt(now.Unix(), 10))
	req.Header.Set("Webhook-Signature", Sign(key, x.eventID, now, x.payload))
	resp, err := d.client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("send: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return resp.StatusCode, fmt.Errorf("receiver answered %d", resp.StatusCode)
	}
	return resp.StatusCode, nil
}

func nextAttempt(attempts int) (time.Duration, bool) {
	if attempts > len(backoff) {
		return 0, false
	}
	return backoff[attempts-1], true
}

func (d *Deliverer) record(ctx context.Context, x due, status int, sendErr error) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if sendErr == nil {
		_, err := d.pool.Exec(ctx,
			`UPDATE webhook_deliveries SET status = 'succeeded', response_status = $2, last_error = NULL, delivered_at = now()
			 WHERE id = $1`, x.id, status)
		return err
	}
	msg := sendErr.Error()
	if len(msg) > maxErrLen {
		msg = msg[:maxErrLen]
	}
	wait, retry := nextAttempt(x.attempts)
	state := "pending"
	if !retry {
		state = "failed"
	}
	_, err := d.pool.Exec(ctx,
		`UPDATE webhook_deliveries SET status = $2, response_status = NULLIF($3, 0), last_error = $4,
		        next_attempt_at = now() + make_interval(secs => $5)
		 WHERE id = $1`, x.id, state, status, msg, wait.Seconds())
	return err
}
