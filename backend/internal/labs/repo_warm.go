package labs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type ClaimedWarmContainer struct {
	ID            string
	ContainerID   string
	ContainerHost string
}

func (r *Repo) ClaimWarmContainer(ctx context.Context, image, sessionID string) (*ClaimedWarmContainer, error) {
	var c ClaimedWarmContainer
	err := r.pool.QueryRow(ctx, `
		UPDATE lab_warm_containers
		SET status='claimed', session_id=$2, claimed_at=now()
		WHERE id = (
			SELECT id FROM lab_warm_containers
			WHERE image=$1 AND status='ready' AND created_at > now() - make_interval(secs => $3)
			ORDER BY created_at
			LIMIT 1
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id, container_id, container_host`,
		image, sessionID, int(warmReadyMaxAge.Seconds()),
	).Scan(&c.ID, &c.ContainerID, &c.ContainerHost)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("labs.Repo.ClaimWarmContainer: %w", err)
	}
	return &c, nil
}

func (r *Repo) DeleteWarmContainer(ctx context.Context, id string) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM lab_warm_containers WHERE id=$1`, id); err != nil {
		return fmt.Errorf("labs.Repo.DeleteWarmContainer: %w", err)
	}
	return nil
}

func (r *Repo) InsertWarmContainer(ctx context.Context, image string) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO lab_warm_containers (image, status)
		VALUES ($1, 'warming')
		RETURNING id`,
		image,
	).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("labs.Repo.InsertWarmContainer: %w", err)
	}
	return id, nil
}

func (r *Repo) MarkWarmContainerReady(ctx context.Context, id, containerID, containerHost string) error {
	if _, err := r.pool.Exec(ctx, `
		UPDATE lab_warm_containers
		SET status='ready', container_id=$2, container_host=$3, ready_at=now()
		WHERE id=$1 AND status='warming'`,
		id, containerID, containerHost,
	); err != nil {
		return fmt.Errorf("labs.Repo.MarkWarmContainerReady: %w", err)
	}
	return nil
}

type WarmPoolImage struct {
	Image         string  `json:"image"`
	LabCount      int     `json:"lab_count"`
	Ready         int     `json:"ready"`
	Warming       int     `json:"warming"`
	Claimed       int     `json:"claimed"`
	WarmupSeconds float64 `json:"warmup_seconds"`
	WarmupSamples int64   `json:"warmup_samples"`

	ColdStartSeconds float64 `json:"cold_start_seconds"`
	ColdStartSamples int64   `json:"cold_start_samples"`
}

const warmPoolImagesQuery = `
	SELECT l.environment,
	       count(DISTINCT l.id)::int,
	       COALESCE(w.ready, 0), COALESCE(w.warming, 0), COALESCE(w.claimed, 0),
	       COALESCE(st.ewma_seconds, 0), COALESCE(st.samples, 0),
	       COALESCE(cs.seconds, 0), COALESCE(cs.samples, 0)
	FROM lab_definitions l
	LEFT JOIN (
		SELECT image,
		       count(*) FILTER (WHERE status='ready')::int   AS ready,
		       count(*) FILTER (WHERE status='warming')::int AS warming,
		       count(*) FILTER (WHERE status='claimed')::int AS claimed
		FROM lab_warm_containers
		GROUP BY image
	) w ON w.image = l.environment
	LEFT JOIN lab_image_warmup_stats st ON st.image = l.environment
	LEFT JOIN (
		SELECT ld.environment AS image,
		       avg(EXTRACT(EPOCH FROM s.running_at - s.started_at))::float8 AS seconds,
		       count(*) AS samples
		FROM lab_sessions s
		JOIN lab_definitions ld ON ld.id = s.lab_id
		WHERE s.container_id IS NOT NULL AND s.running_at IS NOT NULL AND s.is_test = false
		  AND s.started_at > now() - interval '` + warmPoolColdStartWindow + `'
		GROUP BY ld.environment
	) cs ON cs.image = l.environment
	WHERE l.is_published = true
	  AND l.lab_type <> $1
	  AND l.published_version_id IS NOT NULL`

const warmPoolImagesGroupBy = `
	GROUP BY l.environment, w.ready, w.warming, w.claimed, st.ewma_seconds, st.samples, cs.seconds, cs.samples
	ORDER BY l.environment`

func scanWarmPoolImageRows(rows pgx.Rows) ([]WarmPoolImage, error) {
	defer rows.Close()
	var out []WarmPoolImage
	for rows.Next() {
		var i WarmPoolImage
		if err := rows.Scan(&i.Image, &i.LabCount, &i.Ready, &i.Warming, &i.Claimed,
			&i.WarmupSeconds, &i.WarmupSamples, &i.ColdStartSeconds, &i.ColdStartSamples); err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}
		out = append(out, i)
	}
	return out, rows.Err()
}

func (r *Repo) ListWarmPoolImages(ctx context.Context) ([]WarmPoolImage, error) {
	rows, err := r.pool.Query(ctx, warmPoolImagesQuery+warmPoolImagesGroupBy, LabTypeCode)
	if err != nil {
		return nil, fmt.Errorf("labs.Repo.ListWarmPoolImages: %w", err)
	}
	out, err := scanWarmPoolImageRows(rows)
	if err != nil {
		return nil, fmt.Errorf("labs.Repo.ListWarmPoolImages: %w", err)
	}
	return out, nil
}

func (r *Repo) CountPlatformActiveUsers(ctx context.Context, window time.Duration) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx, `
		SELECT count(DISTINCT user_id) FROM (
			SELECT user_id FROM refresh_tokens
			WHERE revoked_at IS NULL AND (created_at > $1 OR rotated_at > $1)
			UNION
			SELECT user_id FROM lab_sessions WHERE last_active_at > $1
		) u`,
		time.Now().Add(-window),
	).Scan(&n)
	if err != nil {
		return 0, fmt.Errorf("labs.Repo.CountPlatformActiveUsers: %w", err)
	}
	return n, nil
}

func (r *Repo) CountRecentStartsByImage(ctx context.Context, window time.Duration) (map[string]int, error) {
	return r.imageCountQuery(ctx, `
		SELECT l.environment, count(*)::int
		FROM lab_sessions s
		JOIN lab_definitions l ON l.id = s.lab_id
		WHERE s.started_at > $1 AND s.is_test = false
		GROUP BY l.environment`,
		time.Now().Add(-window))
}

func (r *Repo) CountEnrolledActiveByImage(ctx context.Context, window time.Duration) (map[string]int, error) {
	return r.imageCountQuery(ctx, `
		SELECT l.environment, count(DISTINCT e.user_id)::int
		FROM lab_definitions l
		JOIN course_modules m ON m.id = l.module_id
		JOIN enrollments e ON e.course_id = m.course_id AND e.completed_at IS NULL
		WHERE l.is_published = true
		  AND e.user_id IN (
			SELECT user_id FROM refresh_tokens
			WHERE revoked_at IS NULL AND (created_at > $1 OR rotated_at > $1)
			UNION
			SELECT user_id FROM lab_sessions WHERE last_active_at > $1
		  )
		GROUP BY l.environment`,
		time.Now().Add(-window))
}

func (r *Repo) HistExpectedStartsByImage(ctx context.Context) (map[string]float64, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT l.environment, count(*)::float / 4.0
		FROM lab_sessions s
		JOIN lab_definitions l ON l.id = s.lab_id
		WHERE s.started_at > now() - interval '28 days'
		  AND s.is_test = false
		  AND extract(isodow FROM s.started_at) = extract(isodow FROM now())
		  AND s.started_at::time >= now()::time
		  AND s.started_at::time <  (now() + interval '60 minutes')::time
		GROUP BY l.environment`)
	if err != nil {
		return nil, fmt.Errorf("labs.Repo.HistExpectedStartsByImage: %w", err)
	}
	defer rows.Close()

	out := map[string]float64{}
	for rows.Next() {
		var image string
		var v float64
		if err := rows.Scan(&image, &v); err != nil {
			return nil, fmt.Errorf("labs.Repo.HistExpectedStartsByImage: scan: %w", err)
		}
		out[image] = v
	}
	return out, rows.Err()
}

func (r *Repo) CountScheduledStartsByImage(ctx context.Context, window time.Duration) (map[string]int, error) {
	horizon := time.Now().Add(window)
	groupStarts, err := r.imageCountQuery(ctx, `
		SELECT l.environment, count(DISTINCT gm.user_id)::int
		FROM lab_definitions l
		JOIN course_modules m ON m.id = l.module_id
		JOIN content_assignments ca ON ca.content_type = 'course' AND ca.content_id = m.course_id AND ca.assignee_type = 'group'
		JOIN groups g ON g.id = ca.assignee_id AND g.status = 'active'
		  AND g.starts_at BETWEEN now() AND $1
		JOIN group_members gm ON gm.group_id = g.id AND gm.role = 'student'
		WHERE l.is_published = true
		GROUP BY l.environment`, horizon)
	if err != nil {
		return nil, fmt.Errorf("labs.CountScheduledStartsByImage: %w", err)
	}
	module, err := r.imageCountQuery(ctx, `
		SELECT l.environment, count(DISTINCT e.user_id)::int
		FROM lab_definitions l
		JOIN course_modules m ON m.id = l.module_id
		  AND m.starts_at BETWEEN now() AND $1
		JOIN enrollments e ON e.course_id = m.course_id AND e.completed_at IS NULL
		WHERE l.is_published = true
		GROUP BY l.environment`, horizon)
	if err != nil {
		return nil, fmt.Errorf("labs.CountScheduledStartsByImage: %w", err)
	}
	for image, n := range module {
		if n > groupStarts[image] {
			groupStarts[image] = n
		}
	}
	return groupStarts, nil
}

func (r *Repo) imageCountQuery(ctx context.Context, sql string, args ...any) (map[string]int, error) {
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("labs.Repo.imageCountQuery: %w", err)
	}
	defer rows.Close()

	out := map[string]int{}
	for rows.Next() {
		var image string
		var n int
		if err := rows.Scan(&image, &n); err != nil {
			return nil, fmt.Errorf("labs.Repo.imageCountQuery: scan: %w", err)
		}
		out[image] = n
	}
	return out, rows.Err()
}

func (r *Repo) RecordWarmupSample(ctx context.Context, image string, seconds float64) error {
	if _, err := r.pool.Exec(ctx, `
		INSERT INTO lab_image_warmup_stats (image, ewma_seconds, samples, updated_at)
		VALUES ($1, $2, 1, now())
		ON CONFLICT (image) DO UPDATE
		SET ewma_seconds = lab_image_warmup_stats.ewma_seconds * (1 - $3) + $2 * $3,
		    samples      = lab_image_warmup_stats.samples + 1,
		    updated_at   = now()`,
		image, seconds, WarmupEWMAAlpha,
	); err != nil {
		return fmt.Errorf("labs.Repo.RecordWarmupSample: %w", err)
	}
	return nil
}

type StaleWarmContainer struct {
	ID          string
	ContainerID *string
	Status      string
	Kill        bool
}

func (r *Repo) ListStaleWarmContainers(ctx context.Context, stuckAfter time.Duration) ([]StaleWarmContainer, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT w.id, w.container_id, w.status,
		       (w.status IN ('ready','warming')) AS kill
		FROM lab_warm_containers w
		LEFT JOIN lab_sessions s ON s.id = w.session_id
		WHERE (w.status IN ('ready','warming')
		         AND NOT EXISTS (
		             SELECT 1 FROM lab_definitions l
		             WHERE l.environment = w.image
		               AND l.is_published = true
		               AND l.lab_type <> $2
		               AND l.published_version_id IS NOT NULL))
		   OR (w.status = 'claimed'
		         AND (s.id IS NULL OR s.status IN ('completed','expired','failed','terminated_abuse')))
		   OR (w.status = 'warming' AND w.created_at < now() - $1::interval)
		   OR (w.status = 'ready' AND w.created_at < now() - make_interval(secs => $3))
		LIMIT 100`,
		fmt.Sprintf("%d seconds", int(stuckAfter.Seconds())), LabTypeCode, int(warmReadyMaxAge.Seconds()),
	)
	if err != nil {
		return nil, fmt.Errorf("labs.Repo.ListStaleWarmContainers: %w", err)
	}
	defer rows.Close()

	var out []StaleWarmContainer
	for rows.Next() {
		var s StaleWarmContainer
		if err := rows.Scan(&s.ID, &s.ContainerID, &s.Status, &s.Kill); err != nil {
			return nil, fmt.Errorf("labs.Repo.ListStaleWarmContainers: scan: %w", err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *Repo) ListExcessReadyWarmContainers(ctx context.Context, image string, limit int) ([]StaleWarmContainer, error) {
	if limit <= 0 {
		return nil, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, container_id, status, true AS kill
		FROM lab_warm_containers
		WHERE image=$1 AND status='ready'
		ORDER BY created_at ASC
		LIMIT $2`,
		image, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("labs.Repo.ListExcessReadyWarmContainers: %w", err)
	}
	defer rows.Close()

	var out []StaleWarmContainer
	for rows.Next() {
		var s StaleWarmContainer
		if err := rows.Scan(&s.ID, &s.ContainerID, &s.Status, &s.Kill); err != nil {
			return nil, fmt.Errorf("labs.Repo.ListExcessReadyWarmContainers: scan: %w", err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *Repo) DeleteReadyWarmContainer(ctx context.Context, id string) (containerID *string, deleted bool, err error) {
	err = r.pool.QueryRow(ctx,
		`DELETE FROM lab_warm_containers WHERE id=$1 AND status='ready' RETURNING container_id`,
		id,
	).Scan(&containerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("labs.Repo.DeleteReadyWarmContainer: %w", err)
	}
	return containerID, true, nil
}

func (r *Repo) WarmContainerExists(ctx context.Context, id string) (bool, error) {
	var exists bool
	if err := r.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM lab_warm_containers WHERE id=$1)`, id,
	).Scan(&exists); err != nil {
		return false, fmt.Errorf("labs.Repo.WarmContainerExists: %w", err)
	}
	return exists, nil
}

type WarmPoolDecision struct {
	ID             string    `json:"id"`
	Image          string    `json:"image"`
	DecidedAt      time.Time `json:"decided_at"`
	Mode           string    `json:"mode"`
	Target         int       `json:"target"`
	PreviousTarget int       `json:"previous_target"`
	Inputs         []byte    `json:"inputs"`
	Reason         string    `json:"reason"`
}

func (r *Repo) InsertWarmPoolDecision(ctx context.Context, d WarmPoolDecision) error {
	if _, err := r.pool.Exec(ctx, `
		INSERT INTO lab_warm_pool_decisions (image, mode, target, previous_target, inputs, reason)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		d.Image, d.Mode, d.Target, d.PreviousTarget, d.Inputs, d.Reason,
	); err != nil {
		return fmt.Errorf("labs.Repo.InsertWarmPoolDecision: %w", err)
	}
	return nil
}

func (r *Repo) LatestWarmPoolDecisions(ctx context.Context) (map[string]WarmPoolDecision, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT ON (image)
		       id, image, decided_at, mode, target, previous_target, inputs, reason
		FROM lab_warm_pool_decisions
		ORDER BY image, decided_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("labs.Repo.LatestWarmPoolDecisions: %w", err)
	}
	defer rows.Close()

	out := map[string]WarmPoolDecision{}
	for rows.Next() {
		var d WarmPoolDecision
		if err := rows.Scan(&d.ID, &d.Image, &d.DecidedAt, &d.Mode, &d.Target, &d.PreviousTarget, &d.Inputs, &d.Reason); err != nil {
			return nil, fmt.Errorf("labs.Repo.LatestWarmPoolDecisions: scan: %w", err)
		}
		out[d.Image] = d
	}
	return out, rows.Err()
}

func (r *Repo) PruneWarmPoolDecisions(ctx context.Context, olderThan time.Duration) error {
	if _, err := r.pool.Exec(ctx,
		`DELETE FROM lab_warm_pool_decisions WHERE decided_at < $1`,
		time.Now().Add(-olderThan),
	); err != nil {
		return fmt.Errorf("labs.Repo.PruneWarmPoolDecisions: %w", err)
	}
	return nil
}
