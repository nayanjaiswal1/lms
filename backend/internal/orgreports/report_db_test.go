package orgreports

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/mindforge/backend/internal/testdb"
	"github.com/mindforge/backend/internal/testdomain"
)

type fixture struct {
	svc                 *Service
	org, otherOrg       string
	l1, l2              string
	group, otherGroup   string
	course, otherCourse string
}

func seed(t *testing.T) (*fixture, context.Context) {
	t.Helper()
	pool := testdb.New(t)
	ctx := context.Background()
	f := &fixture{svc: NewService(pool)}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	id := func(dst *string, q string, args ...any) { must(pool.QueryRow(ctx, q, args...).Scan(dst)) }
	exec := func(q string, args ...any) { _, err := pool.Exec(ctx, q, args...); must(err) }

	id(&f.org, `INSERT INTO organizations (slug, name) VALUES ('rep-a', 'A') RETURNING id`)
	id(&f.otherOrg, `INSERT INTO organizations (slug, name) VALUES ('rep-b', 'B') RETURNING id`)
	user := func(name, role, status, org string) string {
		var u string
		id(&u, `INSERT INTO users (email, name) VALUES ($1, $2) RETURNING id`, strings.ToLower(strings.ReplaceAll(name, " ", ""))+"@"+testdomain.Domain, name)
		exec(`INSERT INTO org_members (org_id, user_id, role, status) VALUES ($1, $2, $3, $4)`, org, u, role, status)
		return u
	}
	f.l1 = user("Alice", "learner", "active", f.org)
	f.l2 = user("=SUM(1)", "learner", "active", f.org)
	admin := user("Admin", "admin", "active", f.org)
	user("Gone", "learner", "suspended", f.org)
	foreign := user("Foreign", "learner", "active", f.otherOrg)

	id(&f.course, `INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Go Course', 'go-course') RETURNING id`, f.org, admin)
	id(&f.otherCourse, `INSERT INTO courses (org_id, creator_id, title, slug) VALUES ($1, $2, 'Other Course', 'other-course') RETURNING id`, f.otherOrg, foreign)
	var section string
	id(&section, `INSERT INTO course_sections (course_id, title, position) VALUES ($1, 'S', 0) RETURNING id`, f.course)
	var m1, m2 string
	id(&m1, `INSERT INTO course_modules (course_id, section_id, title, type, position) VALUES ($1, $2, 'one', 'notes', 0) RETURNING id`, f.course, section)
	id(&m2, `INSERT INTO course_modules (course_id, section_id, title, type, position) VALUES ($1, $2, 'two', 'notes', 1) RETURNING id`, f.course, section)
	exec(`INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2)`, f.l1, f.course)
	exec(`INSERT INTO module_progress (user_id, module_id, course_id, status, completed_at) VALUES ($1, $2, $3, 'completed', now())`, f.l1, m1, f.course)

	exec(`INSERT INTO enrollments (user_id, course_id) VALUES ($1, $2)`, foreign, f.otherCourse)

	var quiz string
	id(&quiz, `INSERT INTO assessments (org_id, title, slug, type, status, pass_percentage, max_attempts, created_by)
		VALUES ($1, 'Loose quiz', 'loose-quiz', 'mcq', 'published', 50, 3, $2) RETURNING id`, f.org, admin)
	exec(`INSERT INTO assessment_attempts (assessment_id, user_id, org_id, attempt_number, status, started_at, submitted_at, percentage, created_at)
		VALUES ($1, $2, $3, 1, 'evaluated', now() - interval '60 days', now() - interval '60 days', 100, now() - interval '60 days')`, quiz, f.l2, f.org)

	id(&f.group, `INSERT INTO groups (org_id, name, slug, created_by) VALUES ($1, 'Cohort', 'cohort', $2) RETURNING id`, f.org, admin)
	id(&f.otherGroup, `INSERT INTO groups (org_id, name, slug, created_by) VALUES ($1, 'Theirs', 'theirs', $2) RETURNING id`, f.otherOrg, foreign)
	exec(`INSERT INTO group_members (group_id, user_id) VALUES ($1, $2)`, f.group, f.l1)
	return f, ctx
}

func ids(rows []Row) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = r.UserID
	}
	return out
}

func TestLearners_ScopeFiltersAndPaging(t *testing.T) {
	f, ctx := seed(t)
	const p = 50

	all, err := f.svc.Learners(ctx, f.org, Filter{}, "", p)
	if err != nil {
		t.Fatal(err)
	}
	if len(all.Items) != 2 {
		t.Fatalf("want the 2 active learners of this org only, got %v", ids(all.Items))
	}
	var alice Row
	for _, r := range all.Items {
		if r.UserID == f.l1 {
			alice = r
		}
	}
	if alice.EnrolledCourses != 1 || alice.PercentComplete != 50 || len(alice.Groups) != 1 || alice.Groups[0] != "Cohort" {
		t.Fatalf("progress row wrong: %+v", alice)
	}
	for _, r := range all.Items {
		if r.UserID == f.l2 && r.BestScorePercent != nil {
			t.Fatalf("a learner with no courses must have no best score, got %v", *r.BestScorePercent)
		}
	}

	if got, _ := f.svc.Learners(ctx, f.org, Filter{GroupID: f.group}, "", p); len(got.Items) != 1 || got.Items[0].UserID != f.l1 {
		t.Fatalf("group filter: %v", ids(got.Items))
	}
	if got, _ := f.svc.Learners(ctx, f.org, Filter{CourseID: f.course}, "", p); len(got.Items) != 1 || got.Items[0].UserID != f.l1 {
		t.Fatalf("course filter: %v", ids(got.Items))
	}
	for name, flt := range map[string]Filter{"group": {GroupID: f.otherGroup}, "course": {CourseID: f.otherCourse}} {
		if _, err := f.svc.Learners(ctx, f.org, flt, "", p); !errors.Is(err, ErrNotFound) {
			t.Fatalf("another org's %s must be not found, got %v", name, err)
		}
	}

	today := time.Now().UTC().Truncate(24 * time.Hour)
	if got, _ := f.svc.Learners(ctx, f.org, Filter{From: &today, To: &today}, "", p); len(got.Items) != 1 || got.Items[0].UserID != f.l1 {
		t.Fatalf("range with activity: %v", ids(got.Items))
	}
	past := today.AddDate(0, 0, -30)
	if got, _ := f.svc.Learners(ctx, f.org, Filter{From: &past, To: &past}, "", p); len(got.Items) != 0 {
		t.Fatalf("range without activity: %v", ids(got.Items))
	}
	if _, err := f.svc.pool.Exec(ctx, `UPDATE users SET last_active_at = $2 WHERE id = $1`, f.l2, past.Add(3*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got, _ := f.svc.Learners(ctx, f.org, Filter{From: &past, To: &past}, "", p); len(got.Items) != 1 || got.Items[0].UserID != f.l2 {
		t.Fatalf("a learner whose last activity falls in the range must be listed: %v", ids(got.Items))
	}
	if _, err := f.svc.Learners(ctx, f.org, Filter{From: &today, To: &past}, "", p); !errors.Is(err, ErrBadFilter) {
		t.Fatalf("inverted range: %v", err)
	}

	var seen []string
	cursor := ""
	for pages := 0; pages < 5; pages++ {
		page, err := f.svc.Learners(ctx, f.org, Filter{}, cursor, 1)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range page.Items {
			seen = append(seen, r.Name)
		}
		if page.NextCursor == "" {
			break
		}
		cursor = page.NextCursor
	}
	want := []string{all.Items[0].Name, all.Items[1].Name}
	if !slices.Equal(seen, want) {
		t.Fatalf("paging by name saw %v, want %v", seen, want)
	}
}

func TestExportCSV_RowsAndFormulaGuard(t *testing.T) {
	f, ctx := seed(t)
	var buf bytes.Buffer
	if err := f.svc.ExportCSV(ctx, f.org, Filter{}, &buf); err != nil {
		t.Fatal(err)
	}
	recs, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 3 {
		t.Fatalf("want header + 2 learners, got %d records", len(recs))
	}
	var guarded bool
	for _, r := range recs[1:] {
		if r[0] == "'=SUM(1)" {
			guarded = true
		}
	}
	if !guarded {
		t.Fatalf("a name starting with = must be apostrophe-prefixed: %v", recs)
	}
	if err := f.svc.ExportCSV(ctx, f.org, Filter{CourseID: f.otherCourse}, &bytes.Buffer{}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another org's course must be not found, got %v", err)
	}
}

func TestFunnel_CountsAndScope(t *testing.T) {
	f, ctx := seed(t)
	got, err := f.svc.Funnel(ctx, f.org, f.course)
	if err != nil {
		t.Fatal(err)
	}
	if got.Enrolled != 1 || got.Started != 1 || got.Completed != 0 {
		t.Fatalf("funnel counts: %+v", got)
	}
	if len(got.Modules) != 2 || got.Modules[0].Completed != 1 || got.Modules[1].Completed != 0 {
		t.Fatalf("module counts: %+v", got.Modules)
	}
	if _, err := f.svc.Funnel(ctx, f.org, f.otherCourse); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another org's course: %v", err)
	}
}

func TestEngagement_ActivityCohortsAndNetRevenue(t *testing.T) {
	f, ctx := seed(t)
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := f.svc.pool.Exec(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	end := time.Date(2026, 3, 20, 12, 0, 0, 0, time.UTC)
	for _, a := range []struct{ user, day string }{
		{f.l1, "2026-01-30"}, {f.l1, "2026-03-19"}, {f.l2, "2026-01-30"}, {f.l2, "2026-02-10"},
	} {
		exec(`INSERT INTO user_active_days (org_id, user_id, day) VALUES ($1, $2, $3::date)`, f.org, a.user, a.day)
	}
	for ref, status := range map[string]string{"p1": "completed", "p2": "refunded", "p3": "pending"} {
		exec(`INSERT INTO purchases (org_id, user_id, course_id, amount_cents, currency, provider, provider_ref, status, purchased_at)
			VALUES ($1, $2, $3, 1000, 'INR', 'razorpay', $4, $5, '2026-03-20T10:00:00Z')`, f.org, f.l1, f.course, ref, status)
	}
	e, err := f.svc.Engagement(ctx, f.org, end, 30)
	if err != nil {
		t.Fatal(err)
	}
	if len(e.Days) != 30 || e.Days[28].ActiveLearners != 1 {
		t.Fatalf("days: %+v", e.Days)
	}
	if e.MonthlyActive != 1 || e.PreviousActive != 2 || e.Churned != 1 {
		t.Fatalf("active=%d previous=%d churned=%d, want 1/2/1", e.MonthlyActive, e.PreviousActive, e.Churned)
	}
	if len(e.Cohorts) != 1 || !slices.Equal(e.Cohorts[0].Retained, []int{2, 1, 1}) {
		t.Fatalf("cohorts: %+v", e.Cohorts)
	}
	if len(e.Revenue) != 1 || e.Revenue[0].GrossCents != 2000 || e.Revenue[0].NetCents != 1000 || e.Revenue[0].RefundsCount != 1 {
		t.Fatalf("revenue: %+v", e.Revenue)
	}
	other, err := f.svc.Engagement(ctx, f.otherOrg, end, 30)
	if err != nil || other.MonthlyActive != 0 || len(other.Revenue) != 0 {
		t.Fatalf("another org sees %+v, %v", other, err)
	}
}

func TestRevenue_PartialRefundsAndPayoutStatus(t *testing.T) {
	f, ctx := seed(t)
	id := func(q string, args ...any) (out string) {
		t.Helper()
		if err := f.svc.pool.QueryRow(ctx, q+" RETURNING id::text", args...).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	payout := func(status string) string {
		return id(`INSERT INTO payouts (org_id, user_id, source, amount_cents, currency, period_start, period_end, status)
			VALUES ($1, $2, 'instructor', 500, 'INR', now(), now(), $3)`, f.org, f.l2, status)
	}
	paid, processing := payout("paid"), payout("processing")
	purchase := func(ref string, payoutID any) string {
		buyer := id(`INSERT INTO users (email, name) VALUES ($1 || '@' || $2, $1)`, ref, testdomain.Domain)
		p := id(`INSERT INTO purchases (org_id, user_id, course_id, amount_cents, currency, provider, provider_ref, status, purchased_at)
			VALUES ($1, $2, $3, 1000, 'INR', 'razorpay', $4, 'completed', '2026-03-20T10:00:00Z')`, f.org, buyer, f.course, ref)
		for source, cents := range map[string]int{"instructor": 500, "affiliate": 100} {
			id(`INSERT INTO earnings (org_id, user_id, source, kind, purchase_id, course_id, base_cents, share_bp, amount_cents, currency, available_at, payout_id)
				VALUES ($1, $2, $3, 'sale', $4, $5, 1000, 5000, $6, 'INR', now(), $7)`, f.org, f.l2, source, p, f.course, cents, payoutID)
		}
		return p
	}
	refunded := purchase("s1", paid)
	purchase("s2", processing)
	purchase("s3", nil)
	invoice := id(`INSERT INTO invoices (org_id, purchase_id, kind, number, total_cents, tax_cents, currency, details)
		VALUES ($1, $2, 'invoice', 'I-1', 1000, 0, 'INR', '{}')`, f.org, refunded)
	note := id(`INSERT INTO invoices (org_id, purchase_id, invoice_id, kind, number, total_cents, tax_cents, currency, details)
		VALUES ($1, $2, $3, 'credit_note', 'C-1', 400, 0, 'INR', '{}')`, f.org, refunded, invoice)
	id(`INSERT INTO earnings (org_id, user_id, source, kind, purchase_id, credit_note_id, course_id, base_cents, share_bp, amount_cents, currency, available_at)
		VALUES ($1, $2, 'instructor', 'refund', $3, $4, $5, -400, 5000, -200, 'INR', now())`, f.org, f.l2, refunded, note, f.course)

	day := time.Date(2026, 3, 20, 0, 0, 0, 0, time.UTC)
	rows, err := f.svc.Revenue(ctx, f.org, day, day)
	if err != nil || len(rows) != 1 {
		t.Fatalf("rows %+v, %v", rows, err)
	}
	r := rows[0]
	if r.Sales != 3 || r.GrossCents != 3000 || r.RefundCents != 400 || r.NetCents != 2600 || r.RefundsCount != 1 {
		t.Fatalf("a partial refund must reduce net: %+v", r)
	}
	if r.ShareCents != 1300 || r.PaidCents != 500 || r.PayingCents != 500 || r.UnpaidCents != 300 {
		t.Fatalf("payout split wrong: %+v", r)
	}
}

func TestInstructorRevenue_OnlyOwnAmounts(t *testing.T) {
	f, ctx := seed(t)
	sale := func(ref, org, course string, shares map[string]int) {
		t.Helper()
		var purchase string
		if err := f.svc.pool.QueryRow(ctx, `WITH buyer AS (INSERT INTO users (email, name) VALUES ($1 || '@' || $2, $1) RETURNING id)
			INSERT INTO purchases (org_id, user_id, course_id, amount_cents, currency, provider, provider_ref, status, purchased_at)
			SELECT $3, id, $4, 1000, 'INR', 'razorpay', $1, 'completed', '2026-03-20T10:00:00Z' FROM buyer RETURNING id::text`,
			ref, testdomain.Domain, org, course).Scan(&purchase); err != nil {
			t.Fatal(err)
		}
		for user, cents := range shares {
			if _, err := f.svc.pool.Exec(ctx, `INSERT INTO earnings (org_id, user_id, source, kind, purchase_id, course_id, base_cents, share_bp, amount_cents, currency, available_at)
				VALUES ($1, $2, 'instructor', 'sale', $3, $4, 1000, 1000, $5, 'INR', now())`, org, user, purchase, course, cents); err != nil {
				t.Fatal(err)
			}
		}
	}
	sale("both", f.org, f.course, map[string]int{f.l1: 300, f.l2: 200})
	sale("theirs", f.org, f.course, map[string]int{f.l2: 500})
	sale("elsewhere", f.otherOrg, f.otherCourse, map[string]int{f.l1: 700})

	day := time.Date(2026, 3, 20, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name, org, user string
		sales           int
		gross, share    int64
	}{
		{"shared sale shows only the caller's share", f.org, f.l1, 1, 1000, 300},
		{"co-instructor sees both their sales", f.org, f.l2, 2, 2000, 700},
		{"each org is separate", f.otherOrg, f.l1, 1, 1000, 700},
	} {
		rows, err := f.svc.InstructorRevenue(ctx, tc.org, tc.user, day, day)
		if err != nil || len(rows) != 1 {
			t.Fatalf("%s: %+v, %v", tc.name, rows, err)
		}
		if r := rows[0]; r.Sales != tc.sales || r.GrossCents != tc.gross || r.ShareCents != tc.share || r.UnpaidCents != tc.share {
			t.Errorf("%s: %+v", tc.name, r)
		}
	}
	if rows, err := f.svc.InstructorRevenue(ctx, f.otherOrg, f.l2, day, day); err != nil || rows == nil || len(rows) != 0 {
		t.Fatalf("someone who earns nothing must get an empty list: %+v, %v", rows, err)
	}
}
