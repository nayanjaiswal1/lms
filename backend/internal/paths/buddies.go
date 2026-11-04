package paths

// Study buddies: two active members of one org pair up on a plain path and see each other's progress.
//
// HTTP contract (all under content.paths; JSON is snake_case like every other paths DTO):
//
//	GET   /api/paths/today
//	      -> TodayResponse     {"paths":[DayPlan]}  (DayPlan/PlanItem: see today.go)
//	POST  /api/paths/{id}/buddies                     body InviteRequest {"email":"x@y.z"}  (empty/absent email = link invite)
//	      -> 201 InviteResponse  link:  {"status":"link","buddy_id":"..","token":"..","expires_at":".."}
//	      -> 200 InviteResponse  email: {"status":"sent"}  (identical whether or not the account exists)
//	GET   /api/paths/{id}/buddies
//	      -> BuddiesResponse   {"buddies":[BuddyState]}
//	PATCH /api/paths/{id}/buddies/{bid}               body PatchBuddyRequest {"action":"accept|decline|cancel|revoke"}
//	                                                    or {"shares_notes":true|false}  (exactly one key; own side only)
//	      -> BuddyState
//	POST  /api/path-buddies/preview                   body TokenRequest {"token":".."}
//	      -> InvitePreview     {"inviter_name":"..","path_title":".."}  (404 when invalid, expired or not allowed for you)
//	POST  /api/path-buddies/accept                    body TokenRequest {"token":".."}
//	      -> BuddyState        (also subscribes the caller to the path, in the same transaction)
//	GET   /api/paths/{id}/buddies/progress
//	      -> BuddyProgressResponse {"buddies":[BuddyProgress]}
//
//	BuddyState    {"id","path_id","path_title","role":"inviter|invitee","status":"pending|accepted|declined|cancelled|revoked",
//	               "display_name":string|null,"shares_notes":bool,"other_shares_notes":bool,"created_at","responded_at":string|null}
//	BuddyProgress {"buddy_id","display_name","done":int,"total":int,"current_day":int,"today_planned":int,"today_done":int,
//	               "last_14_days":[{"date":"YYYY-MM-DD","done":int}] (14 entries, oldest first),
//	               "shares_notes":bool,"notes":[{"item_title","notes"}] (always []; filled only when the buddy shares notes)}
//
// Privacy: there is no user search or list endpoint. A user only ever reads another user through an accepted pair.
// display_name is null for the inviter until the pair is accepted (so an email invite never confirms an account),
// the invitee sees the inviter's name and the path title before accepting, and an inviter whose invite was
// declined still sees "pending". Declined and cancelled invites notify nobody. Nothing ranks buddies.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/httputil"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/usertz"
)

// Buddy statuses (path_buddies.status).
const (
	buddyPending   = "pending"
	buddyAccepted  = "accepted"
	buddyDeclined  = "declined"
	buddyCancelled = "cancelled"
	buddyRevoked   = "revoked"
)

// Buddy PATCH actions.
const (
	actionAccept  = "accept"
	actionDecline = "decline"
	actionCancel  = "cancel"
	actionRevoke  = "revoke"
)

// Roles of the caller in a pair.
const (
	roleInviter = "inviter"
	roleInvitee = "invitee"
)

// Notification types and limits.
const (
	NotifTypeBuddyInvite   = "path_buddy_invite"
	NotifTypeBuddyAccepted = "path_buddy_accepted"
	NotifTypeBuddyRevoked  = "path_buddy_revoked"

	buddyInviteTTL     = 7 * 24 * time.Hour
	buddyTokenBytes    = 32
	maxBuddyEmailLen   = 254
	maxBuddyStates     = 100
	maxSharedNotes     = 50
	progressWindowDays = 14
	buddyPathLinkFmt   = "/paths/%s"

	statusSent = "sent"
	statusLink = "link"
)

var (
	// ErrBuddyTransition: the action is not allowed from the pair's current state or for the caller's role.
	ErrBuddyTransition = errors.New("paths: buddy transition not allowed")
	// ErrBuddyInvite: the invite token is unknown, used, expired or not usable by the caller; one error for all so
	// a probe learns nothing.
	ErrBuddyInvite = errors.New("paths: buddy invite invalid")
	// ErrBuddyExists: the two users are already paired (or have an open invite) on this path.
	ErrBuddyExists = errors.New("paths: buddy pair exists")
)

// InviteRequest is the body of POST /api/paths/{id}/buddies.
type InviteRequest struct {
	Email string `json:"email"`
}

// InviteResponse is the invite result; token/buddy_id/expires_at are set for link invites only.
type InviteResponse struct {
	Status    string     `json:"status"`
	BuddyID   string     `json:"buddy_id,omitempty"`
	Token     string     `json:"token,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// PatchBuddyRequest changes a pair: either a state action or the caller's own notes-sharing consent.
type PatchBuddyRequest struct {
	Action      *string `json:"action"`
	SharesNotes *bool   `json:"shares_notes"`
}

// TokenRequest is the body of the token preview/accept endpoints.
type TokenRequest struct {
	Token string `json:"token"`
}

// InvitePreview is all an invitee may see before accepting.
type InvitePreview struct {
	InviterName string `json:"inviter_name"`
	PathTitle   string `json:"path_title"`
}

// BuddyState is one pair as the caller may see it.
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

// BuddiesResponse wraps the caller's pairs on one path.
type BuddiesResponse struct {
	Buddies []BuddyState `json:"buddies"`
}

// DayCount is one cell of the last-14-days grid.
type DayCount struct {
	Date string `json:"date"`
	Done int    `json:"done"`
}

// SharedNote is one item note a buddy chose to share.
type SharedNote struct {
	ItemTitle string `json:"item_title"`
	Notes     string `json:"notes"`
}

// BuddyProgress is an accepted buddy's progress on the path; notes only with their consent.
type BuddyProgress struct {
	BuddyID      string       `json:"buddy_id"`
	DisplayName  string       `json:"display_name"`
	Done         int          `json:"done"`
	Total        int          `json:"total"`
	CurrentDay   int          `json:"current_day"`
	TodayPlanned int          `json:"today_planned"`
	TodayDone    int          `json:"today_done"`
	Last14Days   []DayCount   `json:"last_14_days"`
	SharesNotes  bool         `json:"shares_notes"`
	Notes        []SharedNote `json:"notes"`
}

// BuddyProgressResponse wraps the caller's accepted buddies' progress.
type BuddyProgressResponse struct {
	Buddies []BuddyProgress `json:"buddies"`
}

// TodayResponse is GET /api/paths/today.
type TodayResponse struct {
	Paths []DayPlan `json:"paths"`
}

// nextStatus is the pair state machine: the status an action leads to, and whether the caller's role may take it.
func nextStatus(status, action, role string) (string, bool) {
	switch {
	case action == actionAccept && role == roleInvitee && status == buddyPending:
		return buddyAccepted, true
	case action == actionDecline && role == roleInvitee && status == buddyPending:
		return buddyDeclined, true
	case action == actionCancel && role == roleInviter && (status == buddyPending || status == buddyDeclined):
		return buddyCancelled, true
	case action == actionRevoke && status == buddyAccepted:
		return buddyRevoked, true
	}
	return "", false
}

// Buddies is the pairing store and its notifications.
type Buddies struct {
	pool  *pgxpool.Pool
	notif *notifications.Service
}

// NewBuddies constructs Buddies.
func NewBuddies(pool *pgxpool.Pool, notif *notifications.Service) *Buddies {
	return &Buddies{pool: pool, notif: notif}
}

func newInviteToken() (token, hash string, err error) {
	raw := make([]byte, buddyTokenBytes)
	if _, err := rand.Read(raw); err != nil {
		return "", "", fmt.Errorf("paths: buddy token: %w", err)
	}
	token = base64.RawURLEncoding.EncodeToString(raw)
	return token, hashToken(token), nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// displayNameSQL is the public name of user alias u (profile display name, else account name).
const displayNameSQL = `COALESCE(NULLIF(%[1]sp.display_name, ''), %[1]su.name)`

// Invite creates a link invite (email == "") or an email invite for a path inviterID tracks. An email invite
// stores an addressed row only when the account exists, is an active member of the org and can see the path;
// otherwise it stores an unaddressed one, so the caller cannot tell the cases apart.
func (b *Buddies) Invite(ctx context.Context, claimOrgID, inviterID, pathID, email string) (InviteResponse, error) {
	tx, err := b.pool.Begin(ctx)
	if err != nil {
		return InviteResponse{}, fmt.Errorf("paths: invite begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var title, slug, orgID, inviterName string
	err = tx.QueryRow(ctx,
		`SELECT p.name, p.slug, COALESCE(p.org_id, $3::uuid)::text, `+fmt.Sprintf(displayNameSQL, "i")+`
		   FROM paths p
		   JOIN user_paths up ON up.path_id = p.id AND up.user_id = $2
		   JOIN users iu ON iu.id = $2
		   LEFT JOIN user_profiles ip ON ip.user_id = $2
		  WHERE p.id = $1 AND p.deleted_at IS NULL AND p.kind = 'list'
		    AND EXISTS (SELECT 1 FROM org_members m WHERE m.org_id = COALESCE(p.org_id, $3::uuid) AND m.user_id = $2 AND m.status = 'active')`,
		pathID, inviterID, nullable(claimOrgID)).Scan(&title, &slug, &orgID, &inviterName)
	if errors.Is(err, pgx.ErrNoRows) {
		return InviteResponse{}, ErrNotFound
	}
	if err != nil {
		return InviteResponse{}, fmt.Errorf("paths: invite path: %w", err)
	}

	if email == "" {
		return b.linkInvite(ctx, tx, orgID, inviterID, pathID)
	}

	// An older unaddressed, token-less invite (the neutral kind) is replaced by this one.
	if _, err := tx.Exec(ctx,
		`UPDATE path_buddies SET status = 'cancelled', responded_at = now()
		  WHERE path_id = $1 AND inviter_id = $2 AND invitee_id IS NULL AND status = 'pending'
		    AND NOT EXISTS (SELECT 1 FROM path_buddy_invites i WHERE i.buddy_id = path_buddies.id)`, pathID, inviterID); err != nil {
		return InviteResponse{}, fmt.Errorf("paths: invite replace: %w", err)
	}
	inviteeID, err := b.matchInvitee(ctx, tx, email, inviterID, orgID, pathID)
	if err != nil {
		return InviteResponse{}, err
	}
	var buddyID string
	if inviteeID != "" {
		err = tx.QueryRow(ctx,
			`INSERT INTO path_buddies (org_id, path_id, inviter_id, invitee_id) VALUES ($1, $2, $3, $4)
			 ON CONFLICT DO NOTHING RETURNING id::text`, orgID, pathID, inviterID, inviteeID).Scan(&buddyID)
		if errors.Is(err, pgx.ErrNoRows) {
			inviteeID, err = "", nil // already paired: fall through to the neutral row
		}
		if err != nil {
			return InviteResponse{}, fmt.Errorf("paths: invite insert: %w", err)
		}
	}
	if inviteeID == "" {
		if err := tx.QueryRow(ctx,
			`INSERT INTO path_buddies (org_id, path_id, inviter_id) VALUES ($1, $2, $3) RETURNING id::text`,
			orgID, pathID, inviterID).Scan(&buddyID); err != nil {
			return InviteResponse{}, fmt.Errorf("paths: invite neutral insert: %w", err)
		}
	} else {
		if err := b.notify(ctx, tx, orgID, inviteeID, inviterID, NotifTypeBuddyInvite,
			fmt.Sprintf("%s invited you to study %s together", inviterName, title), slug, buddyID); err != nil {
			return InviteResponse{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return InviteResponse{}, fmt.Errorf("paths: invite commit: %w", err)
	}
	return InviteResponse{Status: statusSent}, nil
}

func (b *Buddies) linkInvite(ctx context.Context, tx pgx.Tx, orgID, inviterID, pathID string) (InviteResponse, error) {
	if _, err := tx.Exec(ctx,
		`UPDATE path_buddies SET status = 'cancelled', responded_at = now()
		  WHERE path_id = $1 AND inviter_id = $2 AND invitee_id IS NULL AND status = 'pending'
		    AND EXISTS (SELECT 1 FROM path_buddy_invites i WHERE i.buddy_id = path_buddies.id)`, pathID, inviterID); err != nil {
		return InviteResponse{}, fmt.Errorf("paths: link invite replace: %w", err)
	}
	token, hash, err := newInviteToken()
	if err != nil {
		return InviteResponse{}, err
	}
	var buddyID string
	if err := tx.QueryRow(ctx,
		`INSERT INTO path_buddies (org_id, path_id, inviter_id) VALUES ($1, $2, $3) RETURNING id::text`,
		orgID, pathID, inviterID).Scan(&buddyID); err != nil {
		return InviteResponse{}, fmt.Errorf("paths: link invite insert: %w", err)
	}
	expires := time.Now().Add(buddyInviteTTL)
	if _, err := tx.Exec(ctx,
		`INSERT INTO path_buddy_invites (buddy_id, token_hash, expires_at) VALUES ($1, $2, $3)`, buddyID, hash, expires); err != nil {
		return InviteResponse{}, fmt.Errorf("paths: link invite token: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return InviteResponse{}, fmt.Errorf("paths: link invite commit: %w", err)
	}
	return InviteResponse{Status: statusLink, BuddyID: buddyID, Token: token, ExpiresAt: &expires}, nil
}

// matchInvitee returns the id of the active org member with this email who can see the path, or "".
func (b *Buddies) matchInvitee(ctx context.Context, tx pgx.Tx, email, inviterID, orgID, pathID string) (string, error) {
	var id string
	err := tx.QueryRow(ctx,
		`SELECT u.id::text FROM users u
		  WHERE u.email = $1 AND u.status = 'active' AND u.id <> $2
		    AND EXISTS (SELECT 1 FROM org_members m WHERE m.org_id = $3 AND m.user_id = u.id AND m.status = 'active')`,
		email, inviterID, orgID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("paths: invite match: %w", err)
	}
	ok, err := canAccessBuddyPath(ctx, tx, id, orgID, pathID)
	if err != nil || !ok {
		return "", err
	}
	return id, nil
}

// canAccessBuddyPath reports whether userID is an active member of orgID and may view the plain path.
func canAccessBuddyPath(ctx context.Context, q Querier, userID, orgID, pathID string) (bool, error) {
	var ok bool
	err := q.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM org_members m WHERE m.org_id = $3 AND m.user_id = $1 AND m.status = 'active')
		    AND EXISTS (SELECT 1 FROM paths s WHERE s.id = $2 AND s.kind = 'list' AND `+fmt.Sprintf(canViewSQL, 1)+`)`,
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

// Respond applies a state action or a consent change to a pair the caller belongs to, in one transaction.
func (b *Buddies) Respond(ctx context.Context, userID, pathID, buddyID string, req PatchBuddyRequest) (BuddyState, error) {
	tx, err := b.pool.Begin(ctx)
	if err != nil {
		return BuddyState{}, fmt.Errorf("paths: buddy respond begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var row buddyRow
	err = tx.QueryRow(ctx,
		`SELECT b.id::text, b.org_id::text, b.path_id::text, p.name, p.slug, b.inviter_id::text, b.invitee_id::text, b.status
		   FROM path_buddies b JOIN paths p ON p.id = b.path_id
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
		if next == buddyAccepted {
			if err := b.acceptTx(ctx, tx, row, userID); err != nil {
				return BuddyState{}, err
			}
		} else {
			if _, err := tx.Exec(ctx, `UPDATE path_buddies SET status = $2, responded_at = now() WHERE id = $1`, row.ID, next); err != nil {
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

// acceptTx turns a pending pair into an accepted one for userID and tracks the path for them, inside tx.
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
	name, err := displayName(ctx, tx, userID)
	if err != nil {
		return err
	}
	return b.notify(ctx, tx, row.OrgID, row.InviterID, userID, NotifTypeBuddyAccepted,
		fmt.Sprintf("%s joined you on %s", name, row.PathTitle), row.PathSlug, row.ID)
}

const inviteLookupSQL = `SELECT b.id::text, b.org_id::text, b.path_id::text, p.name, p.slug, b.inviter_id::text, b.status
	   FROM path_buddy_invites i
	   JOIN path_buddies b ON b.id = i.buddy_id
	   JOIN paths p ON p.id = b.path_id AND p.deleted_at IS NULL
	  WHERE i.token_hash = $1 AND i.used_at IS NULL AND i.expires_at > now()
	    AND b.status = 'pending' AND b.invitee_id IS NULL`

func lookupInvite(ctx context.Context, q Querier, token, lock string) (buddyRow, error) {
	var row buddyRow
	err := q.QueryRow(ctx, inviteLookupSQL+lock, hashToken(token)).
		Scan(&row.ID, &row.OrgID, &row.PathID, &row.PathTitle, &row.PathSlug, &row.InviterID, &row.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return buddyRow{}, ErrBuddyInvite
	}
	if err != nil {
		return buddyRow{}, fmt.Errorf("paths: invite lookup: %w", err)
	}
	return row, nil
}

// Preview returns the only things a token holder may see before accepting; every refusal is ErrBuddyInvite.
func (b *Buddies) Preview(ctx context.Context, userID, token string) (InvitePreview, error) {
	row, err := lookupInvite(ctx, b.pool, token, "")
	if err != nil {
		return InvitePreview{}, err
	}
	if row.InviterID == userID {
		return InvitePreview{}, ErrBuddyInvite
	}
	ok, err := canAccessBuddyPath(ctx, b.pool, userID, row.OrgID, row.PathID)
	if err != nil {
		return InvitePreview{}, err
	}
	if !ok {
		return InvitePreview{}, ErrBuddyInvite
	}
	name, err := displayName(ctx, b.pool, row.InviterID)
	if err != nil {
		return InvitePreview{}, err
	}
	return InvitePreview{InviterName: name, PathTitle: row.PathTitle}, nil
}

// AcceptToken redeems a single-use link invite for userID: pairs them, tracks the path and notifies the inviter.
func (b *Buddies) AcceptToken(ctx context.Context, userID, token string) (BuddyState, error) {
	tx, err := b.pool.Begin(ctx)
	if err != nil {
		return BuddyState{}, fmt.Errorf("paths: accept begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	row, err := lookupInvite(ctx, tx, token, " FOR UPDATE OF i, b")
	if err != nil {
		return BuddyState{}, err
	}
	if row.InviterID == userID {
		return BuddyState{}, ErrBuddyInvite
	}
	if err := b.acceptTx(ctx, tx, row, userID); err != nil {
		return BuddyState{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE path_buddy_invites SET used_at = now() WHERE token_hash = $1`, hashToken(token)); err != nil {
		return BuddyState{}, fmt.Errorf("paths: accept mark used: %w", err)
	}
	states, err := buddyStates(ctx, tx, userID, row.PathID, row.ID)
	if err != nil {
		return BuddyState{}, err
	}
	if len(states) == 0 {
		return BuddyState{}, ErrNotFound
	}
	if err := tx.Commit(ctx); err != nil {
		return BuddyState{}, fmt.Errorf("paths: accept commit: %w", err)
	}
	return states[0], nil
}

// Pairs lists the caller's live pairs on a path.
func (b *Buddies) Pairs(ctx context.Context, userID, pathID string) ([]BuddyState, error) {
	return buddyStates(ctx, b.pool, userID, pathID, "")
}

// buddyStates reads the caller's pairs on a path (or one pair by id) as the caller may see them: the other
// party's name is shown to an invitee, and to an inviter only once accepted; a declined invite reads "pending".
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
		    AND ($3::uuid IS NOT NULL OR b.status IN ('pending', 'accepted', 'declined'))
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
			if s.Status == buddyDeclined {
				s.Status, s.RespondedAt = buddyPending, nil
			}
		}
		if !isInviter || s.Status == buddyAccepted {
			s.DisplayName = name
		}
		if !isInviter && s.Status == buddyPending {
			s.OtherSharesNotes = false
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("paths: buddy states rows: %w", err)
	}
	return out, nil
}

// Progress returns each accepted buddy's progress on the path. Only accepted pairs between two still-active
// org members are read; notes come back only when that buddy switched sharing on.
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
	today := local.Format(time.DateOnly)
	bp := BuddyProgress{Last14Days: []DayCount{}, Notes: []SharedNote{}, SharesNotes: shares}
	err = b.pool.QueryRow(ctx,
		`SELECT COUNT(si.id), COUNT(si.id) FILTER (WHERE upp.status = 'done'),
		        COALESCE(MAX(($3::date - up.started_on) + 1), 0),
		        COUNT(si.id) FILTER (WHERE si.day_offset = $3::date - up.started_on),
		        COUNT(si.id) FILTER (WHERE si.day_offset = $3::date - up.started_on AND upp.status = 'done')
		   FROM path_items si
		   LEFT JOIN user_paths up ON up.path_id = si.path_id AND up.user_id = $2
		   LEFT JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = $2
		  WHERE si.path_id = $1`, pathID, otherID, today).
		Scan(&bp.Total, &bp.Done, &bp.CurrentDay, &bp.TodayPlanned, &bp.TodayDone)
	if err != nil {
		return BuddyProgress{}, fmt.Errorf("paths: progress counts: %w", err)
	}
	counts := map[string]int{}
	rows, err := b.pool.Query(ctx,
		`SELECT (upp.solved_at AT TIME ZONE $3)::date::text, COUNT(*)
		   FROM path_items si
		   JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = $2 AND upp.status = 'done'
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

// ---- HTTP ----

// Today handles GET /api/paths/today: every tracked path's items due now plus carried-over ones.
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

// InviteBuddy handles POST /api/paths/{id}/buddies.
func (h *Handler) InviteBuddy(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var req InviteRequest
	if !httputil.DecodeJSONAllowEmpty(w, r, &req) {
		return
	}
	email := strings.TrimSpace(req.Email)
	if email != "" {
		if _, err := mail.ParseAddress(email); err != nil || len(email) > maxBuddyEmailLen {
			httputil.WriteFieldErrors(w, http.StatusUnprocessableEntity, map[string]string{"email": "Enter a valid email address."})
			return
		}
	}
	res, err := h.buddies.Invite(r.Context(), claims.OrgID, claims.UserID, chi.URLParam(r, "id"), email)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	status := http.StatusOK
	if res.Status == statusLink {
		status = http.StatusCreated
	}
	httputil.WriteJSON(w, status, res)
}

// ListBuddies handles GET /api/paths/{id}/buddies.
func (h *Handler) ListBuddies(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	states, err := h.buddies.Pairs(r.Context(), claims.UserID, chi.URLParam(r, "id"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, BuddiesResponse{Buddies: states})
}

// PatchBuddy handles PATCH /api/paths/{id}/buddies/{bid}.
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

// PreviewBuddyInvite handles POST /api/path-buddies/preview.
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

// AcceptBuddyInvite handles POST /api/path-buddies/accept.
func (h *Handler) AcceptBuddyInvite(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	token, ok := decodeToken(w, r)
	if !ok {
		return
	}
	state, err := h.buddies.AcceptToken(r.Context(), claims.UserID, token)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, state)
}

// BuddyProgress handles GET /api/paths/{id}/buddies/progress.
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
