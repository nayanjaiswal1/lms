package handlers

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/mindforge/backend/internal/jobs"
)

type PaymentReconciler interface {
	ReconcilePayments(ctx context.Context, staleAfter time.Duration) (int, error)
}

type PaymentReconcileHandler struct {
	reconciler PaymentReconciler
	staleAfter time.Duration
}

func NewPaymentReconcileHandler(r PaymentReconciler, staleAfter time.Duration) *PaymentReconcileHandler {
	return &PaymentReconcileHandler{reconciler: r, staleAfter: staleAfter}
}

func (h *PaymentReconcileHandler) Handle(ctx context.Context, _ jobs.Job) error {
	n, err := h.reconciler.ReconcilePayments(ctx, h.staleAfter)
	if err != nil {
		return fmt.Errorf("payment reconcile: %w", err)
	}
	if n > 0 {
		slog.WarnContext(ctx, "payment reconcile: stuck items flagged", "count", n)
	}
	return nil
}
