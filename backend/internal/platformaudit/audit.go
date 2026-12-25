package platformaudit

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

type Execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

const (
	TargetUser             = "user"
	TargetOrg              = "org"
	TargetPlanLimit        = "plan_limit"
	TargetFeatureGroup     = "feature_group"
	TargetOrgFeature       = "org_feature"
	TargetPricingTier      = "pricing_tier"
	TargetWhatsNew         = "whats_new"
	TargetAccessReq        = "access_request"
	TargetSetting          = "setting"
	TargetJob              = "job"
	TargetOpsAlert         = "ops_alert_rules"
	TargetChangeReq        = "org_change_request"
	TargetLabBlock         = "lab_block_version"
	TargetLabset           = "labset"
	TargetPurchase         = "purchase"
	TargetPaymentEvent     = "payment_event"
	TargetEmailLog         = "email_log"
	TargetEmailSuppression = "email_suppression"
	TargetAIBudget         = "ai_budget"
	TargetExperiment       = "experiment"
)

type Entry struct {
	ActorID    string
	Action     string
	TargetType string
	TargetID   string
	Before     any
	After      any
}

func Record(ctx context.Context, q Execer, e Entry) error {
	if e.ActorID == "" || e.Action == "" {
		return fmt.Errorf("platformaudit: actor and action are required")
	}
	before, err := jsonOrNil(e.Before)
	if err != nil {
		return fmt.Errorf("platformaudit: marshal before: %w", err)
	}
	after, err := jsonOrNil(e.After)
	if err != nil {
		return fmt.Errorf("platformaudit: marshal after: %w", err)
	}
	if _, err := q.Exec(ctx,
		`INSERT INTO platform_audit_logs
		   (actor_user_id, action, target_type, target_id, target_user_id, before_state, after_state)
		 VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, ''),
		         CASE WHEN $3 = 'user' THEN NULLIF($4, '')::uuid END, $5, $6)`,
		e.ActorID, e.Action, e.TargetType, e.TargetID, before, after,
	); err != nil {
		return fmt.Errorf("platformaudit: record %s: %w", e.Action, err)
	}
	return nil
}

func jsonOrNil(v any) ([]byte, error) {
	if v == nil {
		return nil, nil
	}
	return json.Marshal(v)
}
