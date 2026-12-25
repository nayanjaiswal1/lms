package cohort

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type pair struct{ Submission, Author, Reviewer string }

type authored struct {
	ID     string `db:"id"`
	UserID string `db:"user_id"`
}

func allocate(subs []authored, existing []pair, want int) (added []pair, short int) {
	load := map[string]int{}
	taken := map[string]map[string]bool{}
	for _, p := range existing {
		load[p.Reviewer]++
		if taken[p.Submission] == nil {
			taken[p.Submission] = map[string]bool{}
		}
		taken[p.Submission][p.Reviewer] = true
	}
	n := len(subs)
	for i, sub := range subs {
		order := make([]string, 0, n)
		for j := 1; j < n; j++ {
			if r := subs[(i+j)%n].UserID; r != sub.UserID && !taken[sub.ID][r] {
				order = append(order, r)
			}
		}
		slices.SortStableFunc(order, func(a, b string) int { return cmp.Compare(load[a], load[b]) })
		need := want - len(taken[sub.ID])
		if need <= 0 {
			continue
		}
		if len(order) < need {
			short++
			need = len(order)
		}
		for _, r := range order[:need] {
			load[r]++
			added = append(added, pair{sub.ID, sub.UserID, r})
		}
	}
	return added, short
}

type AllocationResult struct {
	Added int `json:"added"`
	Short int `json:"short"`
}

func (s *Service) AllocateReviews(ctx context.Context, groupID, homeworkID string) (AllocationResult, error) {
	var out AllocationResult
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		type row struct {
			OrgID    string    `db:"org_id"`
			Title    string    `db:"title"`
			Required bool      `db:"required"`
			Want     int       `db:"want"`
			DueAt    time.Time `db:"due_at"`
		}
		found, err := list[row](ctx, tx, "homework for reviews",
			`SELECT org_id::text, title, peer_review_required AS required, min_peer_reviews AS want, due_at FROM homework
			 WHERE id = $1 AND group_id = $2 FOR UPDATE`, homeworkID, groupID)
		if err != nil {
			return err
		}
		if len(found) == 0 {
			return ErrNotFound
		}
		hw := found[0]
		if !hw.Required {
			return ErrNoPeerReview
		}
		if s.now().Before(hw.DueAt) {
			return ErrStillOpen
		}
		subs, err := list[authored](ctx, tx, "submissions for reviews",
			`SELECT s.id::text, s.user_id::text FROM homework_submissions s
			 JOIN group_members gm ON gm.group_id = $2 AND gm.user_id = s.user_id
			 WHERE s.homework_id = $1 ORDER BY s.submitted_at, s.id`, homeworkID, groupID)
		if err != nil {
			return err
		}
		existing, err := list[pair](ctx, tx, "existing reviews",
			`SELECT p.submission_id::text AS submission, p.author_id::text AS author, p.reviewer_id::text AS reviewer FROM peer_reviews p
			 JOIN homework_submissions s ON s.id = p.submission_id WHERE s.homework_id = $1`, homeworkID)
		if err != nil {
			return err
		}
		added, short := allocate(subs, existing, hw.Want)
		out = AllocationResult{Added: len(added), Short: short}
		reviewers := []string{}
		for _, p := range added {
			if _, err := tx.Exec(ctx, `INSERT INTO peer_reviews (submission_id, author_id, reviewer_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
				p.Submission, p.Author, p.Reviewer); err != nil {
				return fmt.Errorf("cohort: add review: %w", err)
			}
			if !slices.Contains(reviewers, p.Reviewer) {
				reviewers = append(reviewers, p.Reviewer)
			}
		}
		if _, err := tx.Exec(ctx, `UPDATE homework SET peer_allocated_at = now() WHERE id = $1`, homeworkID); err != nil {
			return fmt.Errorf("cohort: mark allocated: %w", err)
		}
		return s.notify(ctx, tx, hw.OrgID, "assignment_peer_review", "Review your classmates' work: "+hw.Title,
			"You have work to review.", homeworkLink(groupID, homeworkID), "peer:"+homeworkID, false, reviewers...)
	})
	return out, err
}

type ReviewTask struct {
	ID         string     `json:"id" db:"id"`
	Body       string     `json:"body" db:"body"`
	LinkURL    *string    `json:"link_url" db:"link_url"`
	Rating     *int       `json:"rating" db:"rating"`
	Feedback   *string    `json:"feedback" db:"feedback"`
	ReviewedAt *time.Time `json:"reviewed_at" db:"reviewed_at"`
}

func (s *Service) toReview(ctx context.Context, homeworkID, userID string) ([]ReviewTask, error) {
	return list[ReviewTask](ctx, s.pool, "reviews to do",
		`SELECT p.id::text, s.body, s.link_url, p.rating, p.feedback, p.reviewed_at FROM peer_reviews p
		 JOIN homework_submissions s ON s.id = p.submission_id
		 WHERE s.homework_id = $1 AND p.reviewer_id = $2 ORDER BY p.created_at, p.id`, homeworkID, userID)
}

type ReceivedReview struct {
	ID        string  `json:"id" db:"id"`
	Rating    int     `json:"rating" db:"rating"`
	Feedback  *string `json:"feedback" db:"feedback"`
	IsHelpful *bool   `json:"is_helpful" db:"is_helpful"`
}

func (s *Service) received(ctx context.Context, homeworkID, userID string) ([]ReceivedReview, error) {
	return list[ReceivedReview](ctx, s.pool, "reviews received",
		`SELECT p.id::text, p.rating, p.feedback, p.is_helpful FROM peer_reviews p JOIN homework_submissions s ON s.id = p.submission_id
		 WHERE s.homework_id = $1 AND p.author_id = $2 AND p.rating IS NOT NULL ORDER BY p.reviewed_at, p.id`, homeworkID, userID)
}

const reviewScope = ` FROM homework_submissions s JOIN homework h ON h.id = s.homework_id
	WHERE s.id = p.submission_id AND h.id = $1 AND h.group_id = $2 AND p.id = $3`

func (s *Service) Review(ctx context.Context, groupID, homeworkID, reviewID, userID string, rating int, feedback string) error {
	f := FieldError{}
	if rating < 1 || rating > 5 {
		f["rating"] = "Choose 1 to 5."
	}
	if feedback = strings.TrimSpace(feedback); feedback == "" || len(feedback) > 5000 {
		f["feedback"] = "Write 1 to 5000 characters."
	}
	if len(f) > 0 {
		return f
	}
	_, err := one[string](ctx, s.pool, "save review",
		`UPDATE peer_reviews p SET rating = $5, feedback = $6, reviewed_at = now()`+reviewScope+` AND p.reviewer_id = $4 AND p.author_id <> $4 RETURNING p.id::text`,
		homeworkID, groupID, reviewID, userID, rating, feedback)
	return err
}

func (s *Service) MarkHelpful(ctx context.Context, groupID, homeworkID, reviewID, userID string, helpful bool) error {
	_, err := one[string](ctx, s.pool, "mark helpful",
		`UPDATE peer_reviews p SET is_helpful = $5`+reviewScope+` AND p.author_id = $4 AND p.rating IS NOT NULL RETURNING p.id::text`,
		homeworkID, groupID, reviewID, userID, helpful)
	return err
}
