package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/assignments"
	"github.com/mindforge/backend/internal/jobs"
	"github.com/mindforge/backend/internal/notifications"
)

// AssignmentReminderHandler sends the due-soon and overdue notices of course and path assignments.
type AssignmentReminderHandler struct {
	reminders *assignments.Reminders
}

// NewAssignmentReminderHandler constructs an AssignmentReminderHandler.
func NewAssignmentReminderHandler(pool *pgxpool.Pool, notif *notifications.Service) *AssignmentReminderHandler {
	return &AssignmentReminderHandler{reminders: assignments.NewReminders(pool, notif)}
}

// Handle sends the notices that are owed now; a re-run sends none twice.
func (h *AssignmentReminderHandler) Handle(ctx context.Context, _ jobs.Job) error {
	sent, err := h.reminders.Run(ctx, time.Now())
	if err != nil {
		return fmt.Errorf("handlers.assignment_reminder: %w", err)
	}
	slog.InfoContext(ctx, "handlers.assignment_reminder: notices sent", "sent", sent)
	return nil
}
