package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/config"
	"github.com/mindforge/backend/internal/digest"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
	"github.com/mindforge/backend/internal/paths"
)

// PathReminderHandler runs hourly; paths.Reminders picks the users whose own local hour is their chosen one.
type PathReminderHandler struct {
	reminders *paths.Reminders
}

// NewPathReminderHandler constructs a PathReminderHandler.
func NewPathReminderHandler(pool *pgxpool.Pool, notif *notifications.Service, cfg *config.Config) *PathReminderHandler {
	link := func(userID string) string {
		return digest.UnsubscribeURLFor(cfg.BackendURL, cfg.DigestUnsubscribeSecret, digest.KeyPathReminder, userID)
	}
	return &PathReminderHandler{reminders: paths.NewReminders(pool, notif, link)}
}

// Handle sends the due path reminders.
func (h *PathReminderHandler) Handle(ctx context.Context, _ jobs.Job) error {
	sent, err := h.reminders.Run(ctx, time.Now())
	if err != nil {
		return fmt.Errorf("handlers.path_reminder: %w", err)
	}
	slog.InfoContext(ctx, "handlers.path_reminder: reminders sent", "sent", sent)
	return nil
}
