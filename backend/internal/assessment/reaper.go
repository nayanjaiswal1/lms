package assessment

import (
	"context"
	"fmt"
	"log/slog"
)

func (h *Handler) AutoSubmitExpiredAttempts(ctx context.Context, limit int) (int, error) {
	refs, err := h.repo.ListExpiredInProgressAttempts(ctx, limit)
	if err != nil {
		return 0, fmt.Errorf("assessment.AutoSubmitExpiredAttempts: list: %w", err)
	}

	count := 0
	for _, ref := range refs {
		att, needsEval, err := h.service.finalizeSubmit(ctx, ref.OrgID, ref.UserID, ref.ID, true)
		if err != nil {
			slog.Error("assessment.AutoSubmitExpiredAttempts: submit failed",
				"attempt", ref.ID, "error", err)
			continue
		}

		if needsEval {
			h.enqueueEval(ctx, att.ID)
		} else if att.Passed != nil && *att.Passed {
			if h.rewardsSvc != nil {
				att = h.awardAttemptXP(ctx, att)
			}
			h.completeEmbeddingModule(ctx, att)
		}
		count++
	}
	return count, nil
}
