package paths

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/usertz"
	"github.com/nayanjaiswal1/kit/httputil"
)

const (
	buddyPending   = "pending"
	buddyAccepted  = "accepted"
	buddyCancelled = "cancelled"
	buddyDeclined  = "declined"
	buddyRevoked   = "revoked"
)

const (
	actionAccept  = "accept"
	actionDecline = "decline"
	actionCancel  = "cancel"
	actionRevoke  = "revoke"
)

const (
	roleInviter = "inviter"
	roleInvitee = "invitee"
)

const (
	NotifTypeBuddyRequest  = "path_buddy_request"
	NotifTypeBuddyAccepted = "path_buddy_accepted"
	NotifTypeBuddyRevoked  = "path_buddy_revoked"

	buddyTokenBytes = 32
	maxBuddyStates  = 100

	maxBuddiesPerPath  = 10
	maxSharedNotes     = 50
	recentDoneLimit    = 5
	progressWindowDays = 14
	buddyPathLinkFmt   = "/paths/%s"
)

var (
	ErrBuddyTransition = errors.New("paths: buddy transition not allowed")

	ErrBuddyInvite = errors.New("paths: buddy invite invalid")

	ErrBuddyLimit = errors.New("paths: buddy limit reached")

	ErrBuddyExists = errors.New("paths: buddy pair exists")
)

type LinkState struct {
	Enabled bool   `json:"enabled"`
	Token   string `json:"token,omitempty"`
}

type SetLinkRequest struct {
	Enabled bool `json:"enabled"`
}

type PatchBuddyRequest struct {
	Action      *string `json:"action"`
	SharesNotes *bool   `json:"shares_notes"`
}

type TokenRequest struct {
	Token string `json:"token"`
}

type InvitePreview struct {
	InviterName string `json:"inviter_name"`
	PathTitle   string `json:"path_title"`
	PathSlug    string `json:"path_slug"`

	Description string `json:"description"`
	Items       int    `json:"items"`
}

type InvitePeek struct {
	InviterName string `json:"inviter_name"`
	PathTitle   string `json:"path_title"`
}

type BuddyState struct {
	ID               string     `json:"id"`
	PathID           string     `json:"path_id"`
	PathTitle        string     `json:"path_title"`
	Role             string     `json:"role"`
	Status           string     `json:"status"`
	DisplayName      *string    `json:"display_name"`
	SharesNotes      bool       `json:"shares_notes"`
	OtherSharesNotes bool       `json:"other_shares_notes"`
	CreatedAt        time.Time  `json:"created_at"`
	RespondedAt      *time.Time `json:"responded_at"`
}

type BuddiesResponse struct {
	Buddies []BuddyState `json:"buddies"`
	Link    LinkState    `json:"link"`
}

type DayCount struct {
	Date string `json:"date"`
	Done int    `json:"done"`
}

type SharedNote struct {
	ItemTitle string `json:"item_title"`
	Notes     string `json:"notes"`
}

type BuddyProgress struct {
	BuddyID      string     `json:"buddy_id"`
	DisplayName  string     `json:"display_name"`
	Done         int        `json:"done"`
	Total        int        `json:"total"`
	CurrentDay   int        `json:"current_day"`
	TodayPlanned int        `json:"today_planned"`
	TodayDone    int        `json:"today_done"`
	Last14Days   []DayCount `json:"last_14_days"`

	RecentDone []DoneItem `json:"recent_done"`
	NextUp     string     `json:"next_up"`

	DoneTags    []string     `json:"done_tags"`
	NextTag     string       `json:"next_tag"`
	SharesNotes bool         `json:"shares_notes"`
	Notes       []SharedNote `json:"notes"`
}

type DoneItem struct {
	Title string `json:"title"`
	Date  string `json:"date"`
}

type BuddyProgressResponse struct {
	Buddies []BuddyProgress `json:"buddies"`
}

type TodayResponse struct {
	Paths []DayPlan `json:"paths"`
}

func nextStatus(status, action, role string) (string, bool) {
	switch {
	case action == actionAccept && role == roleInviter && status == buddyPending:
		return buddyAccepted, true
	case action == actionDecline && role == roleInviter && status == buddyPending:
		return buddyDeclined, true
	case action == actionCancel && role == roleInvitee && status == buddyPending:
		return buddyCancelled, true
	case action == actionRevoke && status == buddyAccepted:
		return buddyRevoked, true
	}
	return "", false
}

type Buddies struct {
	pool  *pgxpool.Pool
	notif *notifications.Service
}

func NewBuddies(pool *pgxpool.Pool, notif *notifications.Service) *Buddies {
	return &Buddies{pool: pool, notif: notif}
}

func newToken() (string, error) {
	raw := make([]byte, buddyTokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("paths: buddy token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

const displayNameSQL = `COALESCE(NULLIF(%[1]sp.display_name, ''), %[1]su.name)`

func (b *Buddies) SetLink(ctx context.Context, claimOrgID, ownerID, pathID string, enabled bool) (LinkState, error) {
	tx, err := b.pool.Begin(ctx)
	if err != nil {
		return LinkState{}, fmt.Errorf("paths: link begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var orgID string
	err = tx.QueryRow(ctx,
		`SELECT COALESCE(p.org_id, $3::uuid)::text
		   FROM paths p
		   JOIN user_paths up ON up.path_id = p.id AND up.user_id = $2
		  WHERE p.id = $1 AND p.deleted_at IS NULL
		    AND EXISTS (SELECT 1 FROM org_members m WHERE m.org_id = COALESCE(p.org_id, $3::uuid) AND m.user_id = $2 AND m.status = 'active')
		  FOR UPDATE OF up`,
		pathID, ownerID, nullable(claimOrgID)).Scan(&orgID)
	if errors.Is(err, pgx.ErrNoRows) {
		return LinkState{}, ErrNotFound
	}
	if err != nil {
		return LinkState{}, fmt.Errorf("paths: link path: %w", err)
	}

	state := LinkState{}
	if enabled {
		token, err := newToken()
		if err != nil {
			return LinkState{}, err
		}
		if err := tx.QueryRow(ctx,
			`INSERT INTO path_buddy_links (path_id, owner_id, org_id, token) VALUES ($1, $2, $3, $4)
			 ON CONFLICT (path_id, owner_id) DO UPDATE SET token = path_buddy_links.token
			 RETURNING token`, pathID, ownerID, orgID, token).Scan(&state.Token); err != nil {
			return LinkState{}, fmt.Errorf("paths: link enable: %w", err)
		}
		state.Enabled = true
	} else {
		if _, err := tx.Exec(ctx, `DELETE FROM path_buddy_links WHERE path_id = $1 AND owner_id = $2`, pathID, ownerID); err != nil {
			return LinkState{}, fmt.Errorf("paths: link disable: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`UPDATE path_buddies SET status = 'cancelled', responded_at = now()
			  WHERE path_id = $1 AND inviter_id = $2 AND status = 'pending'`, pathID, ownerID); err != nil {
			return LinkState{}, fmt.Errorf("paths: link cancel requests: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return LinkState{}, fmt.Errorf("paths: link commit: %w", err)
	}
	return state, nil
}

func (b *Buddies) Link(ctx context.Context, ownerID, pathID string) (LinkState, error) {
	var token string
	err := b.pool.QueryRow(ctx, `SELECT token FROM path_buddy_links WHERE path_id = $1 AND owner_id = $2`, pathID, ownerID).Scan(&token)
	if errors.Is(err, pgx.ErrNoRows) {
		return LinkState{}, nil
	}
	if err != nil {
		return LinkState{}, fmt.Errorf("paths: link read: %w", err)
	}
	return LinkState{Enabled: true, Token: token}, nil
}

func canAccessBuddyPath(ctx context.Context, q Querier, userID, orgID, pathID string) (bool, error) {
	var ok bool
	err := q.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM org_members m WHERE m.org_id = $3 AND m.user_id = $1 AND m.status = 'active')
		    AND EXISTS (SELECT 1 FROM paths s WHERE s.id = $2 AND `+fmt.Sprintf(canViewSQL, 1)+`)`,
		userID, pathID, orgID).Scan(&ok)
	if err != nil {
		return false, fmt.Errorf("paths: buddy access: %w", err)
	}
	return ok, nil
}

func (b *Buddies) notify(ctx context.Context, tx pgx.Tx, orgID, toUser, actor, typ, title, slug, buddyID string) error {
	link, entity := fmt.Sprintf(buddyPathLinkFmt, slug), "path_buddy"
	if err := b.notif.Notify(ctx, tx, notifications.New{
		OrgID: orgID, UserID: toUser, Type: typ, Title: title, LinkURL: &link,
		EntityType: &entity, EntityID: &buddyID, ActorUserID: &actor,
		DedupeKey: typ + ":" + buddyID,
	}); err != nil {
		return fmt.Errorf("paths: buddy notify: %w", err)
	}
	return nil
}

type buddyRow struct {
	ID, OrgID, PathID, PathTitle, PathSlug, InviterID string
	InviteeID                                         *string
	Status                                            string
}

func (r buddyRow) roleOf(userID string) string {
	if r.InviterID == userID {
		return roleInviter
	}
	return roleInvitee
}

func (b *Buddies) Respond(ctx context.Context, userID, pathID, buddyID string, req PatchBuddyRequest) (BuddyState, error) {
	tx, err := b.pool.Begin(ctx)
	if err != nil {
		return BuddyState{}, fmt.Errorf("paths: buddy respond begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var row buddyRow
	err = tx.QueryRow(ctx,
		`SELECT b.id::text, b.org_id::text, b.path_id::text, p.name, p.slug, b.inviter_id::text, b.invitee_id::text, b.status
		   FROM path_buddies b JOIN paths p ON p.id = b.path_id AND p.deleted_at IS NULL
		  WHERE b.id = $1 AND b.path_id = $2 AND (b.inviter_id = $3 OR b.invitee_id = $3)
		  FOR UPDATE OF b`, buddyID, pathID, userID).
		Scan(&row.ID, &row.OrgID, &row.PathID, &row.PathTitle, &row.PathSlug, &row.InviterID, &row.InviteeID, &row.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return BuddyState{}, ErrNotFound
	}
	if err != nil {
		return BuddyState{}, fmt.Errorf("paths: buddy respond load: %w", err)
	}
	role := row.roleOf(userID)

	if req.SharesNotes != nil {
		if row.Status != buddyAccepted && row.Status != buddyPending {
			return BuddyState{}, ErrBuddyTransition
		}
		col := "invitee_shares_notes"
		if role == roleInviter {
			col = "inviter_shares_notes"
		}
		if _, err := tx.Exec(ctx, `UPDATE path_buddies SET `+col+` = $2 WHERE id = $1`, row.ID, *req.SharesNotes); err != nil {
			return BuddyState{}, fmt.Errorf("paths: buddy consent: %w", err)
		}
	} else {
		next, ok := nextStatus(row.Status, *req.Action, role)
		if !ok {
			return BuddyState{}, ErrBuddyTransition
		}
		if next == buddyAccepted && row.InviteeID != nil {
			if err := b.acceptTx(ctx, tx, row, *row.InviteeID); err != nil {
				return BuddyState{}, err
			}
		} else if _, err := tx.Exec(ctx, `UPDATE path_buddies SET status = $2, responded_at = now() WHERE id = $1`, row.ID, next); err != nil {
			return BuddyState{}, fmt.Errorf("paths: buddy status: %w", err)
		}
		if next == buddyRevoked {
			other := row.InviterID
			if role == roleInviter && row.InviteeID != nil {
				other = *row.InviteeID
			}
			name, err := displayName(ctx, tx, userID)
			if err != nil {
				return BuddyState{}, err
			}
			if err := b.notify(ctx, tx, row.OrgID, other, userID, NotifTypeBuddyRevoked,
				fmt.Sprintf("%s stopped studying %s with you", name, row.PathTitle), row.PathSlug, row.ID); err != nil {
				return BuddyState{}, err
			}
		}
	}
	states, err := buddyStates(ctx, tx, userID, pathID, row.ID)
	if err != nil {
		return BuddyState{}, err
	}
	if len(states) == 0 {
		return BuddyState{}, ErrNotFound
	}
	if err := tx.Commit(ctx); err != nil {
		return BuddyState{}, fmt.Errorf("paths: buddy respond commit: %w", err)
	}
	return states[0], nil
}

func displayName(ctx context.Context, q Querier, userID string) (string, error) {
	var name string
	if err := q.QueryRow(ctx,
		`SELECT `+fmt.Sprintf(displayNameSQL, "")+` FROM users u LEFT JOIN user_profiles p ON p.user_id = u.id WHERE u.id = $1`,
		userID).Scan(&name); err != nil {
		return "", fmt.Errorf("paths: display name: %w", err)
	}
	return name, nil
}

func (b *Buddies) acceptTx(ctx context.Context, tx pgx.Tx, row buddyRow, userID string) error {
	ok, err := canAccessBuddyPath(ctx, tx, userID, row.OrgID, row.PathID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrBuddyInvite
	}
	if _, err := tx.Exec(ctx,
		`UPDATE path_buddies SET status = 'accepted', invitee_id = $2, responded_at = now() WHERE id = $1`, row.ID, userID); err != nil {
		if isUniqueViolation(err) {
			return ErrBuddyExists
		}
		return fmt.Errorf("paths: buddy accept: %w", err)
	}
	today, err := localToday(ctx, tx, userID)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, subscribeSQL, userID, row.PathID, today); err != nil {
		return fmt.Errorf("paths: buddy subscribe: %w", err)
	}
	ownerName, err := displayName(ctx, tx, row.InviterID)
	if err != nil {
		return err
	}
	return b.notify(ctx, tx, row.OrgID, userID, row.InviterID, NotifTypeBuddyAccepted,
		fmt.Sprintf("%s accepted you as a study buddy on %s", ownerName, row.PathTitle), row.PathSlug, row.ID)
}

type linkTarget struct{ OrgID, PathID, PathTitle, PathSlug, OwnerID string }

func findLink(ctx context.Context, q Querier, token, lock string) (linkTarget, error) {
	var t linkTarget
	err := q.QueryRow(ctx,
		`SELECT l.org_id::text, l.path_id::text, p.name, p.slug, l.owner_id::text
		   FROM path_buddy_links l
		   JOIN paths p ON p.id = l.path_id AND p.deleted_at IS NULL
		   JOIN user_paths up ON up.path_id = l.path_id AND up.user_id = l.owner_id
		  WHERE l.token = $1 `+lock, token).
		Scan(&t.OrgID, &t.PathID, &t.PathTitle, &t.PathSlug, &t.OwnerID)
	if errors.Is(err, pgx.ErrNoRows) {
		return linkTarget{}, ErrBuddyInvite
	}
	if err != nil {
		return linkTarget{}, fmt.Errorf("paths: link lookup: %w", err)
	}
	return t, nil
}

func (b *Buddies) Preview(ctx context.Context, userID, token string) (InvitePreview, error) {
	t, err := findLink(ctx, b.pool, token, "")
	if err != nil {
		return InvitePreview{}, err
	}
	if t.OwnerID == userID {
		return InvitePreview{}, ErrBuddyInvite
	}
	ok, err := canAccessBuddyPath(ctx, b.pool, userID, t.OrgID, t.PathID)
	if err != nil {
		return InvitePreview{}, err
	}
	if !ok {
		return InvitePreview{}, ErrBuddyInvite
	}
	name, err := displayName(ctx, b.pool, t.OwnerID)
	if err != nil {
		return InvitePreview{}, err
	}
	out := InvitePreview{InviterName: name, PathTitle: t.PathTitle, PathSlug: t.PathSlug}
	if err := b.pool.QueryRow(ctx,
		`SELECT COALESCE(p.description, ''), (SELECT COUNT(*) FROM path_items WHERE path_id = p.id) FROM paths p WHERE p.id = $1`,
		t.PathID).Scan(&out.Description, &out.Items); err != nil {
		return InvitePreview{}, fmt.Errorf("paths: preview path: %w", err)
	}
	return out, nil
}

func (b *Buddies) Peek(ctx context.Context, token string) (InvitePeek, error) {
	t, err := findLink(ctx, b.pool, token, "")
	if err != nil {
		return InvitePeek{}, err
	}
	name, err := displayName(ctx, b.pool, t.OwnerID)
	if err != nil {
		return InvitePeek{}, err
	}
	return InvitePeek{InviterName: name, PathTitle: t.PathTitle}, nil
}

func (b *Buddies) Join(ctx context.Context, userID, token string) (BuddyState, error) {
	tx, err := b.pool.Begin(ctx)
	if err != nil {
		return BuddyState{}, fmt.Errorf("paths: join begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	t, err := findLink(ctx, tx, token, "FOR UPDATE OF up")
	if err != nil {
		return BuddyState{}, err
	}
	if t.OwnerID == userID {
		return BuddyState{}, ErrBuddyInvite
	}
	ok, err := canAccessBuddyPath(ctx, tx, userID, t.OrgID, t.PathID)
	if err != nil {
		return BuddyState{}, err
	}
	if !ok {
		return BuddyState{}, ErrBuddyInvite
	}
	var live int
	if err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM path_buddies WHERE path_id = $1 AND inviter_id = $2 AND status IN ('pending', 'accepted')`,
		t.PathID, t.OwnerID).Scan(&live); err != nil {
		return BuddyState{}, fmt.Errorf("paths: join count: %w", err)
	}
	if live >= maxBuddiesPerPath {
		return BuddyState{}, ErrBuddyLimit
	}
	var buddyID string
	if err := tx.QueryRow(ctx,
		`INSERT INTO path_buddies (org_id, path_id, inviter_id, invitee_id) VALUES ($1, $2, $3, $4) RETURNING id::text`,
		t.OrgID, t.PathID, t.OwnerID, userID).Scan(&buddyID); err != nil {
		if isUniqueViolation(err) {
			return BuddyState{}, ErrBuddyExists
		}
		return BuddyState{}, fmt.Errorf("paths: join insert: %w", err)
	}
	name, err := displayName(ctx, tx, userID)
	if err != nil {
		return BuddyState{}, err
	}
	if err := b.notify(ctx, tx, t.OrgID, t.OwnerID, userID, NotifTypeBuddyRequest,
		fmt.Sprintf("%s wants to study %s with you", name, t.PathTitle), t.PathSlug, buddyID); err != nil {
		return BuddyState{}, err
	}
	states, err := buddyStates(ctx, tx, userID, t.PathID, buddyID)
	if err != nil {
		return BuddyState{}, err
	}
	if len(states) == 0 {
		return BuddyState{}, ErrNotFound
	}
	if err := tx.Commit(ctx); err != nil {
		return BuddyState{}, fmt.Errorf("paths: join commit: %w", err)
	}
	return states[0], nil
}

func (b *Buddies) Pairs(ctx context.Context, userID, pathID string) ([]BuddyState, error) {
	return buddyStates(ctx, b.pool, userID, pathID, "")
}

func buddyStates(ctx context.Context, q Querier, userID, pathID, buddyID string) ([]BuddyState, error) {
	rows, err := q.Query(ctx,
		`SELECT b.id::text, b.path_id::text, p.name, b.inviter_id = $1, b.status,
		        `+fmt.Sprintf(displayNameSQL, "o")+`,
		        CASE WHEN b.inviter_id = $1 THEN b.inviter_shares_notes ELSE b.invitee_shares_notes END,
		        CASE WHEN b.inviter_id = $1 THEN b.invitee_shares_notes ELSE b.inviter_shares_notes END,
		        b.created_at, b.responded_at
		   FROM path_buddies b
		   JOIN paths p ON p.id = b.path_id AND p.deleted_at IS NULL
		   LEFT JOIN users ou ON ou.id = CASE WHEN b.inviter_id = $1 THEN b.invitee_id ELSE b.inviter_id END
		   LEFT JOIN user_profiles op ON op.user_id = ou.id
		  WHERE b.path_id = $2 AND (b.inviter_id = $1 OR b.invitee_id = $1)
		    AND ($3::uuid IS NULL OR b.id = $3::uuid)
		    AND ($3::uuid IS NOT NULL OR b.status IN ('pending', 'accepted'))
		  ORDER BY b.created_at DESC LIMIT $4`, userID, pathID, nullable(buddyID), maxBuddyStates)
	if err != nil {
		return nil, fmt.Errorf("paths: buddy states: %w", err)
	}
	defer rows.Close()
	out := []BuddyState{}
	for rows.Next() {
		var s BuddyState
		var isInviter bool
		var name *string
		if err := rows.Scan(&s.ID, &s.PathID, &s.PathTitle, &isInviter, &s.Status, &name,
			&s.SharesNotes, &s.OtherSharesNotes, &s.CreatedAt, &s.RespondedAt); err != nil {
			return nil, fmt.Errorf("paths: scan buddy state: %w", err)
		}
		s.Role = roleInvitee
		if isInviter {
			s.Role = roleInviter
		}
		s.DisplayName = name
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("paths: buddy states rows: %w", err)
	}
	return out, nil
}

func (b *Buddies) Progress(ctx context.Context, userID, pathID string, now time.Time) ([]BuddyProgress, error) {
	rows, err := b.pool.Query(ctx,
		`SELECT b.id::text, ou.id::text, `+fmt.Sprintf(displayNameSQL, "o")+`,
		        CASE WHEN b.inviter_id = $1 THEN b.invitee_shares_notes ELSE b.inviter_shares_notes END
		   FROM path_buddies b
		   JOIN users ou ON ou.id = CASE WHEN b.inviter_id = $1 THEN b.invitee_id ELSE b.inviter_id END AND ou.status = 'active'
		   LEFT JOIN user_profiles op ON op.user_id = ou.id
		  WHERE b.path_id = $2 AND b.status = 'accepted' AND (b.inviter_id = $1 OR b.invitee_id = $1)
		    AND (SELECT COUNT(*) FROM org_members m WHERE m.org_id = b.org_id AND m.status = 'active'
		                                                AND m.user_id IN (b.inviter_id, b.invitee_id)) = 2
		  ORDER BY b.created_at LIMIT $3`, userID, pathID, maxBuddyStates)
	if err != nil {
		return nil, fmt.Errorf("paths: progress pairs: %w", err)
	}
	type pair struct {
		buddyID, otherID, name string
		shares                 bool
	}
	var pairs []pair
	for rows.Next() {
		var p pair
		if err := rows.Scan(&p.buddyID, &p.otherID, &p.name, &p.shares); err != nil {
			rows.Close()
			return nil, fmt.Errorf("paths: scan progress pair: %w", err)
		}
		pairs = append(pairs, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("paths: progress pairs rows: %w", err)
	}
	out := []BuddyProgress{}
	for _, p := range pairs {
		bp, err := b.progressOf(ctx, p.otherID, pathID, now, p.shares)
		if err != nil {
			return nil, err
		}
		bp.BuddyID, bp.DisplayName = p.buddyID, p.name
		out = append(out, bp)
	}
	return out, nil
}

func (b *Buddies) progressOf(ctx context.Context, otherID, pathID string, now time.Time, shares bool) (BuddyProgress, error) {
	loc, err := usertz.Location(ctx, b.pool, otherID)
	if err != nil {
		return BuddyProgress{}, fmt.Errorf("paths: progress tz: %w", err)
	}
	local := now.In(loc)
	bp := BuddyProgress{Last14Days: []DayCount{}, RecentDone: []DoneItem{}, Notes: []SharedNote{}, DoneTags: []string{}, SharesNotes: shares}
	days, err := loadDays(ctx, b.pool, "", otherID, []string{pathID}, local, false)
	if err != nil {
		return BuddyProgress{}, err
	}
	cur := -1
	if len(days) > 0 {
		cur = days[0].State.Cur
		bp.CurrentDay = cur + 1
	}
	err = b.pool.QueryRow(ctx,
		`SELECT COUNT(si.id), COUNT(si.id) FILTER (WHERE upp.status = 'done' AND pia.topic_tag IS NOT NULL),
		        COUNT(si.id) FILTER (WHERE si.day_offset = $3::int),
		        COUNT(si.id) FILTER (WHERE si.day_offset = $3::int AND `+doneOnSheetSQL+`)
		   FROM path_items si
		   LEFT JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = $2
		   `+ackJoinSQL("$2")+`
		  WHERE si.path_id = $1`, pathID, otherID, cur).
		Scan(&bp.Total, &bp.Done, &bp.TodayPlanned, &bp.TodayDone)
	if err != nil {
		return BuddyProgress{}, fmt.Errorf("paths: progress counts: %w", err)
	}
	counts := map[string]int{}
	rows, err := b.pool.Query(ctx,
		`SELECT (upp.solved_at AT TIME ZONE $3)::date::text, COUNT(*)
		   FROM path_items si
		   JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = $2 AND upp.status = 'done'
		   JOIN path_item_acks pia ON pia.path_id = si.path_id AND pia.topic_tag = si.topic_tag AND pia.user_id = $2
		  WHERE si.path_id = $1 AND upp.solved_at >= $4::timestamptz
		  GROUP BY 1`, pathID, otherID, loc.String(), now.AddDate(0, 0, -(progressWindowDays+1)))
	if err != nil {
		return BuddyProgress{}, fmt.Errorf("paths: progress grid: %w", err)
	}
	for rows.Next() {
		var d string
		var n int
		if err := rows.Scan(&d, &n); err != nil {
			rows.Close()
			return BuddyProgress{}, fmt.Errorf("paths: scan progress grid: %w", err)
		}
		counts[d] = n
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return BuddyProgress{}, fmt.Errorf("paths: progress grid rows: %w", err)
	}
	for i := progressWindowDays - 1; i >= 0; i-- {
		d := local.AddDate(0, 0, -i).Format(time.DateOnly)
		bp.Last14Days = append(bp.Last14Days, DayCount{Date: d, Done: counts[d]})
	}
	drows, err := b.pool.Query(ctx,
		`SELECT si.title, (upp.solved_at AT TIME ZONE $3)::date::text
		   FROM path_items si
		   JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = $2 AND upp.status = 'done' AND upp.solved_at IS NOT NULL
		   JOIN path_item_acks pia ON pia.path_id = si.path_id AND pia.topic_tag = si.topic_tag AND pia.user_id = $2
		  WHERE si.path_id = $1
		  ORDER BY upp.solved_at DESC LIMIT $4`, pathID, otherID, loc.String(), recentDoneLimit)
	if err != nil {
		return BuddyProgress{}, fmt.Errorf("paths: progress recent: %w", err)
	}
	for drows.Next() {
		var d DoneItem
		if err := drows.Scan(&d.Title, &d.Date); err != nil {
			drows.Close()
			return BuddyProgress{}, fmt.Errorf("paths: scan progress recent: %w", err)
		}
		bp.RecentDone = append(bp.RecentDone, d)
	}
	drows.Close()
	if err := drows.Err(); err != nil {
		return BuddyProgress{}, fmt.Errorf("paths: progress recent rows: %w", err)
	}
	err = b.pool.QueryRow(ctx,
		`SELECT si.title, si.topic_tag FROM path_items si
		   LEFT JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = $2
		   `+ackJoinSQL("$2")+`
		  WHERE si.path_id = $1 AND NOT `+doneOnSheetSQL+`
		  ORDER BY si.order_index LIMIT 1`, pathID, otherID).Scan(&bp.NextUp, &bp.NextTag)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return BuddyProgress{}, fmt.Errorf("paths: progress next: %w", err)
	}
	trows, err := b.pool.Query(ctx,
		`SELECT si.topic_tag FROM path_items si
		   JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = $2 AND upp.status = 'done'
		   JOIN path_item_acks pia ON pia.path_id = si.path_id AND pia.topic_tag = si.topic_tag AND pia.user_id = $2
		  WHERE si.path_id = $1`, pathID, otherID)
	if err != nil {
		return BuddyProgress{}, fmt.Errorf("paths: progress done tags: %w", err)
	}
	for trows.Next() {
		var tag string
		if err := trows.Scan(&tag); err != nil {
			trows.Close()
			return BuddyProgress{}, fmt.Errorf("paths: scan progress done tag: %w", err)
		}
		bp.DoneTags = append(bp.DoneTags, tag)
	}
	trows.Close()
	if err := trows.Err(); err != nil {
		return BuddyProgress{}, fmt.Errorf("paths: progress done tags rows: %w", err)
	}
	if shares {
		nrows, err := b.pool.Query(ctx,
			`SELECT si.title, upp.notes::text
			   FROM path_items si
			   JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = $2 AND upp.notes <> '{}'::jsonb
			  WHERE si.path_id = $1
			  ORDER BY upp.solved_at DESC NULLS LAST LIMIT $3`, pathID, otherID, maxSharedNotes)
		if err != nil {
			return BuddyProgress{}, fmt.Errorf("paths: progress notes: %w", err)
		}
		defer nrows.Close()
		for nrows.Next() {
			var title, raw string
			if err := nrows.Scan(&title, &raw); err != nil {
				return BuddyProgress{}, fmt.Errorf("paths: scan progress note: %w", err)
			}
			if text := tiptapText(raw); text != "" {
				bp.Notes = append(bp.Notes, SharedNote{ItemTitle: title, Notes: text})
			}
		}
		if err := nrows.Err(); err != nil {
			return BuddyProgress{}, fmt.Errorf("paths: progress notes rows: %w", err)
		}
	}
	return bp, nil
}

func isUniqueViolation(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == pgUniqueViolation
}

const pgUniqueViolation = "23505"

func (h *Handler) Today(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	plans, err := TodayAndOverdue(r.Context(), h.repo.pool, claims.OrgID, claims.UserID, time.Now())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, TodayResponse{Paths: plans})
}

func (h *Handler) SetBuddyLink(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req SetLinkRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	link, err := h.buddies.SetLink(r.Context(), claims.OrgID, claims.UserID, chi.URLParam(r, "id"), req.Enabled)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, link)
}

func (h *Handler) ListBuddies(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	pathID := chi.URLParam(r, "id")
	states, err := h.buddies.Pairs(r.Context(), claims.UserID, pathID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	link, err := h.buddies.Link(r.Context(), claims.UserID, pathID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, BuddiesResponse{Buddies: states, Link: link})
}

func (h *Handler) PatchBuddy(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req PatchBuddyRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	if (req.Action == nil) == (req.SharesNotes == nil) {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"action": "Send exactly one of action or shares_notes."})
		return
	}
	if req.Action != nil {
		switch *req.Action {
		case actionAccept, actionDecline, actionCancel, actionRevoke:
		default:
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"action": "Unknown action."})
			return
		}
	}
	state, err := h.buddies.Respond(r.Context(), claims.UserID, chi.URLParam(r, "id"), chi.URLParam(r, "bid"), req)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, state)
}

func decodeToken(w http.ResponseWriter, r *http.Request) (string, bool) {
	var req TokenRequest
	if !httputil.DecodeJSON(w, r, &req) {
		return "", false
	}
	if req.Token == "" || len(req.Token) > 128 {
		httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"token": "token is required."})
		return "", false
	}
	return req.Token, true
}

func (h *Handler) PreviewBuddyInvite(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	token, ok := decodeToken(w, r)
	if !ok {
		return
	}
	res, err := h.buddies.Preview(r.Context(), claims.UserID, token)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}

func (h *Handler) PeekBuddyLink(w http.ResponseWriter, r *http.Request) {
	token, ok := decodeToken(w, r)
	if !ok {
		return
	}
	res, err := h.buddies.Peek(r.Context(), token)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}

func (h *Handler) JoinBuddyLink(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	token, ok := decodeToken(w, r)
	if !ok {
		return
	}
	state, err := h.buddies.Join(r.Context(), claims.UserID, token)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, state)
}

func (h *Handler) BuddyProgress(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	res, err := h.buddies.Progress(r.Context(), claims.UserID, chi.URLParam(r, "id"), time.Now())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, BuddyProgressResponse{Buddies: res})
}
