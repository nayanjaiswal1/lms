package billing

import (
	"context"
	"log/slog"

	"github.com/mindforge/backend/internal/jobs"
)

const HandlerPayouts = "billing.payouts"

type PayoutHandler struct{ svc *Service }

func NewPayoutHandler(svc *Service) *PayoutHandler { return &PayoutHandler{svc: svc} }

func (h *PayoutHandler) Handle(ctx context.Context, _ jobs.Job) error {
	created, err := h.svc.MonthlyPayouts(ctx)
	slog.InfoContext(ctx, "billing: monthly payouts", "created", created)
	return err
}
