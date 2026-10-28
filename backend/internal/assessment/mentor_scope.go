package assessment

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/httputil"
)

// PermManageBatches is the course / offline-test authoring code on a group.
// Mentor scoping itself is lifted by groups.manage (groups.Service.MentoredIDs).
const PermManageBatches = "assessments.manage_batches"

// mentorGate lets unscoped callers (group managers) through and, for a
// mentor-scoped one, requires visible to accept the request's resource given
// the ids of the groups they mentor (descendants included).
func mentorGate(gs *groups.Service, deny string,
	visible func(ctx context.Context, r *http.Request, groupIDs []string) (bool, error)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := auth.RequireClaims(w, r)
			if !ok {
				return
			}
			ids, scoped, err := gs.MentoredIDs(r.Context(), claims)
			if err != nil {
				httputil.WriteError(w, http.StatusInternalServerError, "Could not verify access.")
				return
			}
			if scoped {
				ok, err := visible(r.Context(), r, ids)
				if err != nil || !ok {
					httputil.WriteError(w, http.StatusForbidden, deny)
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// mentorAssessmentScope: a mentor may only open assessments assigned to a
// group they mentor. Apply to routes carrying {assessmentID}.
func mentorAssessmentScope(pool *pgxpool.Pool, gs *groups.Service) func(http.Handler) http.Handler {
	return mentorGate(gs, "You can only access assessments assigned to your groups.",
		func(ctx context.Context, r *http.Request, groupIDs []string) (bool, error) {
			var ok bool
			err := pool.QueryRow(ctx,
				`SELECT EXISTS (SELECT 1 FROM content_assignments ca
				   WHERE ca.content_type = 'assessment' AND ca.content_id::text = $1
				     AND ca.assignee_type = $3 AND ca.assignee_id::text = ANY($2))`,
				httputil.URLParam(r, "assessmentID"), groupIDs, groups.AssigneeGroup).Scan(&ok)
			return ok, err
		})
}

// mentorAttemptScope: a mentor may only open attempts made by students of a
// group they mentor. Apply to routes carrying {attemptID}.
func mentorAttemptScope(pool *pgxpool.Pool, gs *groups.Service) func(http.Handler) http.Handler {
	return mentorGate(gs, "You can only access attempts from your groups.",
		func(ctx context.Context, r *http.Request, groupIDs []string) (bool, error) {
			var ok bool
			err := pool.QueryRow(ctx,
				`SELECT EXISTS (SELECT 1 FROM assessment_attempts at
				   JOIN group_members gm ON gm.user_id = at.user_id AND gm.role = 'student'
				   WHERE at.id::text = $1 AND gm.group_id::text = ANY($2))`,
				httputil.URLParam(r, "attemptID"), groupIDs).Scan(&ok)
			return ok, err
		})
}
