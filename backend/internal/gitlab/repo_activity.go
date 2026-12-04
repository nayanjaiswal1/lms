package gitlab

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

func (r *Repo) UpsertCommit(ctx context.Context, c GitlabCommit) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO gitlab_commits
			(org_id, team_id, sha, branch, author_gitlab_user_id, user_id,
			 author_email, author_name, message, is_merge, committed_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
		 ON CONFLICT (team_id, sha) DO UPDATE SET
			branch = EXCLUDED.branch,
			author_gitlab_user_id = EXCLUDED.author_gitlab_user_id,
			user_id = COALESCE(EXCLUDED.user_id, gitlab_commits.user_id),
			author_email = EXCLUDED.author_email,
			author_name = EXCLUDED.author_name,
			message = EXCLUDED.message,
			committed_at = COALESCE(EXCLUDED.committed_at, gitlab_commits.committed_at)`,
		c.OrgID, c.TeamID, c.SHA, c.Branch, c.AuthorGitlabUserID, c.UserID,
		c.AuthorEmail, c.AuthorName, c.Message, c.IsMerge, c.CommittedAt,
	)
	if err != nil {
		return fmt.Errorf("gitlab: upsert commit: %w", err)
	}
	return nil
}

func (r *Repo) ListCommitsPendingStats(ctx context.Context, limit int) ([]GitlabCommit, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, org_id, team_id, sha FROM gitlab_commits
		 WHERE additions IS NULL
		 ORDER BY recorded_at
		 LIMIT $1`,
		limit,
	)
	if err != nil {
		return nil, fmt.Errorf("gitlab: list commits pending stats: %w", err)
	}
	defer rows.Close()

	out := []GitlabCommit{}
	for rows.Next() {
		var c GitlabCommit
		if err := rows.Scan(&c.ID, &c.OrgID, &c.TeamID, &c.SHA); err != nil {
			return nil, fmt.Errorf("gitlab: scan commit pending stats: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *Repo) UpdateCommitStats(ctx context.Context, id string, additions, deletions int) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE gitlab_commits SET additions = $2, deletions = $3 WHERE id = $1`,
		id, additions, deletions,
	)
	if err != nil {
		return fmt.Errorf("gitlab: update commit stats: %w", err)
	}
	return nil
}

func (r *Repo) FlagLateCommits(ctx context.Context, teamID string, committedAt time.Time) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE project_team_checkpoints
		 SET is_late = true, late_commit_count = late_commit_count + 1, updated_at = now()
		 WHERE team_id = $1 AND snapshot_at IS NOT NULL AND $2 > snapshot_at`,
		teamID, committedAt,
	)
	if err != nil {
		return fmt.Errorf("gitlab: flag late commits: %w", err)
	}
	return nil
}

const mergeRequestColumns = `
	id, org_id, team_id, mr_iid, mr_id, title, description, state, source_branch,
	target_branch, author_gitlab_user_id, author_user_id, web_url, approvals_count,
	changes_count, opened_at, merged_at, closed_at, updated_at, ai_reviewed_at`

func scanMergeRequest(row pgx.Row) (*GitlabMergeRequest, error) {
	var mr GitlabMergeRequest
	err := row.Scan(
		&mr.ID, &mr.OrgID, &mr.TeamID, &mr.MRIID, &mr.MRID, &mr.Title, &mr.Description, &mr.State, &mr.SourceBranch,
		&mr.TargetBranch, &mr.AuthorGitlabUserID, &mr.AuthorUserID, &mr.WebURL, &mr.ApprovalsCount,
		&mr.ChangesCount, &mr.OpenedAt, &mr.MergedAt, &mr.ClosedAt, &mr.UpdatedAt, &mr.AIReviewedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("gitlab: scan merge request: %w", err)
	}
	return &mr, nil
}

func (r *Repo) UpsertMergeRequest(ctx context.Context, mr GitlabMergeRequest) (*GitlabMergeRequest, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO gitlab_merge_requests
			(org_id, team_id, mr_iid, mr_id, title, description, state, source_branch,
			 target_branch, author_gitlab_user_id, author_user_id, web_url,
			 opened_at, merged_at, closed_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,now())
		 ON CONFLICT (team_id, mr_iid) DO UPDATE SET
			mr_id = EXCLUDED.mr_id,
			title = EXCLUDED.title,
			description = EXCLUDED.description,
			state = EXCLUDED.state,
			source_branch = EXCLUDED.source_branch,
			target_branch = EXCLUDED.target_branch,
			author_gitlab_user_id = EXCLUDED.author_gitlab_user_id,
			author_user_id = COALESCE(EXCLUDED.author_user_id, gitlab_merge_requests.author_user_id),
			web_url = EXCLUDED.web_url,
			opened_at = COALESCE(gitlab_merge_requests.opened_at, EXCLUDED.opened_at),
			merged_at = COALESCE(EXCLUDED.merged_at, gitlab_merge_requests.merged_at),
			closed_at = COALESCE(EXCLUDED.closed_at, gitlab_merge_requests.closed_at),
			updated_at = now()
		 RETURNING `+mergeRequestColumns,
		mr.OrgID, mr.TeamID, mr.MRIID, mr.MRID, mr.Title, mr.Description, mr.State, mr.SourceBranch,
		mr.TargetBranch, mr.AuthorGitlabUserID, mr.AuthorUserID, mr.WebURL,
		mr.OpenedAt, mr.MergedAt, mr.ClosedAt,
	)
	return scanMergeRequest(row)
}

func (r *Repo) GetMergeRequestByID(ctx context.Context, id string) (*GitlabMergeRequest, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+mergeRequestColumns+` FROM gitlab_merge_requests WHERE id = $1`, id)
	return scanMergeRequest(row)
}

func (r *Repo) GetMergeRequestByTeamAndIID(ctx context.Context, teamID string, mrIID int64) (*GitlabMergeRequest, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+mergeRequestColumns+` FROM gitlab_merge_requests WHERE team_id = $1 AND mr_iid = $2`, teamID, mrIID)
	return scanMergeRequest(row)
}

func (r *Repo) UpdateMRPipelineStats(ctx context.Context, id string, pipelineStatus *string, additions, deletions *int) error {
	if _, err := r.pool.Exec(ctx,
		`UPDATE gitlab_merge_requests SET
			head_pipeline_status = COALESCE($2, head_pipeline_status),
			additions = COALESCE($3, additions),
			deletions = COALESCE($4, deletions),
			updated_at = now()
		 WHERE id = $1`,
		id, pipelineStatus, additions, deletions,
	); err != nil {
		return fmt.Errorf("gitlab: update mr pipeline stats: %w", err)
	}
	return nil
}

func (r *Repo) MarkMergeRequestAIReviewed(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `UPDATE gitlab_merge_requests SET ai_reviewed_at = now() WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("gitlab: mark merge request ai reviewed: %w", err)
	}
	return nil
}

func (r *Repo) UpsertCommitFiles(ctx context.Context, orgID, teamID, sha string, authorGitlabUserID *int64, authorUserID *string, committedAt *time.Time, added, modified, removed []string) error {
	batch := &pgx.Batch{}
	addRow := func(path, changeType string) {
		batch.Queue(
			`INSERT INTO gitlab_commit_files (org_id, team_id, sha, file_path, change_type, author_gitlab_user_id, author_user_id, committed_at)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
			 ON CONFLICT (team_id, sha, file_path) DO NOTHING`,
			orgID, teamID, sha, path, changeType, authorGitlabUserID, authorUserID, committedAt,
		)
	}
	for _, p := range added {
		addRow(p, "added")
	}
	for _, p := range modified {
		addRow(p, "modified")
	}
	for _, p := range removed {
		addRow(p, "removed")
	}
	if batch.Len() == 0 {
		return nil
	}
	results := r.pool.SendBatch(ctx, batch)
	defer results.Close()
	for i := 0; i < batch.Len(); i++ {
		if _, err := results.Exec(); err != nil {
			return fmt.Errorf("gitlab: upsert commit files: %w", err)
		}
	}
	return nil
}

func (r *Repo) ListFileOwnership(ctx context.Context, teamID string) ([]FileOwnershipRow, error) {
	rows, err := r.pool.Query(ctx,
		`WITH counts AS (
			SELECT file_path, author_user_id, COUNT(*) AS change_count
			FROM gitlab_commit_files
			WHERE team_id = $1 AND change_type != 'removed'
			GROUP BY file_path, author_user_id
		 )
		 SELECT DISTINCT ON (c.file_path) c.file_path, c.author_user_id, COALESCE(u.name, ''), c.change_count
		 FROM counts c
		 LEFT JOIN users u ON u.id = c.author_user_id
		 ORDER BY c.file_path, c.change_count DESC`,
		teamID,
	)
	if err != nil {
		return nil, fmt.Errorf("gitlab: list file ownership: %w", err)
	}
	defer rows.Close()

	out := []FileOwnershipRow{}
	for rows.Next() {
		var row FileOwnershipRow
		if err := rows.Scan(&row.FilePath, &row.AuthorUserID, &row.AuthorName, &row.ChangeCount); err != nil {
			return nil, fmt.Errorf("gitlab: scan file ownership row: %w", err)
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (r *Repo) UpsertMRReview(ctx context.Context, rev GitlabMRReview) error {
	reviewJSON, err := json.Marshal(map[string]interface{}{
		"note_id":                 rev.NoteID,
		"reviewer_gitlab_user_id": rev.ReviewerGitlabUserID,
		"reviewer_user_id":        rev.ReviewerUserID,
		"kind":                    rev.Kind,
		"body":                    rev.Body,
		"file_path":               rev.FilePath,
	})
	if err != nil {
		return fmt.Errorf("gitlab: marshal mr review: %w", err)
	}

	_, err = r.pool.Exec(ctx,
		`UPDATE gitlab_merge_requests
		 SET reviews = (
		   (COALESCE(reviews, '[]'::jsonb) #- (
		     SELECT ARRAY[idx::text]
		     FROM jsonb_array_elements(COALESCE(reviews, '[]'::jsonb)) WITH ORDINALITY AS elem(e, idx)
		     WHERE elem.e->>'note_id' = $2
		     LIMIT 1
		   )) || $3::jsonb
		 ),
		 updated_at = now()
		 WHERE id = $1`,
		rev.MergeRequestID, rev.NoteID, string(reviewJSON),
	)
	if err != nil {
		return fmt.Errorf("gitlab: upsert mr review: %w", err)
	}
	return nil
}

func (r *Repo) RecomputeMRApprovals(ctx context.Context, mrID string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE gitlab_merge_requests
		 SET approvals_count = (
		   SELECT COUNT(DISTINCT (elem->>'reviewer_gitlab_user_id'))
		   FROM jsonb_array_elements(COALESCE(reviews, '[]'::jsonb)) AS elem
		   WHERE elem->>'kind' = 'approval' AND elem->>'reviewer_gitlab_user_id' IS NOT NULL
		 ), updated_at = now()
		 WHERE id = $1`,
		mrID,
	)
	if err != nil {
		return fmt.Errorf("gitlab: recompute mr approvals: %w", err)
	}
	return nil
}

func (r *Repo) UpsertPipeline(ctx context.Context, p GitlabPipeline) error {
	payloadJSON, err := json.Marshal(map[string]interface{}{
		"sha":              p.SHA,
		"ref":              p.Ref,
		"status":           p.Status,
		"web_url":          p.WebURL,
		"duration_seconds": p.DurationSeconds,
		"started_at":       p.StartedAt,
		"finished_at":      p.FinishedAt,
	})
	if err != nil {
		return fmt.Errorf("gitlab: marshal pipeline: %w", err)
	}

	_, err = r.pool.Exec(ctx,
		`INSERT INTO gitlab_objects
			(org_id, team_id, object_type, gitlab_id, payload, updated_at)
		 VALUES ($1, $2, 'pipeline', $3, $4::jsonb, now())
		 ON CONFLICT (org_id, object_type, gitlab_id) DO UPDATE SET
			payload = EXCLUDED.payload,
			updated_at = now()`,
		p.OrgID, p.TeamID, p.PipelineID, string(payloadJSON),
	)
	if err != nil {
		return fmt.Errorf("gitlab: upsert pipeline: %w", err)
	}
	return nil
}

func (r *Repo) UpsertIssue(ctx context.Context, iss GitlabIssue) error {
	payloadJSON, err := json.Marshal(map[string]interface{}{
		"issue_iid":               iss.IssueIID,
		"issue_id":                iss.IssueID,
		"title":                   iss.Title,
		"state":                   iss.State,
		"milestone_id":            iss.MilestoneID,
		"checkpoint_id":           iss.CheckpointID,
		"assignee_gitlab_user_id": iss.AssigneeGitlabUserID,
		"assignee_user_id":        iss.AssigneeUserID,
		"weight":                  iss.Weight,
		"labels":                  iss.Labels,
		"gl_created_at":           iss.GLCreatedAt,
		"gl_closed_at":            iss.GLClosedAt,
	})
	if err != nil {
		return fmt.Errorf("gitlab: marshal issue: %w", err)
	}

	_, err = r.pool.Exec(ctx,
		`INSERT INTO gitlab_objects
			(org_id, team_id, object_type, gitlab_id, payload, updated_at)
		 VALUES ($1, $2, 'issue', $3, $4::jsonb, now())
		 ON CONFLICT (org_id, object_type, gitlab_id) DO UPDATE SET
			payload = EXCLUDED.payload,
			updated_at = now()`,
		iss.OrgID, iss.TeamID, iss.IssueID, string(payloadJSON),
	)
	if err != nil {
		return fmt.Errorf("gitlab: upsert issue: %w", err)
	}
	return nil
}

const webhookEventColumns = `
	id, org_id, project_id, event_type, event_uuid, payload, status, error, received_at, processed_at`

func scanWebhookEvent(row pgx.Row) (*GitlabWebhookEvent, error) {
	var e GitlabWebhookEvent
	err := row.Scan(&e.ID, &e.OrgID, &e.ProjectID, &e.EventType, &e.EventUUID, &e.Payload, &e.Status, &e.Error, &e.ReceivedAt, &e.ProcessedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("gitlab: scan webhook event: %w", err)
	}
	return &e, nil
}

func (r *Repo) InsertWebhookEvent(ctx context.Context, id, orgID string, projectID int64, eventType, eventUUID string, payload []byte) (bool, error) {
	tag, err := r.pool.Exec(ctx,
		`INSERT INTO gitlab_webhook_events (id, org_id, project_id, event_type, event_uuid, payload)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 ON CONFLICT (org_id, event_uuid) DO NOTHING`,
		id, orgID, projectID, eventType, eventUUID, payload,
	)
	if err != nil {
		return false, fmt.Errorf("gitlab: insert webhook event: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (r *Repo) GetWebhookEvent(ctx context.Context, id string) (*GitlabWebhookEvent, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+webhookEventColumns+` FROM gitlab_webhook_events WHERE id = $1`, id)
	return scanWebhookEvent(row)
}

func (r *Repo) MarkWebhookEventStatus(ctx context.Context, id, status string, errMsg *string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE gitlab_webhook_events SET status = $2, error = $3, processed_at = now() WHERE id = $1`,
		id, status, errMsg,
	)
	if err != nil {
		return fmt.Errorf("gitlab: mark webhook event status: %w", err)
	}
	return nil
}

func (r *Repo) ListRecentCommits(ctx context.Context, teamID string, limit int) ([]TeamActivityCommit, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT sha, message, author_name, committed_at
		 FROM gitlab_commits
		 WHERE team_id = $1
		 ORDER BY committed_at DESC NULLS LAST, recorded_at DESC
		 LIMIT $2`,
		teamID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("gitlab: list recent commits: %w", err)
	}
	defer rows.Close()

	out := []TeamActivityCommit{}
	for rows.Next() {
		var c TeamActivityCommit
		if err := rows.Scan(&c.SHA, &c.Message, &c.AuthorName, &c.CommittedAt); err != nil {
			return nil, fmt.Errorf("gitlab: scan recent commit: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *Repo) ListRecentMergeRequests(ctx context.Context, teamID string, limit int) ([]TeamActivityMergeRequest, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT title, state, web_url, approvals_count
		 FROM gitlab_merge_requests
		 WHERE team_id = $1
		 ORDER BY updated_at DESC
		 LIMIT $2`,
		teamID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("gitlab: list recent merge requests: %w", err)
	}
	defer rows.Close()

	out := []TeamActivityMergeRequest{}
	for rows.Next() {
		var mr TeamActivityMergeRequest
		if err := rows.Scan(&mr.Title, &mr.State, &mr.WebURL, &mr.ApprovalsCount); err != nil {
			return nil, fmt.Errorf("gitlab: scan recent merge request: %w", err)
		}
		out = append(out, mr)
	}
	return out, rows.Err()
}

func (r *Repo) GetLatestPipeline(ctx context.Context, teamID string) (*TeamActivityPipeline, error) {
	var p TeamActivityPipeline
	var payloadRaw []byte
	err := r.pool.QueryRow(ctx,
		`SELECT payload FROM gitlab_objects WHERE team_id = $1 AND object_type = 'pipeline' ORDER BY updated_at DESC LIMIT 1`,
		teamID,
	).Scan(&payloadRaw)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("gitlab: get latest pipeline: %w", err)
	}

	var payload map[string]interface{}
	if err := json.Unmarshal(payloadRaw, &payload); err != nil {
		return nil, fmt.Errorf("gitlab: unmarshal pipeline payload: %w", err)
	}

	if status, ok := payload["status"].(string); ok {
		p.Status = status
	}
	if webURL, ok := payload["web_url"].(string); ok {
		p.WebURL = &webURL
	}
	return &p, nil
}

func (r *Repo) FindUserIDByGitlabUserID(ctx context.Context, orgID string, gitlabUserID int64) (*string, error) {
	var userID string
	err := r.pool.QueryRow(ctx,
		`SELECT user_id FROM gitlab_connections WHERE org_id = $1 AND gitlab_user_id = $2`,
		orgID, gitlabUserID,
	).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("gitlab: find user by gitlab user id: %w", err)
	}
	return &userID, nil
}
