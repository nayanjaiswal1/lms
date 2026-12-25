package subscriptions

import (
	"time"

	"github.com/mindforge/backend/internal/entitlements/accounttier"
	"github.com/mindforge/backend/internal/payments"
)

const (
	statusExpired = "expired"

	accountUser = accounttier.KindUser
	accountOrg  = accounttier.KindOrg
)

type price struct {
	ID          string `db:"id"`
	TierID      string `db:"tier_id"`
	TierName    string `db:"tier_name"`
	Audience    string `db:"audience"`
	Position    int    `db:"position"`
	Interval    string `db:"billing_interval"`
	Currency    string `db:"currency"`
	AmountCents int    `db:"amount_cents"`
	Provider    string `db:"provider"`
	Ref         string `db:"provider_price_ref"`
	TrialDays   int    `db:"trial_days"`
}

type subscription struct {
	ID                string     `db:"id"`
	UserID            *string    `db:"user_id"`
	OrgID             *string    `db:"org_id"`
	PriceID           string     `db:"price_id"`
	PendingPriceID    *string    `db:"pending_price_id"`
	Provider          string     `db:"provider"`
	ProviderRef       *string    `db:"provider_ref"`
	CustomerRef       *string    `db:"customer_ref"`
	Status            string     `db:"status"`
	PeriodStart       *time.Time `db:"current_period_start"`
	PeriodEnd         *time.Time `db:"current_period_end"`
	TrialEnd          *time.Time `db:"trial_end"`
	CancelAtPeriodEnd bool       `db:"cancel_at_period_end"`
	PastDueSince      *time.Time `db:"past_due_since"`
	PaidSince         *time.Time `db:"paid_since"`
	EndedAt           *time.Time `db:"ended_at"`
	GrantedTierID     *string    `db:"granted_tier_id"`
	PreviousTierID    *string    `db:"previous_tier_id"`
	LastEventAt       *time.Time `db:"last_event_at"`
	LastSnapshotAt    *time.Time `db:"last_snapshot_at"`
}

func (s subscription) account() Account {
	if s.OrgID != nil {
		return Account{Kind: accountOrg, ID: *s.OrgID}
	}
	return Account{Kind: accountUser, ID: *s.UserID}
}

func isLive(status string) bool {
	return status == payments.SubTrialing || status == payments.SubActive || status == payments.SubPastDue
}

func isEnded(status string) bool { return status == payments.SubCanceled || status == statusExpired }

func rank(status string) int {
	switch status {
	case payments.SubTrialing:
		return 1
	case payments.SubPastDue:
		return 2
	case payments.SubActive:
		return 3
	case payments.SubCanceled, statusExpired:
		return 4
	}
	return 0
}

func (s *subscription) setStatus(status string, at time.Time) {
	if status == s.Status {
		return
	}
	s.Status, s.PastDueSince = status, nil
	switch {
	case status == payments.SubPastDue:
		s.PastDueSince = &at
	case status == payments.SubActive && s.PaidSince == nil:
		s.PaidSince = &at
	case isEnded(status):
		s.EndedAt, s.PendingPriceID = &at, nil
	}
}

func (s *subscription) merge(ev payments.SubscriptionEvent, priceIDByRef func(ref string) (string, error)) error {
	if s.ProviderRef == nil && ev.Ref != "" {
		s.ProviderRef = &ev.Ref
	}
	if s.CustomerRef == nil && ev.CustomerRef != "" {
		s.CustomerRef = &ev.CustomerRef
	}
	if isEnded(s.Status) {
		return nil
	}
	if ev.Snapshot != nil && notOlder(ev.At, s.LastSnapshotAt) {
		if err := s.mergeSnapshot(*ev.Snapshot, priceIDByRef); err != nil {
			return err
		}
		s.LastSnapshotAt = &ev.At
	}
	if s.accepts(ev) {
		s.setStatus(ev.Status, ev.At)
		s.LastEventAt = &ev.At
	}
	return nil
}

func (s *subscription) accepts(ev payments.SubscriptionEvent) bool {
	switch {
	case ev.Status == payments.SubCanceled:
		return true
	case !isLive(ev.Status):
		return false
	case ev.Status == payments.SubPastDue && s.Status == payments.SubIncomplete:
		return false
	case s.LastEventAt == nil || ev.At.After(*s.LastEventAt):
		return true
	}
	return ev.At.Equal(*s.LastEventAt) && rank(ev.Status) >= rank(s.Status)
}

func notOlder(at time.Time, last *time.Time) bool { return last == nil || !at.Before(*last) }

func (s *subscription) mergeSnapshot(snap payments.SubscriptionSnapshot, priceIDByRef func(string) (string, error)) error {
	rolled := snap.PeriodStart != nil && s.PeriodEnd != nil && !snap.PeriodStart.Before(*s.PeriodEnd)
	if snap.PriceRef != "" {
		id, err := priceIDByRef(snap.PriceRef)
		if err != nil {
			return err
		}
		pending := s.PendingPriceID != nil && id == *s.PendingPriceID
		if id != "" && (!pending || rolled) {
			s.PriceID = id
			if pending {
				s.PendingPriceID = nil
			}
		}
	}
	if snap.PeriodStart != nil {
		s.PeriodStart = snap.PeriodStart
	}
	if snap.PeriodEnd != nil {
		s.PeriodEnd = snap.PeriodEnd
	}
	if snap.TrialEnd != nil {
		s.TrialEnd = snap.TrialEnd
	}
	if snap.CancelAtPeriodEnd != nil {
		s.CancelAtPeriodEnd = *snap.CancelAtPeriodEnd
	}
	return nil
}

func (s *subscription) applyDeadlines(now time.Time, grace time.Duration) (expired bool) {
	overdue := s.PeriodEnd != nil && now.After(s.PeriodEnd.Add(renewalSlack))
	switch {
	case !isLive(s.Status):
	case s.CancelAtPeriodEnd && overdue:
		s.setStatus(payments.SubCanceled, *s.PeriodEnd)
		return true
	case s.Status == payments.SubPastDue && now.After(s.PastDueSince.Add(grace)):
		s.setStatus(statusExpired, now)
		return true
	case s.Status != payments.SubPastDue && overdue:
		s.setStatus(payments.SubPastDue, *s.PeriodEnd)
	}
	return false
}

func changeTiming(from, to price) (payments.ChangeTiming, bool) {
	switch {
	case from.ID == to.ID || from.Provider != to.Provider || from.Currency != to.Currency || from.Audience != to.Audience:
		return 0, false
	case from.Interval == payments.IntervalYear && to.Interval == payments.IntervalMonth:
		return 0, false
	case to.Position > from.Position || to.TierID == from.TierID:
		return payments.ChangeNow, true
	case to.Interval == from.Interval:
		return payments.ChangeAtRenewal, true
	}
	return 0, false
}
