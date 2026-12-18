package courses

import (
	"encoding/csv"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/mindforge/backend/internal/auth"
	"github.com/nayanjaiswal1/kit/httputil"
)

var courseAnalyticsCSVHeader = []string{
	"Course", "Status", "Enrolled", "Completed", "Avg progress %", "Active 7d",
	"Gross (cents)", "Refunded (cents)", "Net (cents)", "Currency",
}

func (h *Handler) ExportCourseAnalytics(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	var creatorID *string
	if httputil.QueryStr(r, "mine") == "true" {
		creatorID = &claims.UserID
	}
	rows := [][]string{}
	for offset := 0; ; offset += maxAnalyticsLimit {
		page, total, err := h.repo.CourseSummaries(r.Context(), claims.OrgID, creatorID, maxAnalyticsLimit, offset)
		if err != nil {
			writeDomainError(w, err)
			return
		}
		for _, c := range page {
			rows = append(rows, []string{
				httputil.CSVCell(c.Title), c.Status, strconv.Itoa(c.Enrolled), strconv.Itoa(c.Completed),
				strconv.FormatFloat(c.AvgProgressPct, 'f', 1, 64), strconv.Itoa(c.ActiveLast7d),
				strconv.FormatInt(c.GrossCents, 10), strconv.FormatInt(c.RefundedCents, 10),
				strconv.FormatInt(c.NetCents, 10), c.Currency,
			})
		}
		if len(page) == 0 || offset+len(page) >= total {
			break
		}
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="course-analytics-%s.csv"`, time.Now().UTC().Format(time.DateOnly)))
	cw := csv.NewWriter(w)
	if err := cw.Write(courseAnalyticsCSVHeader); err == nil {
		err = cw.WriteAll(rows)
		if err != nil {
			slog.ErrorContext(r.Context(), "courses: analytics csv export failed", "org_id", claims.OrgID, "error", err)
		}
	}
	cw.Flush()
}
