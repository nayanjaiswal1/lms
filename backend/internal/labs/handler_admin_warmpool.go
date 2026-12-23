package labs

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/nayanjaiswal1/kit/httputil"
)

type warmPoolMatrixRow struct {
	WarmPoolImage
	WarmupEstimateSeconds float64         `json:"warmup_estimate_seconds"`
	WarmupSource          string          `json:"warmup_source"`
	Mode                  string          `json:"mode"`
	Target                int             `json:"target"`
	Reason                string          `json:"reason"`
	DecidedAt             *time.Time      `json:"decided_at"`
	Inputs                json.RawMessage `json:"inputs"`
}

func (h *Handler) HandleListWarmPools(w http.ResponseWriter, r *http.Request) {
	images, err := h.repo.ListWarmPoolImages(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}
	decisions, err := h.repo.LatestWarmPoolDecisions(r.Context())
	if err != nil {
		writeDomainError(w, err)
		return
	}

	rows := make([]warmPoolMatrixRow, 0, len(images))
	for _, img := range images {
		row := warmPoolMatrixRow{
			WarmPoolImage: img,
			Mode:          WarmPoolModeAuto,
			Inputs:        json.RawMessage("{}"),
		}
		row.WarmupEstimateSeconds, row.WarmupSource = warmupEstimate(img)
		if d, ok := decisions[img.Image]; ok {
			row.Mode = d.Mode
			row.Target = d.Target
			row.Reason = d.Reason
			decidedAt := d.DecidedAt
			row.DecidedAt = &decidedAt
			row.Inputs = json.RawMessage(d.Inputs)
		}
		rows = append(rows, row)
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"images": rows})
}
