package orgpolicy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

const (
	policyPrefix = "orgpol:p:"
	startPrefix  = "orgpol:start:"
	seenPrefix   = "orgpol:seen:"

	policyTTL = 30 * time.Second

	seenGranularity = 30 * time.Second

	seenTTL  = time.Duration(MaxSessionIdle) * time.Minute
	startTTL = 24 * time.Hour
)

type Store struct {
	pool *pgxpool.Pool
	rdb  *redis.Client
}

func NewStore(pool *pgxpool.Pool, rdb *redis.Client) *Store { return &Store{pool: pool, rdb: rdb} }

type DB interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

const selectPolicy = `SELECT require_mfa, mfa_grace_days, mfa_required_since,
	session_max_minutes, session_idle_minutes, ip_allowlist
	FROM org_auth_config WHERE org_id = $1`

func scanPolicy(row pgx.Row) (Policy, error) {
	var p Policy
	var grace int16
	var maxMin, idleMin *int32
	if err := row.Scan(&p.RequireMFA, &grace, &p.MFARequiredSince, &maxMin, &idleMin, &p.IPAllowlist); err != nil {
		return Policy{}, err
	}
	p.MFAGraceDays = int(grace)
	p.SessionMaxMin, p.SessionIdleMin = intPtr(maxMin), intPtr(idleMin)
	if p.IPAllowlist == nil {
		p.IPAllowlist = []string{}
	}
	return p, nil
}

func intPtr(v *int32) *int {
	if v == nil {
		return nil
	}
	i := int(*v)
	return &i
}

func LoadFrom(ctx context.Context, db DB, orgID string) (Policy, error) {
	p, err := scanPolicy(db.QueryRow(ctx, selectPolicy, orgID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Policy{IPAllowlist: []string{}}, nil
	}
	if err != nil {
		return Policy{}, fmt.Errorf("orgpolicy: load: %w", err)
	}
	return p, nil
}

func (s *Store) Get(ctx context.Context, orgID string) (Policy, error) {
	if raw, err := s.rdb.Get(ctx, policyPrefix+orgID).Bytes(); err == nil {
		var p Policy
		if json.Unmarshal(raw, &p) == nil {
			return p, nil
		}
	}
	p, err := LoadFrom(ctx, s.pool, orgID)
	if err != nil {
		return Policy{}, err
	}
	if raw, err := json.Marshal(p); err == nil {
		_ = s.rdb.Set(ctx, policyPrefix+orgID, raw, policyTTL).Err()
	}
	return p, nil
}

func (s *Store) Invalidate(ctx context.Context, orgID string) {
	if s == nil || s.rdb == nil {
		return
	}
	_ = s.rdb.Del(context.WithoutCancel(ctx), policyPrefix+orgID).Err()
}

func Save(ctx context.Context, tx pgx.Tx, orgID string, p Policy) error {
	if p.IPAllowlist == nil {
		p.IPAllowlist = []string{}
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO org_auth_config (org_id, require_mfa, mfa_grace_days, mfa_required_since,
		        session_max_minutes, session_idle_minutes, ip_allowlist)
		 VALUES ($1, $2, $3, CASE WHEN $2 THEN now() END, $4, $5, $6)
		 ON CONFLICT (org_id) DO UPDATE SET
		   mfa_required_since   = CASE WHEN NOT $2 THEN NULL
		                               WHEN org_auth_config.require_mfa THEN org_auth_config.mfa_required_since
		                               ELSE now() END,
		   require_mfa          = $2,
		   mfa_grace_days       = $3,
		   session_max_minutes  = $4,
		   session_idle_minutes = $5,
		   ip_allowlist         = $6,
		   updated_at           = now()`,
		orgID, p.RequireMFA, p.MFAGraceDays, p.SessionMaxMin, p.SessionIdleMin, p.IPAllowlist,
	); err != nil {
		return fmt.Errorf("orgpolicy: save: %w", err)
	}
	return nil
}

func (s *Store) SessionTimes(ctx context.Context, familyID string, now time.Time) (started, lastSeen time.Time, err error) {
	if v, e := s.rdb.Get(ctx, startPrefix+familyID).Int64(); e == nil {
		started = time.Unix(v, 0)
	} else {
		var first *time.Time
		if err = s.pool.QueryRow(ctx,
			`SELECT MIN(created_at) FROM refresh_tokens WHERE family_id = $1`, familyID,
		).Scan(&first); err != nil {
			return time.Time{}, time.Time{}, fmt.Errorf("orgpolicy: session start: %w", err)
		}
		if first == nil {
			return now, time.Time{}, nil
		}
		started = *first
		_ = s.rdb.Set(ctx, startPrefix+familyID, started.Unix(), startTTL).Err()
	}

	if v, e := s.rdb.Get(ctx, seenPrefix+familyID).Int64(); e == nil {
		lastSeen = time.Unix(v, 0)
	}
	if lastSeen.IsZero() || now.Sub(lastSeen) >= seenGranularity {
		_ = s.rdb.Set(ctx, seenPrefix+familyID, strconv.FormatInt(now.Unix(), 10), seenTTL).Err()
	}
	return started, lastSeen, nil
}

func HasMFA(ctx context.Context, db DB, userID string) (bool, error) {
	var on bool
	if err := db.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM user_mfa WHERE user_id = $1 AND enabled_at IS NOT NULL)`, userID,
	).Scan(&on); err != nil {
		return false, fmt.Errorf("orgpolicy: mfa lookup: %w", err)
	}
	return on, nil
}

var messages = map[string]string{
	CodeIPBlocked:      "Your organization only allows sign-in from approved networks.",
	CodeMFARequired:    "Your organization requires two-factor authentication. Set it up to continue.",
	CodeSessionExpired: "Your session has ended under your organization's security policy. Please sign in again.",
}

func Message(code string) string { return messages[code] }

func (s *Store) CheckAccess(ctx context.Context, orgID, userID, ip string, now time.Time) (string, error) {
	p, err := s.Get(ctx, orgID)
	if err != nil {
		return "", err
	}
	return CheckAccess(ctx, s.pool, p, userID, ip, now)
}

func CheckAccess(ctx context.Context, db DB, p Policy, userID, ip string, now time.Time) (string, error) {
	if !p.IPAllowed(ip) {
		return CodeIPBlocked, nil
	}
	if p.MFAEnforced(now) {
		on, err := HasMFA(ctx, db, userID)
		if err != nil {
			return "", err
		}
		if !on {
			return CodeMFARequired, nil
		}
	}
	return "", nil
}
