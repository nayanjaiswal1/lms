package courses

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/nayanjaiswal1/kit/httputil"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/embedcache"
)

const (
	relatedLimit        = 6
	relatedCandidateCap = 300
	embedKindCourse     = "course"

	ReasonSimilar       = "similar"
	ReasonTakenTogether = "taken_together"
	ReasonSameTopics    = "same_topics"
	ReasonPopular       = "popular"
)

type RelatedCourse struct {
	ID          string  `json:"id"`
	Slug        string  `json:"slug"`
	Title       string  `json:"title"`
	Description *string `json:"description"`
	CoverURL    *string `json:"cover_url"`
	Difficulty  string  `json:"difficulty"`
	Score       float64 `json:"score"`
	Reason      string  `json:"reason"`
}

type relatedCandidate struct {
	RelatedCourse
	tags       []string
	coEnrolled int
	learners   int
}

type relatedSource struct {
	title       string
	description string
	tags        []string
}

func (s *Service) SetEmbeddings(cache *embedcache.Cache) { s.embeddings = cache }

func (s *Service) RelatedCourses(ctx context.Context, orgID, userID, courseID string) ([]RelatedCourse, error) {
	src, cands, err := s.repo.relatedCandidates(ctx, orgID, userID, courseID)
	if err != nil {
		return nil, err
	}
	if len(cands) == 0 {
		return []RelatedCourse{}, nil
	}
	return rankRelatedCourses(src, cands, s.courseSimilarity(ctx, courseID, src, cands)), nil
}

func (s *Service) courseSimilarity(ctx context.Context, courseID string, src relatedSource, cands []relatedCandidate) []float64 {
	items := make([]embedcache.Item, 0, len(cands)+1)
	items = append(items, embedcache.Item{Kind: embedKindCourse, ID: courseID, Text: courseEmbedText(src.title, src.description)})
	for _, c := range cands {
		desc := ""
		if c.Description != nil {
			desc = *c.Description
		}
		items = append(items, embedcache.Item{Kind: embedKindCourse, ID: c.ID, Text: courseEmbedText(c.Title, desc)})
	}
	vecs, err := s.embeddings.Vectors(ctx, items)
	if err != nil {
		if !errors.Is(err, embedcache.ErrUnavailable) {
			slog.WarnContext(ctx, "courses: related: embeddings unavailable, ranking by topics and enrolment", "error", err)
		}
		return nil
	}
	sims := make([]float64, len(cands))
	for i := range cands {
		sims[i] = max(0, embedcache.Cosine(vecs[0], vecs[i+1]))
	}
	return sims
}

func courseEmbedText(title, description string) string {
	return strings.TrimSpace(title + "\n" + description)
}

func rankRelatedCourses(src relatedSource, cands []relatedCandidate, sims []float64) []RelatedCourse {
	maxCo, maxLearners := 0, 0
	for _, c := range cands {
		maxCo, maxLearners = max(maxCo, c.coEnrolled), max(maxLearners, c.learners)
	}
	out := make([]RelatedCourse, len(cands))
	for i, c := range cands {
		parts := map[string]float64{
			ReasonTakenTogether: ratio(float64(c.coEnrolled), float64(maxCo)),
			ReasonSameTopics:    jaccard(src.tags, c.tags),
			ReasonPopular:       ratio(math.Log1p(float64(c.learners)), math.Log1p(float64(maxLearners))),
		}
		weights := map[string]float64{ReasonTakenTogether: 0.35, ReasonSameTopics: 0.45, ReasonPopular: 0.2}
		if sims != nil {
			parts[ReasonSimilar] = sims[i]
			weights = map[string]float64{ReasonSimilar: 0.5, ReasonTakenTogether: 0.3, ReasonSameTopics: 0.1, ReasonPopular: 0.1}
		}
		r := c.RelatedCourse
		best := 0.0
		for _, reason := range []string{ReasonSimilar, ReasonTakenTogether, ReasonSameTopics, ReasonPopular} {
			contrib := weights[reason] * parts[reason]
			r.Score += contrib
			if contrib > best {
				best, r.Reason = contrib, reason
			}
		}
		if r.Reason == "" {
			r.Reason = ReasonPopular
		}
		out[i] = r
	}
	sort.SliceStable(out, func(a, b int) bool {
		if out[a].Score != out[b].Score {
			return out[a].Score > out[b].Score
		}
		return out[a].Title < out[b].Title
	})
	return out[:min(len(out), relatedLimit)]
}

func ratio(v, of float64) float64 {
	if of <= 0 {
		return 0
	}
	return v / of
}

func jaccard(a, b []string) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	set := make(map[string]bool, len(a))
	for _, t := range a {
		set[strings.ToLower(t)] = true
	}
	inter, union := 0, len(set)
	seen := map[string]bool{}
	for _, t := range b {
		t = strings.ToLower(t)
		if seen[t] {
			continue
		}
		seen[t] = true
		if set[t] {
			inter++
		} else {
			union++
		}
	}
	return float64(inter) / float64(union)
}

func (r *Repo) relatedCandidates(ctx context.Context, orgID, userID, courseID string) (relatedSource, []relatedCandidate, error) {
	var src relatedSource
	var desc *string
	err := r.pool.QueryRow(ctx,
		`SELECT title, description, tags FROM courses WHERE id = $1 AND org_id = $2`, courseID, orgID,
	).Scan(&src.title, &desc, &src.tags)
	if errors.Is(err, pgx.ErrNoRows) {
		return src, nil, ErrNotFound
	}
	if err != nil {
		return src, nil, fmt.Errorf("courses: related source: %w", err)
	}
	if desc != nil {
		src.description = *desc
	}
	rows, err := r.pool.Query(ctx,
		`WITH src_learners AS (
		   SELECT user_id FROM enrollments WHERE course_id = $1 AND archived_at IS NULL AND user_id <> $3)
		 SELECT c.id, c.slug, c.title, c.description, c.cover_url, c.difficulty, c.tags,
		        (SELECT count(*) FROM enrollments e JOIN src_learners s ON s.user_id = e.user_id
		          WHERE e.course_id = c.id AND e.archived_at IS NULL)::int,
		        (SELECT count(*) FROM enrollments e WHERE e.course_id = c.id AND e.archived_at IS NULL)::int AS learners
		   FROM courses c
		  WHERE c.org_id = $2 AND c.status = 'published' AND c.id <> $1
		    AND NOT EXISTS (SELECT 1 FROM enrollments e WHERE e.course_id = c.id AND e.user_id = $3)
		  ORDER BY learners DESC, c.id
		  LIMIT $4`,
		courseID, orgID, userID, relatedCandidateCap)
	if err != nil {
		return src, nil, fmt.Errorf("courses: related candidates: %w", err)
	}
	defer rows.Close()
	cands := []relatedCandidate{}
	for rows.Next() {
		var c relatedCandidate
		if err := rows.Scan(&c.ID, &c.Slug, &c.Title, &c.Description, &c.CoverURL, &c.Difficulty, &c.tags, &c.coEnrolled, &c.learners); err != nil {
			return src, nil, fmt.Errorf("courses: related candidates: scan: %w", err)
		}
		cands = append(cands, c)
	}
	if err := rows.Err(); err != nil {
		return src, nil, fmt.Errorf("courses: related candidates: %w", err)
	}
	return src, cands, nil
}

func (h *Handler) RelatedCourses(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	courseID := httputil.URLParam(r, "courseID")
	if uuid.Validate(courseID) != nil {
		writeDomainError(w, ErrNotFound)
		return
	}
	related, err := h.service.RelatedCourses(r.Context(), claims.OrgID, claims.UserID, courseID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"courses": related})
}
