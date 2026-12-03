package platformsettings

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/platformaudit"
)

const (
	keySiteBanner  = "site_banner"
	keyMaintenance = "maintenance"

	// MaxMessageLen bounds banner and maintenance text (runes).
	MaxMessageLen = 500

	SeverityInfo     = "info"
	SeverityWarn     = "warn"
	SeverityCritical = "critical"
)

// ErrInvalid marks input the caller can fix; the message is safe to show.
var ErrInvalid = errors.New("invalid")

// Banner is the site-wide notice shown in the app shell and on public pages.
// It is stored as JSON under one platform_settings row; the row's updated_at
// is the banner's version, so editing it brings back a dismissed banner.
type Banner struct {
	Message     string     `json:"message"`
	Severity    string     `json:"severity"`
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
	Dismissible bool       `json:"dismissible"`
}

// ActiveAt reports whether the banner is inside its optional window: shown from
// StartsAt (inclusive) until EndsAt (exclusive); a missing bound is open-ended.
func (b Banner) ActiveAt(now time.Time) bool {
	if b.StartsAt != nil && now.Before(*b.StartsAt) {
		return false
	}
	if b.EndsAt != nil && !now.Before(*b.EndsAt) {
		return false
	}
	return true
}

// Validate normalizes the banner (trims the message) and rejects bad input.
func (b *Banner) Validate() error {
	b.Message = strings.TrimSpace(b.Message)
	switch {
	case b.Message == "":
		return fmt.Errorf("%w: message is required", ErrInvalid)
	case len([]rune(b.Message)) > MaxMessageLen:
		return fmt.Errorf("%w: message must be at most %d characters", ErrInvalid, MaxMessageLen)
	case b.Severity != SeverityInfo && b.Severity != SeverityWarn && b.Severity != SeverityCritical:
		return fmt.Errorf("%w: severity must be info, warn or critical", ErrInvalid)
	case b.StartsAt != nil && b.EndsAt != nil && !b.EndsAt.After(*b.StartsAt):
		return fmt.Errorf("%w: end time must be after the start time", ErrInvalid)
	}
	return nil
}

// Maintenance is the read-only switch: while Enabled, the API refuses writes
// from everyone but platform staff.
type Maintenance struct {
	Enabled bool   `json:"enabled"`
	Message string `json:"message"`
}

// DefaultMaintenanceMessage is shown when staff turn the switch on without text.
const DefaultMaintenanceMessage = "MindForge is in read-only maintenance. You can browse, but changes are paused for a short while."

// SiteStatus is what every visitor may see: the banner when it is inside its
// window, and the maintenance switch.
type SiteStatus struct {
	Banner      *Banner
	Version     time.Time // banner row's updated_at; zero without a banner
	Maintenance Maintenance
}

// ReadSiteStatus returns the stored banner (even outside its window; callers
// filter with ActiveAt) and maintenance state in one lookup.
func ReadSiteStatus(ctx context.Context, pool *pgxpool.Pool) (SiteStatus, error) {
	var st SiteStatus
	rows, err := pool.Query(ctx,
		`SELECT key, value, updated_at FROM platform_settings WHERE key IN ($1, $2)`, keySiteBanner, keyMaintenance)
	if err != nil {
		return st, fmt.Errorf("platformsettings: site status: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var key, value string
		var updated time.Time
		if err := rows.Scan(&key, &value, &updated); err != nil {
			return st, fmt.Errorf("platformsettings: site status scan: %w", err)
		}
		switch key {
		case keySiteBanner:
			var b Banner
			if err := json.Unmarshal([]byte(value), &b); err != nil {
				return st, fmt.Errorf("platformsettings: decode banner: %w", err)
			}
			st.Banner, st.Version = &b, updated
		case keyMaintenance:
			if err := json.Unmarshal([]byte(value), &st.Maintenance); err != nil {
				return st, fmt.Errorf("platformsettings: decode maintenance: %w", err)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return st, fmt.Errorf("platformsettings: site status rows: %w", err)
	}
	return st, nil
}

// MaintenanceOn is the per-write check: one primary-key lookup.
func MaintenanceOn(ctx context.Context, pool *pgxpool.Pool) (Maintenance, error) {
	var value string
	err := pool.QueryRow(ctx, `SELECT value FROM platform_settings WHERE key = $1`, keyMaintenance).Scan(&value)
	if errors.Is(err, pgx.ErrNoRows) {
		return Maintenance{}, nil
	}
	if err != nil {
		return Maintenance{}, fmt.Errorf("platformsettings: maintenance: %w", err)
	}
	var m Maintenance
	if err := json.Unmarshal([]byte(value), &m); err != nil {
		return Maintenance{}, fmt.Errorf("platformsettings: decode maintenance: %w", err)
	}
	return m, nil
}

// SetBanner saves the banner (validated) and audits the change. It returns the
// banner as stored, so the editor shows the normalized text.
func SetBanner(ctx context.Context, pool *pgxpool.Pool, b Banner, userID string) (Banner, error) {
	if err := b.Validate(); err != nil {
		return Banner{}, err
	}
	return b, saveJSON(ctx, pool, keySiteBanner, "site_banner.set", userID, b)
}

// ClearBanner removes the banner and audits it.
func ClearBanner(ctx context.Context, pool *pgxpool.Pool, userID string) error {
	return saveJSON(ctx, pool, keySiteBanner, "site_banner.cleared", userID, nil)
}

// SetMaintenance turns read-only mode on or off and audits it. An empty
// message falls back to DefaultMaintenanceMessage. It returns the state as
// stored, default message included.
func SetMaintenance(ctx context.Context, pool *pgxpool.Pool, m Maintenance, userID string) (Maintenance, error) {
	m.Message = strings.TrimSpace(m.Message)
	if len([]rune(m.Message)) > MaxMessageLen {
		return Maintenance{}, fmt.Errorf("%w: message must be at most %d characters", ErrInvalid, MaxMessageLen)
	}
	if m.Message == "" {
		m.Message = DefaultMaintenanceMessage
	}
	action := "maintenance.disabled"
	if m.Enabled {
		action = "maintenance.enabled"
	}
	return m, saveJSON(ctx, pool, keyMaintenance, action, userID, m)
}

// saveJSON upserts key (or deletes it when val is nil) and records the audit
// entry in the same transaction.
func saveJSON(ctx context.Context, pool *pgxpool.Pool, key, action, userID string, val any) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("platformsettings: %s: begin: %w", key, err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var before *string
	if err := tx.QueryRow(ctx, `SELECT value FROM platform_settings WHERE key = $1 FOR UPDATE`, key).Scan(&before); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("platformsettings: read %s: %w", key, err)
	}

	var after *string
	if val == nil {
		if _, err := tx.Exec(ctx, `DELETE FROM platform_settings WHERE key = $1`, key); err != nil {
			return fmt.Errorf("platformsettings: clear %s: %w", key, err)
		}
	} else {
		raw, err := json.Marshal(val)
		if err != nil {
			return fmt.Errorf("platformsettings: encode %s: %w", key, err)
		}
		s := string(raw)
		after = &s
		if _, err := tx.Exec(ctx,
			`INSERT INTO platform_settings (key, value, updated_by) VALUES ($1, $2, $3)
			 ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_by = EXCLUDED.updated_by, updated_at = now()`,
			key, s, userID,
		); err != nil {
			return fmt.Errorf("platformsettings: set %s: %w", key, err)
		}
	}

	if err := platformaudit.Record(ctx, tx, platformaudit.Entry{
		ActorID: userID, Action: action,
		TargetType: platformaudit.TargetSetting, TargetID: key,
		Before: map[string]*string{"value": before}, After: map[string]*string{"value": after},
	}); err != nil {
		return fmt.Errorf("platformsettings: audit %s: %w", key, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("platformsettings: %s: commit: %w", key, err)
	}
	return nil
}
