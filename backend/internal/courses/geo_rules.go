package courses

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/nayanjaiswal1/kit/httputil"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/geo"
)

func (r *Repo) GetGeoRules(ctx context.Context, orgID, courseID string) (geo.Rules, error) {
	if err := r.ownsCourse(ctx, orgID, courseID); err != nil {
		return geo.Rules{}, err
	}
	rules, err := r.geoRulesFor(ctx, []string{courseID})
	if err != nil {
		return geo.Rules{}, err
	}
	out := rules[courseID]
	if out.Allowed == nil {
		out.Allowed = []string{}
	}
	if out.Blocked == nil {
		out.Blocked = []string{}
	}
	return out, nil
}

func (r *Repo) SetGeoRules(ctx context.Context, orgID, courseID string, rules geo.Rules) error {
	return r.tx(ctx, func(tx pgx.Tx) error {
		var one int
		err := tx.QueryRow(ctx, `SELECT 1 FROM courses WHERE id = $1 AND org_id = $2 FOR UPDATE`, courseID, orgID).Scan(&one)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("courses: lock course for geo rules: %w", err)
		}
		if _, err := tx.Exec(ctx, `DELETE FROM course_geo_rules WHERE course_id = $1`, courseID); err != nil {
			return fmt.Errorf("courses: clear geo rules: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO course_geo_rules (course_id, country_code, kind)
			 SELECT $1::uuid, code, 'allow' FROM unnest($2::text[]) AS code
			 UNION ALL
			 SELECT $1::uuid, code, 'block' FROM unnest($3::text[]) AS code`,
			courseID, rules.Allowed, rules.Blocked); err != nil {
			return fmt.Errorf("courses: insert geo rules: %w", err)
		}
		return nil
	})
}

func (r *Repo) geoRulesFor(ctx context.Context, courseIDs []string) (map[string]geo.Rules, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT course_id, country_code, kind FROM course_geo_rules
		 WHERE course_id = ANY($1::uuid[]) ORDER BY country_code`, courseIDs)
	if err != nil {
		return nil, fmt.Errorf("courses: load geo rules: %w", err)
	}
	defer rows.Close()
	out := map[string]geo.Rules{}
	for rows.Next() {
		var courseID, code, kind string
		if err := rows.Scan(&courseID, &code, &kind); err != nil {
			return nil, fmt.Errorf("courses: scan geo rule: %w", err)
		}
		rules := out[courseID]
		if kind == "allow" {
			rules.Allowed = append(rules.Allowed, code)
		} else {
			rules.Blocked = append(rules.Blocked, code)
		}
		out[courseID] = rules
	}
	return out, rows.Err()
}

func (r *Repo) enrolledIn(ctx context.Context, userID string, courseIDs []string) (map[string]bool, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT course_id FROM enrollments WHERE user_id = $1 AND course_id = ANY($2::uuid[])`, userID, courseIDs)
	if err != nil {
		return nil, fmt.Errorf("courses: load enrollments for geo check: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("courses: load enrollments for geo check: %w", err)
	}
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

func (s *Service) geoDenied(ctx context.Context, orgID, userID string, courseIDs []string) (map[string]error, error) {
	denied := map[string]error{}
	if len(courseIDs) == 0 {
		return denied, nil
	}
	rules, err := s.repo.geoRulesFor(ctx, courseIDs)
	if err != nil || len(rules) == 0 {
		return denied, err
	}
	staff, err := s.repo.IsOrgStaff(ctx, orgID, userID)
	if err != nil || staff {
		return denied, err
	}
	enrolled, err := s.repo.enrolledIn(ctx, userID, courseIDs)
	if err != nil {
		return nil, err
	}
	country := geo.Country(ctx)
	for id, r := range rules {
		if enrolled[id] {
			continue
		}
		if err := geo.Decide(r, country, s.cfg.GeoUnknownClosed); err != nil {
			denied[id] = err
		}
	}
	return denied, nil
}

func (s *Service) CheckGeo(ctx context.Context, orgID, userID, courseID string) error {
	denied, err := s.geoDenied(ctx, orgID, userID, []string{courseID})
	if err != nil {
		return fmt.Errorf("courses: geo check: %w", err)
	}
	return denied[courseID]
}

func (s *Service) EnrollInBundle(ctx context.Context, orgID, userID, bundleID string) (BundleEnrollResult, error) {
	ids, err := s.repo.bundleCourseIDs(ctx, orgID, bundleID)
	if err != nil {
		return BundleEnrollResult{}, err
	}
	denied, err := s.geoDenied(ctx, orgID, userID, ids)
	if err != nil {
		return BundleEnrollResult{}, fmt.Errorf("courses: bundle geo check: %w", err)
	}
	excluded := make([]string, 0, len(denied))
	for _, id := range ids {
		if denied[id] != nil {
			excluded = append(excluded, id)
		}
	}
	res, err := s.repo.EnrollInBundle(ctx, orgID, userID, bundleID, excluded)
	if err != nil {
		return BundleEnrollResult{}, err
	}
	res.GeoRestrictedCourseIDs = excluded
	return res, nil
}

func (r *Repo) bundleCourseIDs(ctx context.Context, orgID, bundleID string) ([]string, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT bi.course_id FROM course_bundle_items bi
		 JOIN course_bundles b ON b.id = bi.bundle_id AND b.org_id = $2
		 WHERE bi.bundle_id = $1 ORDER BY bi.position`, bundleID, orgID)
	if err != nil {
		return nil, fmt.Errorf("courses: bundle course ids: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("courses: bundle course ids: %w", err)
	}
	return ids, nil
}

func (h *Handler) GetGeoRules(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	courseID, ok := analyticsCourseID(w, r)
	if !ok {
		return
	}
	rules, err := h.repo.GetGeoRules(r.Context(), claims.OrgID, courseID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, rules)
}

func (h *Handler) PutGeoRules(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.RequireClaims(w, r)
	if !ok {
		return
	}
	courseID, ok := analyticsCourseID(w, r)
	if !ok {
		return
	}
	var req geo.Rules
	if !httputil.DecodeJSON(w, r, &req) {
		return
	}
	rules, err := geo.NormalizeRules(req)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.repo.SetGeoRules(r.Context(), claims.OrgID, courseID, rules); err != nil {
		writeDomainError(w, err)
		return
	}
	h.recordAudit(r, claims.OrgID, claims.UserID, "course.geo_rules_set", "course", courseID)
	httputil.WriteJSON(w, http.StatusOK, rules)
}
