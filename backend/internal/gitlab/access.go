package gitlab

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"

	"github.com/mindforge/backend/internal/auth"
	"github.com/mindforge/backend/internal/groups"
	"github.com/mindforge/backend/internal/httputil"
)

// URL parameters that identify a project, directly or through a child row.
const (
	paramProject    = "projectID"
	paramTeam       = "teamID"
	paramCheckpoint = "checkpointID"
	paramProposal   = "proposalID"
)

// projectGroupSQL resolves the owning project's group (NULL for a
// workspace-origin project) from each URL parameter kind. $1 = id, $2 = org.
var projectGroupSQL = map[string]string{
	paramProject: `SELECT group_id::text FROM project_assignments WHERE id = $1 AND org_id = $2`,
	paramTeam: `SELECT a.group_id::text FROM project_teams t
		JOIN project_assignments a ON a.id = t.assignment_id WHERE t.id = $1 AND t.org_id = $2`,
	paramCheckpoint: `SELECT a.group_id::text FROM project_checkpoints c
		JOIN project_assignments a ON a.id = c.assignment_id WHERE c.id = $1 AND c.org_id = $2`,
	paramProposal: `SELECT a.group_id::text FROM project_design_proposals p
		JOIN project_checkpoints c ON c.id = p.checkpoint_id
		JOIN project_assignments a ON a.id = c.assignment_id WHERE p.id = $1 AND p.org_id = $2`,
}

// projectGroup returns the group of the project that the URL parameter kind
// and id belong to, or ErrNotFound when it is not in the org.
func (r *Repo) projectGroup(ctx context.Context, kind, id, orgID string) (*string, error) {
	var groupID *string
	err := r.pool.QueryRow(ctx, projectGroupSQL[kind], id, orgID).Scan(&groupID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("gitlab: resolve project group: %w", err)
	}
	return groupID, nil
}

// groupInOrg reports whether the group exists in the org.
func (r *Repo) groupInOrg(ctx context.Context, groupID, orgID string) (bool, error) {
	var ok bool
	if err := r.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM groups WHERE id = $1 AND org_id = $2)`, groupID, orgID).Scan(&ok); err != nil {
		return false, fmt.Errorf("gitlab: check group: %w", err)
	}
	return ok, nil
}

// requireGroupStudents fails with ErrNotGroupStudent unless every user is a
// student in the subtree rooted at groupID.
func requireGroupStudents(ctx context.Context, q interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}, groupID string, userIDs []string) error {
	if len(userIDs) == 0 {
		return nil
	}
	var outside int
	err := q.QueryRow(ctx,
		`SELECT count(*) FROM unnest($2::text[]) AS u WHERE u NOT IN (`+groups.SubtreeStudentsSQL+`)`,
		groupID, userIDs).Scan(&outside)
	if err != nil {
		return fmt.Errorf("gitlab: check group students: %w", err)
	}
	if outside > 0 {
		return ErrNotGroupStudent
	}
	return nil
}

// authorizeProjectGroup applies the group rule to a project whose group is
// groupID: a group-less project is manager-only, otherwise the caller needs
// at least min on the group (managers pass everywhere).
func (s *Service) authorizeProjectGroup(ctx context.Context, claims *auth.Claims, groupID *string, min groups.Level) error {
	if groupID == nil {
		manager, err := s.groups.IsManager(ctx, claims)
		if err != nil {
			return fmt.Errorf("gitlab: authorize project: %w", err)
		}
		if !manager {
			return ErrForbidden
		}
		return nil
	}
	level, err := s.groups.Access(ctx, claims, *groupID)
	if err != nil {
		return fmt.Errorf("gitlab: authorize project: %w", err)
	}
	if level < min {
		return ErrForbidden
	}
	return nil
}

// RequireProjectAccess guards a route whose URL carries param (projectID,
// teamID, checkpointID or proposalID): the caller needs at least min on the
// owning project's group. Unknown ids, other orgs' ids and malformed ids are
// 404; group-less (workspace-origin) projects are manager-only.
func (s *Service) RequireProjectAccess(param string, min groups.Level) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := auth.RequireClaims(w, r)
			if !ok {
				return
			}
			groupID, err := s.repo.projectGroup(r.Context(), param, httputil.URLParam(r, param), claims.OrgID)
			if err == nil {
				err = s.authorizeProjectGroup(r.Context(), claims, groupID, min)
			}
			switch {
			case err == nil:
				next.ServeHTTP(w, r)
			case errors.Is(err, ErrNotFound), isInvalidID(err), errors.Is(err, groups.ErrNotFound):
				httputil.WriteError(w, http.StatusNotFound, "Project not found.")
			case errors.Is(err, ErrForbidden):
				httputil.WriteError(w, http.StatusForbidden, "You do not have access to this project.")
			default:
				httputil.WriteError(w, http.StatusInternalServerError, "Could not verify access.")
			}
		})
	}
}

// isInvalidID reports Postgres rejecting a malformed uuid (22P02), a client
// error rather than a server fault.
func isInvalidID(err error) bool {
	var pgErr interface{ SQLState() string }
	return errors.As(err, &pgErr) && pgErr.SQLState() == "22P02"
}
