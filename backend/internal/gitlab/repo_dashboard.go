package gitlab

import (
	"context"
	"encoding/json"
	"fmt"
)

func (r *Repo) GetTeamContributions(ctx context.Context, teamID string) ([]ContributionRow, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT m.user_id, u.name, u.email,
		        COALESCE(c.commit_count, 0), COALESCE(c.additions, 0), COALESCE(c.deletions, 0),
		        c.last_commit_at
		 FROM project_team_members m
		 JOIN users u ON u.id = m.user_id
		 LEFT JOIN (
		   SELECT user_id,
		          COUNT(*) AS commit_count,
		          SUM(COALESCE(additions, 0)) AS additions,
		          SUM(COALESCE(deletions, 0)) AS deletions,
		          MAX(committed_at) AS last_commit_at
		   FROM gitlab_commits
		   WHERE team_id = $1 AND user_id IS NOT NULL
		   GROUP BY user_id
		 ) c ON c.user_id = m.user_id
		 WHERE m.team_id = $1
		 ORDER BY COALESCE(c.commit_count, 0) DESC, u.name`,
		teamID,
	)
	if err != nil {
		return nil, fmt.Errorf("gitlab: get team contributions: %w", err)
	}
	defer rows.Close()

	out := []ContributionRow{}
	for rows.Next() {
		var row ContributionRow
		if err := rows.Scan(&row.UserID, &row.Name, &row.Email, &row.CommitCount, &row.Additions, &row.Deletions, &row.LastCommitAt); err != nil {
			return nil, fmt.Errorf("gitlab: scan team contribution: %w", err)
		}
		row.IsFreeRider = row.CommitCount == 0
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *Repo) GetAssignmentLeaderboard(ctx context.Context, assignmentID string) ([]LeaderboardRow, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT m.user_id, u.name, u.email, t.id, t.name,
		        COALESCE(c.commit_count, 0), COALESCE(c.additions, 0), COALESCE(c.deletions, 0)
		 FROM project_team_members m
		 JOIN project_teams t ON t.id = m.team_id
		 JOIN users u ON u.id = m.user_id
		 LEFT JOIN (
		   SELECT gc.user_id,
		          COUNT(*) AS commit_count,
		          SUM(COALESCE(gc.additions, 0)) AS additions,
		          SUM(COALESCE(gc.deletions, 0)) AS deletions
		   FROM gitlab_commits gc
		   JOIN project_teams pt ON pt.id = gc.team_id
		   WHERE pt.assignment_id = $1 AND gc.user_id IS NOT NULL
		   GROUP BY gc.user_id
		 ) c ON c.user_id = m.user_id
		 WHERE m.assignment_id = $1
		 ORDER BY COALESCE(c.commit_count, 0) DESC, u.name`,
		assignmentID,
	)
	if err != nil {
		return nil, fmt.Errorf("gitlab: get assignment leaderboard: %w", err)
	}
	defer rows.Close()

	out := []LeaderboardRow{}
	rank := 0
	for rows.Next() {
		rank++
		var row LeaderboardRow
		if err := rows.Scan(&row.UserID, &row.Name, &row.Email, &row.TeamID, &row.TeamName,
			&row.CommitCount, &row.Additions, &row.Deletions); err != nil {
			return nil, fmt.Errorf("gitlab: scan leaderboard row: %w", err)
		}
		row.Rank = rank
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *Repo) GetAssignmentBurndown(ctx context.Context, assignmentID string) ([]BurndownCheckpoint, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT pc.id, pc.title, pc.position, pc.due_at,
		        COUNT(gi.id) AS total_issues,
		        COUNT(gi.id) FILTER (WHERE gi.payload->>'state' = 'opened') AS open_issues,
		        COUNT(gi.id) FILTER (WHERE gi.payload->>'state' = 'closed') AS closed_issues
		 FROM project_checkpoints pc
		 LEFT JOIN gitlab_objects gi ON gi.object_type = 'issue' AND (gi.payload->>'checkpoint_id')::text = pc.id::text
		 WHERE pc.assignment_id = $1
		 GROUP BY pc.id, pc.title, pc.position, pc.due_at
		 ORDER BY pc.position`,
		assignmentID,
	)
	if err != nil {
		return nil, fmt.Errorf("gitlab: get assignment burndown: %w", err)
	}
	defer rows.Close()

	out := []BurndownCheckpoint{}
	for rows.Next() {
		var c BurndownCheckpoint
		if err := rows.Scan(&c.CheckpointID, &c.Title, &c.Position, &c.DueAt, &c.TotalIssues, &c.OpenIssues, &c.ClosedIssues); err != nil {
			return nil, fmt.Errorf("gitlab: scan burndown checkpoint: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *Repo) GetAssignmentDashboard(ctx context.Context, assignmentID string) ([]TeamDashboardSummary, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT t.id, t.name,
		        (SELECT COUNT(*) FROM project_team_members m WHERE m.team_id = t.id) AS member_count,
		        COALESCE(cs.commit_count, 0) AS commit_count,
		        COALESCE(mrs.open_count, 0) AS open_mr_count,
		        COALESCE(mrs.merged_count, 0) AS merged_mr_count,
		        lp.status AS latest_pipeline_status,
		        COALESCE(fr.free_rider_count, 0) AS free_rider_count
		 FROM project_teams t
		 LEFT JOIN (
		   SELECT team_id, COUNT(*) AS commit_count FROM gitlab_commits GROUP BY team_id
		 ) cs ON cs.team_id = t.id
		 LEFT JOIN (
		   SELECT team_id,
		          COUNT(*) FILTER (WHERE state = 'opened') AS open_count,
		          COUNT(*) FILTER (WHERE state = 'merged') AS merged_count
		   FROM gitlab_merge_requests GROUP BY team_id
		 ) mrs ON mrs.team_id = t.id
		 LEFT JOIN LATERAL (
		   SELECT payload->>'status' AS status FROM gitlab_objects gp WHERE gp.object_type = 'pipeline' AND gp.team_id = t.id ORDER BY gp.updated_at DESC LIMIT 1
		 ) lp ON true
		 LEFT JOIN (
		   SELECT m.team_id, COUNT(*) AS free_rider_count
		   FROM project_team_members m
		   WHERE NOT EXISTS (
		     SELECT 1 FROM gitlab_commits gc WHERE gc.team_id = m.team_id AND gc.user_id = m.user_id
		   )
		   GROUP BY m.team_id
		 ) fr ON fr.team_id = t.id
		 WHERE t.assignment_id = $1
		 ORDER BY t.name`,
		assignmentID,
	)
	if err != nil {
		return nil, fmt.Errorf("gitlab: get assignment dashboard: %w", err)
	}
	defer rows.Close()

	out := []TeamDashboardSummary{}
	for rows.Next() {
		var s TeamDashboardSummary
		if err := rows.Scan(&s.TeamID, &s.TeamName, &s.MemberCount, &s.CommitCount,
			&s.OpenMRCount, &s.MergedMRCount, &s.LatestPipelineStatus, &s.FreeRiderCount); err != nil {
			return nil, fmt.Errorf("gitlab: scan team dashboard summary: %w", err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *Repo) GetTeamMembersByAssignment(ctx context.Context, assignmentID string) (map[string][]ProjectTeamMember, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT m.team_id, m.user_id, m.assignment_id, m.role, m.gitlab_access_level,
		        m.sync_status, m.sync_error, m.synced_at, m.added_by, m.added_at,
		        u.name, u.email
		 FROM project_team_members m
		 JOIN users u ON u.id = m.user_id
		 WHERE m.assignment_id = $1
		 ORDER BY m.team_id, m.added_at`,
		assignmentID,
	)
	if err != nil {
		return nil, fmt.Errorf("gitlab: get team members by assignment: %w", err)
	}
	defer rows.Close()

	out := map[string][]ProjectTeamMember{}
	for rows.Next() {
		var m ProjectTeamMember
		if err := rows.Scan(
			&m.TeamID, &m.UserID, &m.AssignmentID, &m.Role, &m.GitlabAccessLevel,
			&m.SyncStatus, &m.SyncError, &m.SyncedAt, &m.AddedBy, &m.AddedAt,
			&m.Name, &m.Email,
		); err != nil {
			return nil, fmt.Errorf("gitlab: scan team member by assignment: %w", err)
		}
		out[m.TeamID] = append(out[m.TeamID], m)
	}
	return out, rows.Err()
}

func (r *Repo) GetTeamActivityByAssignment(ctx context.Context, assignmentID string) (map[string]TeamActivityView, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT t.id,
		        COALESCE(c.commits, '[]'::json),
		        COALESCE(mrj.merge_requests, '[]'::json),
		        lp.status, lp.web_url
		 FROM project_teams t
		 LEFT JOIN LATERAL (
		   SELECT json_agg(row_to_json(x)) AS commits
		   FROM (
		     SELECT sha, message, author_name, committed_at
		     FROM gitlab_commits gc
		     WHERE gc.team_id = t.id
		     ORDER BY committed_at DESC NULLS LAST, recorded_at DESC
		     LIMIT $2
		   ) x
		 ) c ON true
		 LEFT JOIN LATERAL (
		   SELECT json_agg(row_to_json(y)) AS merge_requests
		   FROM (
		     SELECT title, state, web_url, approvals_count
		     FROM gitlab_merge_requests gm
		     WHERE gm.team_id = t.id
		     ORDER BY updated_at DESC
		     LIMIT $2
		   ) y
		 ) mrj ON true
		 LEFT JOIN LATERAL (
		   SELECT payload->>'status' AS status, payload->>'web_url' AS web_url FROM gitlab_objects gp WHERE gp.object_type = 'pipeline' AND gp.team_id = t.id ORDER BY gp.updated_at DESC LIMIT 1
		 ) lp ON true
		 WHERE t.assignment_id = $1`,
		assignmentID, teamActivityLimit,
	)
	if err != nil {
		return nil, fmt.Errorf("gitlab: get team activity by assignment: %w", err)
	}
	defer rows.Close()

	out := map[string]TeamActivityView{}
	for rows.Next() {
		var teamID string
		var commitsRaw, mergeRequestsRaw []byte
		var pipelineStatus, pipelineWebURL *string
		if err := rows.Scan(&teamID, &commitsRaw, &mergeRequestsRaw, &pipelineStatus, &pipelineWebURL); err != nil {
			return nil, fmt.Errorf("gitlab: scan team activity by assignment: %w", err)
		}
		var commits []TeamActivityCommit
		if err := json.Unmarshal(commitsRaw, &commits); err != nil {
			return nil, fmt.Errorf("gitlab: unmarshal team activity commits: %w", err)
		}
		var mergeRequests []TeamActivityMergeRequest
		if err := json.Unmarshal(mergeRequestsRaw, &mergeRequests); err != nil {
			return nil, fmt.Errorf("gitlab: unmarshal team activity merge requests: %w", err)
		}
		var pipeline *TeamActivityPipeline
		if pipelineStatus != nil {
			pipeline = &TeamActivityPipeline{Status: *pipelineStatus, WebURL: pipelineWebURL}
		}
		out[teamID] = TeamActivityView{Commits: commits, MergeRequests: mergeRequests, Pipeline: pipeline}
	}
	return out, rows.Err()
}

func (r *Repo) GetMyProject(ctx context.Context, orgID, userID, teamID string) (*ProjectTeam, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT t.id, t.org_id, t.assignment_id, t.name, t.slug, t.gitlab_project_id, t.gitlab_project_path,
		        t.gitlab_web_url, t.gitlab_hook_id, t.pages_url, t.provision_status, t.provision_error,
		        t.provisioned_at, t.created_by, t.created_at, t.updated_at
		 FROM project_teams t
		 JOIN project_team_members m ON m.team_id = t.id
		 WHERE t.id = $1 AND m.user_id = $2 AND t.org_id = $3`,
		teamID, userID, orgID,
	)
	return scanTeam(row)
}
