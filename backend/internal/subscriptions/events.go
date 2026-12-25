package subscriptions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/payments"
	"github.com/mindforge/backend/internal/subscriptions/ending"
)

const (
	HandlerSweep  = "subscriptions.sweep"
	HandlerCancel = ending.HandlerCancel

	renewalSlack     = 24 * time.Hour
	linkRetryWindow  = time.Hour
	sweepBatch       = 200
	checkoutLifetime = "4 days"
	confirmWait      = "10 minutes"
	trialNotice      = "3 days"
)

var errInvoiceNotSeen = errors.New("subscriptions: the invoice for this payment has not arrived yet")

func (s *Service) ApplyEvent(ctx context.Context, provider string, ev payments.SubscriptionEvent, eventRowID string) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		problem, err := s.applyEventTx(ctx, tx, provider, ev)
		if err != nil {
			return err
		}
		if problem != "" {
			slog.ErrorContext(ctx, "subscriptions: event needs a look", "provider", provider, "provider_ref", ev.Ref, "problem", problem)
		}
		if _, err := tx.Exec(ctx, `UPDATE payment_events SET processed_at = now(), error = NULLIF($2, '') WHERE id = $1`, eventRowID, problem); err != nil {
			return fmt.Errorf("subscriptions: mark event processed: %w", err)
		}
		return nil
	})
}

func (s *Service) applyEventTx(ctx context.Context, tx pgx.Tx, provider string, ev payments.SubscriptionEvent) (problem string, err error) {
	if ev.LinksPaymentOnly() {
		return linkPayment(ctx, tx, provider, ev)
	}
	before, found, err := one[subscription](ctx, tx, subscriptionSQL+
		`WHERE s.provider = $1 AND (s.provider_ref = $2 OR (s.provider_ref IS NULL AND s.id::text = $3)) FOR UPDATE OF s`, provider, ev.Ref, ev.LocalID)
	if err != nil {
		return "", err
	}
	if !found {
		return "no matching subscription", nil
	}
	after := before
	if err := after.merge(ev, s.priceIDByRef(ctx, tx, provider)); err != nil {
		return "", err
	}
	if before.Status == payments.SubIncomplete && isLive(after.Status) {
		clash, err := clashes(ctx, tx, after)
		if err != nil {
			return "", err
		}
		if clash {
			after = before
			after.ProviderRef = &ev.Ref
			after.setStatus(payments.SubCanceled, ev.At)
			if err := ending.QueueCancelTx(ctx, tx, provider, ev.Ref); err != nil {
				return "", err
			}
			problem = "the account already has a subscription or used its trial, cancelled at the gateway: check for a payment to refund"
		}
	}
	if ev.Invoice != nil {
		if err := recordPayment(ctx, tx, after, ev); err != nil {
			return "", err
		}
		if isEnded(after.Status) && problem == "" && after.EndedAt != nil && ev.At.After(*after.EndedAt) {
			problem = "payment for a subscription that has ended: refund required"
		}
	}
	if isEnded(before.Status) && isLive(ev.Status) && (before.ProviderRef == nil || ev.At.After(*before.EndedAt)) {
		if problem == "" {
			problem = "the subscription had already ended here, cancelled at the gateway: check for a payment to refund"
		}
		if err := ending.QueueCancelTx(ctx, tx, provider, ev.Ref); err != nil {
			return "", err
		}
	}
	return problem, s.save(ctx, tx, before, &after)
}

func clashes(ctx context.Context, tx pgx.Tx, sub subscription) (clash bool, err error) {
	a := sub.account()
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM subscriptions s WHERE `+accountSQL+` AND s.id <> $3
		AND (`+liveSQL+` OR ($4 AND s.trial_end IS NOT NULL)))`, a.ID, a.Kind, sub.ID, sub.Status == payments.SubTrialing).Scan(&clash); err != nil {
		return false, fmt.Errorf("subscriptions: other subscriptions: %w", err)
	}
	return clash, nil
}

func recordPayment(ctx context.Context, tx pgx.Tx, sub subscription, ev payments.SubscriptionEvent) error {
	if _, err := tx.Exec(ctx,
		`INSERT INTO subscription_payments (subscription_id, price_id, provider, invoice_ref, payment_ref, amount_cents, currency, paid_at)
		 VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, $7, $8)
		 ON CONFLICT (provider, invoice_ref) DO UPDATE SET payment_ref = COALESCE(subscription_payments.payment_ref, EXCLUDED.payment_ref)`,
		sub.ID, sub.PriceID, sub.Provider, ev.Invoice.Ref, ev.Invoice.PaymentRef, ev.Invoice.AmountCents, ev.Invoice.Currency, ev.At); err != nil {
		return fmt.Errorf("subscriptions: record payment: %w", err)
	}
	return nil
}

func linkPayment(ctx context.Context, tx pgx.Tx, provider string, ev payments.SubscriptionEvent) (string, error) {
	tag, err := tx.Exec(ctx, `UPDATE subscription_payments SET payment_ref = $3 WHERE provider = $1 AND invoice_ref = $2`, provider, ev.Invoice.Ref, ev.Invoice.PaymentRef)
	switch {
	case err != nil:
		return "", fmt.Errorf("subscriptions: link payment: %w", err)
	case tag.RowsAffected() > 0:
		return "", nil
	case time.Since(ev.At) < linkRetryWindow:
		return "", errInvoiceNotSeen
	}
	return "no matching subscription invoice", nil
}

func (s *Service) RecordRefund(ctx context.Context, provider string, ev payments.Event) (bool, error) {
	tag, err := s.pool.Exec(ctx,
		`UPDATE subscription_payments
		    SET refunded_cents = LEAST(amount_cents, CASE WHEN $3 <= 0 THEN amount_cents WHEN $4 THEN GREATEST(refunded_cents, $3) ELSE refunded_cents + $3 END)
		  WHERE provider = $1 AND payment_ref = $2`, provider, ev.PaymentRef, ev.AmountCents, ev.AmountIsTotal)
	if err != nil {
		return false, fmt.Errorf("subscriptions: record refund: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (s *Service) refresh(ctx context.Context, sub subscription) error {
	if sub.ProviderRef == nil {
		return nil
	}
	gateway, err := s.providers.Subscriptions(sub.Provider)
	if err != nil {
		return err
	}
	ev, err := gateway.Subscription(ctx, *sub.ProviderRef)
	if err != nil {
		return err
	}
	ev.At = ev.At.UTC().Truncate(time.Second)
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		problem, err := s.applyEventTx(ctx, tx, sub.Provider, ev)
		if problem != "" {
			slog.ErrorContext(ctx, "subscriptions: gateway state needs a look", "subscription_id", sub.ID, "problem", problem)
		}
		return err
	})
}

func (s *Service) Sweep(ctx context.Context, now time.Time) error {
	cfg, err := s.Settings(ctx)
	if err != nil {
		return err
	}
	unconfirmed, err := many[subscription](ctx, s.pool, subscriptionSQL+`WHERE s.status = 'incomplete' AND s.provider_ref IS NOT NULL
		AND s.created_at < $1::timestamptz - interval '`+confirmWait+`' ORDER BY s.created_at LIMIT $2`, now, sweepBatch)
	if err != nil {
		return err
	}
	var failed error
	for _, sub := range unconfirmed {
		if err := s.refresh(ctx, sub); err != nil {
			failed = errors.Join(failed, fmt.Errorf("subscriptions: confirm %s: %w", sub.ID, err))
		}
	}
	if _, err := s.pool.Exec(ctx, `UPDATE subscriptions SET status = '`+statusExpired+`', ended_at = $1, updated_at = now()
		WHERE status = 'incomplete' AND created_at < $1::timestamptz - interval '`+checkoutLifetime+`'`, now); err != nil {
		return fmt.Errorf("subscriptions: drop unpaid checkouts: %w", err)
	}
	due, err := many[subscription](ctx, s.pool, subscriptionSQL+`WHERE `+liveSQL+` AND ((s.status = 'past_due' AND s.past_due_since < $1::timestamptz - make_interval(days => $2))
		OR ((s.status <> 'past_due' OR s.cancel_at_period_end) AND s.current_period_end < $1::timestamptz - make_interval(secs => $3)))
		ORDER BY s.updated_at LIMIT $4`, now, cfg.GraceDays, renewalSlack.Seconds(), sweepBatch)
	if err != nil {
		return err
	}
	for _, sub := range due {
		if err := s.settle(ctx, sub, now, cfg.grace()); err != nil {
			failed = errors.Join(failed, fmt.Errorf("subscriptions: settle %s: %w", sub.ID, err))
		}
	}
	return errors.Join(failed, s.remindTrials(ctx, now))
}

func (s *Service) settle(ctx context.Context, sub subscription, now time.Time, grace time.Duration) error {
	if err := s.refresh(ctx, sub); err != nil && !errors.Is(err, payments.ErrUnknownProvider) {
		return err
	}
	return s.edit(ctx, sub.ID, func(tx pgx.Tx, cur *subscription) error {
		if !cur.applyDeadlines(now, grace) || cur.ProviderRef == nil {
			return nil
		}
		return ending.QueueCancelTx(ctx, tx, cur.Provider, *cur.ProviderRef)
	})
}

func (s *Service) remindTrials(ctx context.Context, now time.Time) error {
	ending, err := many[subscription](ctx, s.pool, subscriptionSQL+`WHERE s.status = 'trialing' AND NOT s.cancel_at_period_end
		AND s.trial_end > $1::timestamptz AND s.trial_end <= $1::timestamptz + interval '`+trialNotice+`'
		AND NOT EXISTS (SELECT 1 FROM jobs j WHERE j.idempotency_key LIKE 'subscription:' || s.id::text || ':trial_ending:%')
		ORDER BY s.trial_end LIMIT $2`, now, sweepBatch)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		for _, sub := range ending {
			p, err := priceByID(ctx, tx, sub.PriceID)
			if err != nil {
				return err
			}
			if err := s.email(ctx, tx, sub, "trial_ending", "Your "+p.TierName+" trial ends soon",
				"Your "+p.TierName+" trial ends on "+sub.TrialEnd.Format("2 January 2006")+", then the paid plan starts. To change or cancel it, go here:"); err != nil {
				return err
			}
		}
		return nil
	})
}

type SweepHandler struct{ svc *Service }

func NewSweepHandler(svc *Service) *SweepHandler { return &SweepHandler{svc: svc} }

func (h *SweepHandler) Handle(ctx context.Context, _ jobs.Job) error {
	return h.svc.Sweep(ctx, time.Now())
}

type CancelHandler struct{ svc *Service }

func NewCancelHandler(svc *Service) *CancelHandler { return &CancelHandler{svc: svc} }

func (h *CancelHandler) Handle(ctx context.Context, job jobs.Job) error {
	var p struct {
		Provider string `json:"provider"`
		Ref      string `json:"ref"`
	}
	if err := json.Unmarshal(job.Payload, &p); err != nil {
		return jobs.Permanent(fmt.Errorf("subscriptions: cancel payload: %w", err))
	}
	gateway, err := h.svc.providers.Subscriptions(p.Provider)
	if err != nil {
		return err
	}
	ev, err := gateway.Subscription(ctx, p.Ref)
	if err != nil {
		return err
	}
	if ev.Status == payments.SubCanceled {
		return nil
	}
	return gateway.CancelSubscription(ctx, p.Ref, false)
}
