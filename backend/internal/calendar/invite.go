package calendar

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// inviteTokenTTL mirrors orgs.InviteService's 7-day org-invite window
// (backend/internal/orgs/invite.go) — no reason for a calendar event invite
// to expire on a different schedule.
const inviteTokenTTL = 7 * 24 * time.Hour

// generateRawToken and hashToken duplicate orgs.generateRawToken /
// hashInviteToken (backend/internal/orgs/invite.go) at the statement level:
// 32 random bytes, hex-encoded, sha256'd. Six lines of stdlib glue isn't
// worth exporting from another package and taking a cross-package dependency
// for — every domain package in this codebase that hashes a token
// (orgs, here) keeps its own copy rather than sharing a "tokens" package.
func generateRawToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("rand read: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

func hashToken(payload string) string {
	sum := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(sum[:])
}

// newFeedToken mints a fresh personal-feed token payload ("userID:orgID:rawHex")
// and its hash. Embedding userID/orgID in the hashed payload (rather than
// looking them up purely by hash) costs nothing and matches the
// invite_id:rawHex shape orgs invites use.
func newFeedToken(userID, orgID string) (rawToken, hash string, err error) {
	raw, err := generateRawToken()
	if err != nil {
		return "", "", fmt.Errorf("calendar.newFeedToken: %w", err)
	}
	payload := userID + ":" + orgID + ":" + raw
	return payload, hashToken(payload), nil
}

// InviteExternal issues a bare-email invite to eventID. Only an existing
// owner/editor attendee or a calendar.events.manage holder may invite others
// (same gate as any other mutation on the event — an invite changes who can
// see/edit it, so it IS a mutation). The one-time token (id:rawHex) is emailed
// to the invited address and never returned to the inviter; only its hash is
// stored. If the email cannot be sent the invite is removed and the error
// returned, so no orphaned pending invite remains.
func (s *Service) InviteExternal(ctx context.Context, orgID, eventID, callerID, email, role string) (EventInvite, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return EventInvite{}, fmt.Errorf("%w: email is required", ErrInvalid)
	}
	if !IsValidInviteRole(role) {
		return EventInvite{}, fmt.Errorf("%w: role must be editor or viewer", ErrInvalid)
	}

	// Confirms eventID actually belongs to orgID before anything else — the
	// same order UpdateEvent/DeleteEvent use (org-scoped existence check
	// before the mutate-permission check).
	event, err := s.repo.GetByID(ctx, orgID, eventID)
	if err != nil {
		return EventInvite{}, fmt.Errorf("calendar.InviteExternal: %w", err)
	}

	allowed, err := s.canMutate(ctx, orgID, eventID, callerID)
	if err != nil {
		return EventInvite{}, fmt.Errorf("calendar.InviteExternal: %w", err)
	}
	if !allowed {
		return EventInvite{}, ErrForbidden
	}

	// Inserted with a placeholder hash first (mirrors orgs.InviteService.Create)
	// so the invite's own generated ID can be folded into the real token
	// payload before it's hashed.
	created, err := s.repo.CreateInvite(ctx, EventInvite{
		EventID:   eventID,
		Email:     email,
		Role:      role,
		ExpiresAt: time.Now().Add(inviteTokenTTL),
	})
	if err != nil {
		return EventInvite{}, fmt.Errorf("calendar.InviteExternal: %w", err)
	}

	rawHex, err := generateRawToken()
	if err != nil {
		return EventInvite{}, fmt.Errorf("calendar: generate invite token: %w", err)
	}
	deliverableToken := created.ID + ":" + rawHex
	tokenHash := hashToken(deliverableToken)

	created, err = s.repo.SetInviteTokenHash(ctx, created.ID, tokenHash)
	if err != nil {
		return EventInvite{}, fmt.Errorf("calendar.InviteExternal: %w", err)
	}

	if err := s.sendInvite(email, event.Title, deliverableToken); err != nil {
		if delErr := s.repo.DeleteInvite(ctx, created.ID, tokenHash); delErr != nil {
			slog.Error("calendar: invite email failed and cleanup failed", "invite_id", created.ID, "error", delErr)
		}
		return EventInvite{}, fmt.Errorf("calendar.InviteExternal: send invite email: %w", err)
	}

	return created, nil
}

// AcceptInvite validates rawToken ("inviteID:rawHex") and adds the calling
// user as an attendee of the invite's event with the invite's role. The caller
// must be signed in with a verified email equal to the invited address: the
// token alone is not proof of identity, no account is created here, and no org
// membership is granted. The attendee insert and token consumption happen in
// one transaction, and the token can be consumed only once.
//
// ponytail: an invitee who is not a member of the event's org becomes an
// attendee row but cannot open the event through the org-scoped calendar API;
// cross-org attendee viewing is a product change, not part of this fix.
func (s *Service) AcceptInvite(ctx context.Context, userID, rawToken string) (Event, error) {
	parts := strings.SplitN(rawToken, ":", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return Event{}, fmt.Errorf("%w: invalid invite token", ErrInvalid)
	}
	inviteID := parts[0]
	expectedHash := hashToken(inviteID + ":" + parts[1])

	inv, err := s.repo.GetInviteByTokenHash(ctx, expectedHash)
	if err != nil {
		return Event{}, fmt.Errorf("calendar.AcceptInvite: %w", err)
	}
	inv.ID = inviteID // bound by the hash match above
	if inv.AcceptedAt != nil {
		return Event{}, fmt.Errorf("%w: invite already accepted", ErrInvalid)
	}
	if time.Now().After(inv.ExpiresAt) {
		return Event{}, fmt.Errorf("%w: invite expired", ErrInvalid)
	}

	var email string
	var verified bool
	if err := s.repo.pool.QueryRow(ctx,
		`SELECT lower(email), email_verified FROM users WHERE id = $1 AND status = 'active'`, userID,
	).Scan(&email, &verified); err != nil {
		return Event{}, fmt.Errorf("calendar.AcceptInvite: load caller: %w", err)
	}
	if !verified || email != strings.ToLower(inv.Email) {
		return Event{}, ErrForbidden
	}

	event, err := s.repo.GetEventUnscoped(ctx, inv.EventID)
	if err != nil {
		return Event{}, fmt.Errorf("calendar.AcceptInvite: %w", err)
	}

	err = s.repo.tx(ctx, func(tx pgx.Tx) error {
		if txErr := s.repo.ConsumeInviteTokenTx(ctx, tx, expectedHash); txErr != nil {
			return txErr
		}
		if txErr := s.repo.AddAttendeeTx(ctx, tx, event.ID, userID, inv.Role); txErr != nil {
			return txErr
		}
		return s.repo.AcceptInviteTx(ctx, tx, inv.ID)
	})
	if err != nil {
		return Event{}, fmt.Errorf("calendar.AcceptInvite: %w", err)
	}
	return event, nil
}
