package orgreports

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/billing"
	"github.com/nayanjaiswal1/kit/httputil"
)

const (
	MinTrendDays     = 7
	MaxTrendDays     = 365
	DefaultTrendDays = 30
	cohortMonths     = 6
	revenueRowsMax   = 500
)

type DayStat struct {
	Day              time.Time `json:"day"`
	ActiveLearners   int       `json:"active_learners"`
	LessonsCompleted int64     `json:"lessons_completed"`
	QuizzesSubmitted int64     `json:"quizzes_submitted"`
}

type Cohort struct {
	Month    time.Time `json:"month"`
	Learners int       `json:"learners"`
	Retained []int     `json:"retained"`
}

type CourseRevenue struct {
	CourseID     string `json:"course_id"`
	Course       string `json:"course"`
	Instructor   string `json:"instructor"`
	Currency     string `json:"currency"`
	Sales        int    `json:"sales"`
	GrossCents   int64  `json:"gross_cents"`
	RefundCents  int64  `json:"refund_cents"`
	NetCents     int64  `json:"net_cents"`
	RefundsCount int    `json:"refunds"`
	ShareCents   int64  `json:"share_cents"`
	PaidCents    int64  `json:"paid_cents"`
	PayingCents  int64  `json:"paying_cents"`
	UnpaidCents  int64  `json:"unpaid_cents"`
}

type Engagement struct {
	Days           []DayStat       `json:"days"`
	MonthlyActive  int             `json:"monthly_active"`
	PreviousActive int             `json:"previous_active"`
	Churned        int             `json:"churned"`
	Cohorts        []Cohort        `json:"cohorts"`
	Revenue        []CourseRevenue `json:"revenue"`
}

func (e Engagement) DailyAverage() float64 {
	if len(e.Days) == 0 {
		return 0
	}
	sum := 0
	for _, d := range e.Days {
		sum += d.ActiveLearners
	}
	return float64(sum) / float64(len(e.Days))
}

func (s *Service) Engagement(ctx context.Context, orgID string, end time.Time, days int) (Engagement, error) {
	last := end.UTC().Truncate(24 * time.Hour)
	from := last.AddDate(0, 0, 1-days)
	var e Engagement

	rows, err := s.pool.Query(ctx, `
		SELECT d::date,
		       (SELECT count(*) FROM user_active_days a WHERE a.org_id = $1 AND a.day = d::date),
		       COALESCE((SELECT sum(count) FROM product_events_daily p WHERE p.org_id = $1 AND p.day = d::date AND p.event = 'lesson.completed'), 0)::bigint,
		       COALESCE((SELECT sum(count) FROM product_events_daily p WHERE p.org_id = $1 AND p.day = d::date AND p.event = 'quiz.submitted'), 0)::bigint
		FROM generate_series($2::date, $3::date, interval '1 day') d ORDER BY d`, orgID, from, last)
	if err != nil {
		return Engagement{}, fmt.Errorf("orgreports: daily activity: %w", err)
	}
	e.Days, err = pgx.CollectRows(rows, pgx.RowToStructByPos[DayStat])
	if err != nil {
		return Engagement{}, fmt.Errorf("orgreports: daily activity rows: %w", err)
	}

	if err := s.pool.QueryRow(ctx, `
		WITH cur AS (SELECT DISTINCT user_id FROM user_active_days WHERE org_id = $1 AND day > $2::date - 30 AND day <= $2::date),
		     prev AS (SELECT DISTINCT user_id FROM user_active_days WHERE org_id = $1 AND day > $2::date - 60 AND day <= $2::date - 30)
		SELECT (SELECT count(*) FROM cur), (SELECT count(*) FROM prev),
		       (SELECT count(*) FROM prev WHERE user_id NOT IN (SELECT user_id FROM cur))`, orgID, last,
	).Scan(&e.MonthlyActive, &e.PreviousActive, &e.Churned); err != nil {
		return Engagement{}, fmt.Errorf("orgreports: monthly activity: %w", err)
	}

	if e.Cohorts, err = s.cohorts(ctx, orgID, last); err != nil {
		return Engagement{}, err
	}
	if e.Revenue, err = s.Revenue(ctx, orgID, from, last); err != nil {
		return Engagement{}, err
	}
	return e, nil
}

func (s *Service) cohorts(ctx context.Context, orgID string, last time.Time) ([]Cohort, error) {
	rows, err := s.pool.Query(ctx, `
		WITH active AS (
			SELECT DISTINCT user_id, date_trunc('month', day)::date AS month FROM user_active_days WHERE org_id = $1 AND day <= $2::date
		), joined AS (
			SELECT user_id, min(month) AS cohort FROM active GROUP BY user_id
		)
		SELECT j.cohort,
		       ((extract(year FROM a.month) - extract(year FROM j.cohort)) * 12
		         + extract(month FROM a.month) - extract(month FROM j.cohort))::int,
		       count(*)::int
		FROM joined j JOIN active a USING (user_id)
		WHERE j.cohort > date_trunc('month', $2::date) - make_interval(months => $3)
		GROUP BY 1, 2 ORDER BY 1, 2`, orgID, last, cohortMonths)
	if err != nil {
		return nil, fmt.Errorf("orgreports: cohorts: %w", err)
	}
	defer rows.Close()
	out := []Cohort{}
	for rows.Next() {
		var month time.Time
		var offset, n int
		if err := rows.Scan(&month, &offset, &n); err != nil {
			return nil, fmt.Errorf("orgreports: cohort row: %w", err)
		}
		if offset == 0 {
			elapsed := (last.Year()-month.Year())*12 + int(last.Month()-month.Month())
			out = append(out, Cohort{Month: month, Learners: n, Retained: make([]int, elapsed+1)})
		}
		out[len(out)-1].Retained[offset] = n
	}
	return out, rows.Err()
}

func (s *Service) Revenue(ctx context.Context, orgID string, from, to time.Time) ([]CourseRevenue, error) {
	return s.revenue(ctx, orgID, nil, from, to)
}

func (s *Service) InstructorRevenue(ctx context.Context, orgID, userID string, from, to time.Time) ([]CourseRevenue, error) {
	return s.revenue(ctx, orgID, &userID, from, to)
}

func (s *Service) revenue(ctx context.Context, orgID string, instructor *string, from, to time.Time) ([]CourseRevenue, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT c.id::text, c.title, COALESCE(u.name, ''), p.currency,
		       count(*)::int, sum(p.amount_cents - p.tax_cents)::bigint,
		       sum(r.cents)::bigint, sum(p.amount_cents - p.tax_cents - r.cents)::bigint,
		       count(*) FILTER (WHERE r.cents > 0)::int,
		       sum(e.share)::bigint, sum(e.paid)::bigint, sum(e.paying)::bigint, sum(e.share - e.paid - e.paying)::bigint
		FROM purchases p JOIN courses c ON c.id = p.course_id LEFT JOIN users u ON u.id = c.creator_id
		CROSS JOIN LATERAL (SELECT `+billing.RefundedCentsSQL+` AS cents) r
		CROSS JOIN LATERAL (
			SELECT COALESCE(sum(e.amount_cents), 0) AS share,
			       COALESCE(sum(e.amount_cents) FILTER (WHERE po.status = 'paid'), 0) AS paid,
			       COALESCE(sum(e.amount_cents) FILTER (WHERE po.status = 'processing'), 0) AS paying
			FROM earnings e LEFT JOIN payouts po ON po.id = e.payout_id
			WHERE e.purchase_id = p.id AND e.source = 'instructor'
			  AND ($5::uuid IS NULL OR e.user_id = $5::uuid)) e
		WHERE p.org_id = $1 AND p.status IN ('completed', 'refunding', 'refunded') AND p.provider <> 'stub'
		  AND p.purchased_at >= $2::date AND p.purchased_at < $3::date + 1
		  AND ($5::uuid IS NULL OR p.id IN (SELECT purchase_id FROM earnings WHERE org_id = $1 AND user_id = $5::uuid AND source = 'instructor'))
		GROUP BY c.id, u.name, p.currency
		ORDER BY 8 DESC, c.title LIMIT $4`, orgID, from, to, revenueRowsMax, instructor)
	if err != nil {
		return nil, fmt.Errorf("orgreports: revenue: %w", err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowToStructByPos[CourseRevenue])
	if err != nil {
		return nil, fmt.Errorf("orgreports: revenue rows: %w", err)
	}
	return out, nil
}

func cents(v int64) string {
	return strconv.FormatFloat(float64(v)/100, 'f', 2, 64)
}

func WriteRevenueCSV(w io.Writer, rows []CourseRevenue) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"Course", "Instructor", "Currency", "Sales", "Gross", "Refunds", "Refunded amount", "Net", "Instructor share", "Paid out", "Payout in progress", "Not paid yet"}); err != nil {
		return fmt.Errorf("orgreports: revenue csv: %w", err)
	}
	for _, r := range rows {
		if err := cw.Write([]string{
			httputil.CSVCell(r.Course), httputil.CSVCell(r.Instructor), r.Currency, strconv.Itoa(r.Sales),
			cents(r.GrossCents), strconv.Itoa(r.RefundsCount), cents(r.RefundCents), cents(r.NetCents),
			cents(r.ShareCents), cents(r.PaidCents), cents(r.PayingCents), cents(r.UnpaidCents),
		}); err != nil {
			return fmt.Errorf("orgreports: revenue csv: %w", err)
		}
	}
	cw.Flush()
	return cw.Error()
}

func RenderMonthly(org string, month time.Time, e Engagement, url string) string {
	var lessons, quizzes int64
	for _, d := range e.Days {
		lessons += d.LessonsCompleted
		quizzes += d.QuizzesSubmitted
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s in %s.\n\n", org, month.Format("January 2006"))
	fmt.Fprintf(&b, "- Active learners: %d (%d the month before)\n", e.MonthlyActive, e.PreviousActive)
	fmt.Fprintf(&b, "- Learners who stopped: %d\n", e.Churned)
	fmt.Fprintf(&b, "- Average active learners a day: %.1f\n", e.DailyAverage())
	fmt.Fprintf(&b, "- Lessons completed: %d\n- Quizzes submitted: %d\n", lessons, quizzes)
	for i, r := range e.Revenue {
		if i == 0 {
			b.WriteString("\nRevenue after refunds:\n")
		}
		if i == 10 {
			break
		}
		fmt.Fprintf(&b, "- %s: %s %s (%d sales)\n", r.Course, r.Currency, cents(r.NetCents), r.Sales)
	}
	fmt.Fprintf(&b, "\nSee the full report: %s\n", url)
	return b.String()
}
