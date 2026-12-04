package workspace

import (
	"context"
	"fmt"
	"time"
)

type inactiveMember struct {
	ProjectID  string
	OrgID      string
	UserID     string
	LastActive time.Time
}

func (r *Repo) ListActiveMembersLastActivity(ctx context.Context) ([]inactiveMember, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT pm.project_id, p.org_id, pm.user_id,
		        GREATEST(
		          pm.joined_at,
		          COALESCE((SELECT max(e.created_at) FROM work_item_events e WHERE e.actor_id = pm.user_id AND e.project_id = pm.project_id), 'epoch'::timestamptz),
		          COALESCE((SELECT max(t.created_at) FROM work_item_time_logs t WHERE t.user_id = pm.user_id AND t.project_id = pm.project_id), 'epoch'::timestamptz),
		          COALESCE((SELECT max(su.created_at) FROM standup_updates su WHERE su.user_id = pm.user_id AND su.project_id = pm.project_id), 'epoch'::timestamptz),
		          COALESCE((SELECT max(c.committed_at) FROM gitlab_commits c WHERE c.user_id = pm.user_id AND c.team_id = p.team_id), 'epoch'::timestamptz)
		        ) AS last_active
		   FROM project_members pm JOIN workspace_projects p ON p.id = pm.project_id
		  WHERE pm.status = 'active' AND p.project_status = 'active'`)
	if err != nil {
		return nil, fmt.Errorf("workspace: list active members last activity: %w", err)
	}
	defer rows.Close()
	out := []inactiveMember{}
	for rows.Next() {
		var m inactiveMember
		if err := rows.Scan(&m.ProjectID, &m.OrgID, &m.UserID, &m.LastActive); err != nil {
			return nil, fmt.Errorf("workspace: scan active member last activity: %w", err)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
