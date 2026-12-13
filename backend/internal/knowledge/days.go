package knowledge

import (
	"context"
	"fmt"
	"time"

	"github.com/mindforge/backend/internal/usertz"
)

const (
	defaultDays = 14
	maxDays     = 60
)

type DayItem struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Title   string `json:"title"`
	Context string `json:"context"`
	Subject string `json:"subject"`
	Concept string `json:"concept"`
	Slug    string `json:"slug"`
	Detail  string `json:"detail"`
	Sub     string `json:"sub"`
}

type Day struct {
	Date  string    `json:"date"`
	Items []DayItem `json:"items"`
}

type DaysPage struct {
	Days       []Day  `json:"days"`
	NextBefore string `json:"next_before"`
}

func (s *Service) Days(ctx context.Context, userID, before string, limit int) (DaysPage, error) {
	if before != "" {
		if _, err := time.Parse(time.DateOnly, before); err != nil {
			return DaysPage{}, fmt.Errorf("%w: before must be YYYY-MM-DD", ErrInvalid)
		}
	}
	if limit <= 0 || limit > maxDays {
		limit = defaultDays
	}
	loc, err := usertz.Location(ctx, s.pool, userID)
	if err != nil {
		return DaysPage{}, fmt.Errorf("knowledge days: %w", err)
	}
	rows, err := s.pool.Query(ctx,
		`WITH s AS (
		   SELECT id::text AS id, 'note' AS type, title, subject AS context,
		          subject, concept_key AS concept, '' AS slug, left(body, 800) AS detail, concept_key AS sub, created_at AS ts,
		          COALESCE(entry_date, (created_at AT TIME ZONE $2)::date) AS d
		     FROM concept_sections WHERE user_id = $1
		      AND (NULLIF($3, '') IS NULL OR COALESCE(entry_date, (created_at AT TIME ZONE $2)::date) < $3::date)
		   UNION ALL
		   SELECT a.path_id::text || ':' || a.topic_tag, 'path',
		          COALESCE((SELECT pi.title FROM path_items pi WHERE pi.path_id = a.path_id AND pi.topic_tag = a.topic_tag LIMIT 1), a.topic_tag),
		          p.name, '', '', p.slug,
		          COALESCE((SELECT left(pi.description, 800) FROM path_items pi WHERE pi.path_id = a.path_id AND pi.topic_tag = a.topic_tag LIMIT 1), ''), COALESCE((SELECT array_to_string(pi.group_path, ' / ') FROM path_items pi WHERE pi.path_id = a.path_id AND pi.topic_tag = a.topic_tag LIMIT 1), ''), a.acked_at, (a.acked_at AT TIME ZONE $2)::date
		     FROM path_item_acks a JOIN paths p ON p.id = a.path_id WHERE a.user_id = $1
		      AND (NULLIF($3, '') IS NULL OR (a.acked_at AT TIME ZONE $2)::date < $3::date)
		   UNION ALL
		   SELECT mp.id::text, 'course', m.title, c.title, '', '', c.slug, COALESCE(left(m.content_body, 800), ''), COALESCE(cs.title, ''), mp.completed_at, (mp.completed_at AT TIME ZONE $2)::date
		     FROM module_progress mp
		     JOIN course_modules m ON m.id = mp.module_id
		     JOIN courses c ON c.id = mp.course_id
		     LEFT JOIN course_sections cs ON cs.id = m.section_id
		    WHERE mp.user_id = $1 AND mp.status = 'completed' AND mp.completed_at IS NOT NULL
		      AND (NULLIF($3, '') IS NULL OR (mp.completed_at AT TIME ZONE $2)::date < $3::date)),
		 days AS (SELECT DISTINCT d FROM s ORDER BY d DESC LIMIT $4)
		 SELECT s.d, s.id, s.type, s.title, s.context, s.subject, s.concept, s.slug, s.detail, s.sub
		   FROM s JOIN days USING (d)
		  ORDER BY s.d DESC, s.ts DESC, s.id`,
		userID, loc.String(), before, limit+1)
	if err != nil {
		return DaysPage{}, fmt.Errorf("knowledge days: %w", err)
	}
	defer rows.Close()

	out := DaysPage{Days: []Day{}}
	for rows.Next() {
		var d time.Time
		var it DayItem
		if err := rows.Scan(&d, &it.ID, &it.Type, &it.Title, &it.Context, &it.Subject, &it.Concept, &it.Slug, &it.Detail, &it.Sub); err != nil {
			return DaysPage{}, fmt.Errorf("knowledge days: scan: %w", err)
		}
		date := d.Format(time.DateOnly)
		if n := len(out.Days); n == 0 || out.Days[n-1].Date != date {
			out.Days = append(out.Days, Day{Date: date, Items: []DayItem{}})
		}
		out.Days[len(out.Days)-1].Items = append(out.Days[len(out.Days)-1].Items, it)
	}
	if err := rows.Err(); err != nil {
		return DaysPage{}, fmt.Errorf("knowledge days: %w", err)
	}
	if len(out.Days) > limit {
		out.Days = out.Days[:limit]
		out.NextBefore = out.Days[limit-1].Date
	}
	return out, nil
}
