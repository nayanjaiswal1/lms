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

const inviteTokenTTL = 7 * 24 * time.Hour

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

func newFeedToken(userID, orgID string) (rawToken, hash string, err error) {
	raw, err := generateRawToken()
	if err != nil {
		return "", "", fmt.Errorf("calendar.newFeedToken: %w", err)
	}
	payload := userID + ":" + orgID + ":" + raw
	return payload, hashToken(payload), nil
}

func (s *Service) InviteExternal(ctx context.Context, orgID, eventID, callerID, email, role string) (EventInvite, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return EventInvite{}, fmt.Errorf("%w: email is required", ErrInvalid)
	}
	if !IsValidInviteRole(role) {
		return EventInvite{}, fmt.Errorf("%w: role must be editor or viewer", ErrInvalid)
	}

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
	inv.ID = inviteID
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
