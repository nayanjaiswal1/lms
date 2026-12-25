package subscriptions

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/entitlements"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/payments"
)

const (
	priceSQL = `SELECT p.id::text, p.tier_id, t.name AS tier_name, t.audience, t.position::int, p.billing_interval, p.currency,
	       p.amount_cents, p.provider, p.provider_price_ref, t.trial_days::int
	  FROM subscription_prices p JOIN pricing_tiers t ON t.id = p.tier_id `

	subscriptionSQL = `SELECT s.id::text, s.user_id::text, s.org_id::text, s.price_id::text, s.pending_price_id::text, s.provider, s.provider_ref,
	       s.customer_ref, s.status, s.current_period_start, s.current_period_end, s.trial_end, s.cancel_at_period_end, s.past_due_since,
	       s.paid_since, s.ended_at, s.granted_tier_id, s.previous_tier_id, s.last_event_at, s.last_snapshot_at
	  FROM subscriptions s `

	accountSQL = `((s.user_id = $1::uuid AND $2 = '` + accountUser + `') OR (s.org_id = $1::uuid AND $2 = '` + accountOrg + `'))`

	liveSQL = `s.status IN ('trialing', 'active', 'past_due')`

	emailHandler = "email.send"
)

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func one[T any](ctx context.Context, q querier, sql string, args ...any) (T, bool, error) {
	var zero T
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return zero, false, fmt.Errorf("subscriptions: query: %w", err)
	}
	v, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[T])
	if errors.Is(err, pgx.ErrNoRows) {
		return zero, false, nil
	}
	if err != nil {
		return zero, false, fmt.Errorf("subscriptions: read row: %w", err)
	}
	return v, true, nil
}

func many[T any](ctx context.Context, q querier, sql string, args ...any) ([]T, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("subscriptions: query: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByName[T])
	if err != nil {
		return nil, fmt.Errorf("subscriptions: read rows: %w", err)
	}
	return out, nil
}

func priceByID(ctx context.Context, q querier, id string) (price, error) {
	p, found, err := one[price](ctx, q, priceSQL+`WHERE p.id = $1`, id)
	if err == nil && !found {
		err = fmt.Errorf("subscriptions: price %s is gone", id)
	}
	return p, err
}

func (s *Service) live(ctx context.Context, q querier, a Account) (subscription, bool, error) {
	return one[subscription](ctx, q, subscriptionSQL+`WHERE `+accountSQL+` AND `+liveSQL, a.ID, a.Kind)
}

func (s *Service) save(ctx context.Context, tx pgx.Tx, before subscription, after *subscription) error {
	if err := s.syncTier(ctx, tx, after); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE subscriptions SET price_id = $2, pending_price_id = $3, provider_ref = $4, customer_ref = $5, status = $6,
		        current_period_start = $7, current_period_end = $8, trial_end = $9, cancel_at_period_end = $10, past_due_since = $11,
		        paid_since = $12, ended_at = $13, granted_tier_id = $14, previous_tier_id = $15, last_event_at = $16, last_snapshot_at = $17,
		        updated_at = now() WHERE id = $1`,
		after.ID, after.PriceID, after.PendingPriceID, after.ProviderRef, after.CustomerRef, after.Status,
		after.PeriodStart, after.PeriodEnd, after.TrialEnd, after.CancelAtPeriodEnd, after.PastDueSince,
		after.PaidSince, after.EndedAt, after.GrantedTierID, after.PreviousTierID, after.LastEventAt, after.LastSnapshotAt); err != nil {
		return fmt.Errorf("subscriptions: save %s: %w", after.ID, err)
	}
	if before.Status == after.Status {
		return nil
	}
	return s.announce(ctx, tx, before, *after)
}

func (s *Service) syncTier(ctx context.Context, tx pgx.Tx, sub *subscription) error {
	a := sub.account()
	if isEnded(sub.Status) {
		if sub.GrantedTierID == nil || sub.PreviousTierID == nil {
			return nil
		}
		if _, err := entitlements.ReplaceTierTx(ctx, tx, a.Kind, a.ID, *sub.GrantedTierID, *sub.PreviousTierID, "subscription ended"); err != nil {
			return err
		}
		sub.GrantedTierID = nil
		return nil
	}
	if !isLive(sub.Status) {
		return nil
	}
	p, err := priceByID(ctx, tx, sub.PriceID)
	if err != nil {
		return err
	}
	from := sub.GrantedTierID
	if from == nil {
		var current string
		if err := tx.QueryRow(ctx, `SELECT tier_id FROM users WHERE id = $1::uuid AND $2 = '`+accountUser+`'
			UNION ALL SELECT tier_id FROM organizations WHERE id = $1::uuid AND $2 = '`+accountOrg+`'`, a.ID, a.Kind).Scan(&current); err != nil {
			return fmt.Errorf("subscriptions: current plan: %w", err)
		}
		from, sub.PreviousTierID = &current, &current
	}
	if _, err := entitlements.ReplaceTierTx(ctx, tx, a.Kind, a.ID, *from, p.TierID, "subscription"); err != nil {
		return err
	}
	sub.GrantedTierID = &p.TierID
	return nil
}

func (s *Service) announce(ctx context.Context, tx pgx.Tx, before, after subscription) error {
	p, err := priceByID(ctx, tx, after.PriceID)
	if err != nil {
		return err
	}
	switch {
	case before.Status == payments.SubIncomplete && isLive(after.Status):
		return s.email(ctx, tx, after, "started", p.TierName+" is active", "Your "+p.TierName+" plan is active. You can manage it here:")
	case after.Status == payments.SubPastDue:
		cfg, err := loadSettings(ctx, tx)
		if err != nil {
			return err
		}
		until := after.PastDueSince.Add(cfg.grace()).Format("2 January 2006")
		return s.email(ctx, tx, after, fmt.Sprintf("past_due:%d", after.PastDueSince.Unix()), "Your "+p.TierName+" payment did not go through",
			"We could not take the payment for your "+p.TierName+" plan. You keep access until "+until+". Please check your payment details here:")
	case isEnded(after.Status) && isLive(before.Status):
		return s.email(ctx, tx, after, "ended", "Your "+p.TierName+" plan has ended",
			"Your "+p.TierName+" plan has ended and your account is back on its earlier plan. Your work is still there. You can subscribe again here:")
	}
	return nil
}

func (s *Service) email(ctx context.Context, tx pgx.Tx, sub subscription, key, subject, text string) error {
	a := sub.account()
	if _, err := tx.Exec(ctx,
		`INSERT INTO jobs (handler, status, priority, payload, idempotency_key)
		 SELECT '`+emailHandler+`', 'queued', $3, jsonb_build_object('type', 'notification', 'to', u.email, 'to_name', u.name,
		        'template_data', jsonb_build_object('subject', $4::text, 'body', $5::text)), 'subscription:' || $6::text || ':' || u.id::text
		   FROM users u
		  WHERE u.status = 'active' AND (($2 = '`+accountUser+`' AND u.id = $1::uuid) OR ($2 = '`+accountOrg+`' AND EXISTS (
		        SELECT 1 FROM effective_permissions ep WHERE ep.org_id = $1::uuid AND ep.user_id = u.id AND ep.code = '`+permManageOrg+`')))
		 ON CONFLICT (idempotency_key) DO NOTHING`,
		a.ID, a.Kind, jobs.PriorityHigh, subject, text+" "+s.pageURL(a, ""), sub.ID+":"+key); err != nil {
		return fmt.Errorf("subscriptions: queue email: %w", err)
	}
	return nil
}

func queueGatewayCancel(ctx context.Context, tx pgx.Tx, provider, ref string) error {
	if ref == "" {
		return nil
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO jobs (handler, status, priority, payload, idempotency_key, max_retries)
		 VALUES ($1, 'queued', $2, jsonb_build_object('provider', $3::text, 'ref', $4::text), 'subscription-cancel:' || $3::text || ':' || $4::text, 10)
		 ON CONFLICT (idempotency_key) DO NOTHING`, HandlerCancel, jobs.PriorityHigh, provider, ref); err != nil {
		return fmt.Errorf("subscriptions: queue gateway cancel: %w", err)
	}
	return nil
}

func (s *Service) edit(ctx context.Context, id string, fn func(tx pgx.Tx, sub *subscription) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		before, found, err := one[subscription](ctx, tx, subscriptionSQL+`WHERE s.id = $1 FOR UPDATE OF s`, id)
		if err != nil {
			return err
		}
		if !found {
			return ErrNoSubscription
		}
		after := before
		if err := fn(tx, &after); err != nil {
			return err
		}
		return s.save(ctx, tx, before, &after)
	})
}

func (s *Service) priceIDByRef(ctx context.Context, q querier, provider string) func(string) (string, error) {
	return func(ref string) (string, error) {
		p, _, err := one[price](ctx, q, priceSQL+`WHERE p.provider = $1 AND p.provider_price_ref = $2`, provider, ref)
		return p.ID, err
	}
}

func (s *Service) pickOffers(ctx context.Context, userID, audience string) ([]price, map[string][]price, error) {
	byKey := map[string][]price{}
	cfg, err := s.Settings(ctx)
	if err != nil || !cfg.Enabled {
		return nil, byKey, err
	}
	all, err := many[price](ctx, s.pool, priceSQL+`WHERE p.active AND t.audience = $1 ORDER BY (p.currency = $2) DESC, p.currency, t.position, p.billing_interval`, audience, s.currency)
	if err != nil {
		return nil, byKey, err
	}
	offers := []price{}
	for start := 0; start < len(all) && len(offers) == 0; {
		end := start
		for end < len(all) && all[end].Currency == all[start].Currency {
			end++
		}
		gateways, err := s.providers.Candidates(ctx, userID, all[start].Currency, "")
		if err != nil && !errors.Is(err, payments.ErrUnsupportedRoute) && !errors.Is(err, payments.ErrUnknownProvider) {
			return nil, byKey, err
		}
		for _, p := range all[start:end] {
			i := slices.IndexFunc(gateways, func(g payments.Provider) bool { return g.Name() == p.Provider })
			if i < 0 {
				continue
			}
			if _, ok := gateways[i].(payments.SubscriptionProvider); !ok {
				continue
			}
			key := p.TierID + "/" + p.Interval
			if len(byKey[key]) == 0 {
				offers = append(offers, p)
			}
			byKey[key] = append(byKey[key], p)
		}
		for _, list := range byKey {
			slices.SortStableFunc(list, func(a, b price) int { return gatewayIndex(gateways, a) - gatewayIndex(gateways, b) })
		}
		start = end
	}
	return offers, byKey, nil
}

func gatewayIndex(gateways []payments.Provider, p price) int {
	return slices.IndexFunc(gateways, func(g payments.Provider) bool { return g.Name() == p.Provider })
}
