package knowledge

import (
	"context"
	"fmt"
	"time"

	"github.com/mindforge/backend/internal/topics"
	"github.com/mindforge/backend/internal/usertz"
)

const (
	defaultDays = 14
	maxDays     = 60
)

type DayItem struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Title    string `json:"title"`
	Context  string `json:"context"`
	Subject  string `json:"subject"`
	Concept  string `json:"concept"`
	Slug     string `json:"slug"`
	Detail   string `json:"detail"`
	Body     string `json:"body"`
	Sub      string `json:"sub"`
	Editable bool   `json:"editable"`
}

type Day struct {
	Date  string    `json:"date"`
	Items []DayItem `json:"items"`
}

type DaysPage struct {
	Days       []Day  `json:"days"`
	NextBefore string `json:"next_before"`
}

type DaysFilter struct {
	Before  string
	Subject string
	Concept string
	Query   string
	Types   []string
	Limit   int
}

var dayItemTypes = map[string]bool{"note": true, "question": true, "task": true, "path": true, "course": true}

var defaultDayTypes = []string{"note", "question", "path", "course"}

func (f DaysFilter) normalize() (DaysFilter, error) {
	if f.Before != "" {
		if _, err := time.Parse(time.DateOnly, f.Before); err != nil {
			return f, fmt.Errorf("%w: before must be YYYY-MM-DD", ErrInvalid)
		}
	}
	if f.Limit <= 0 || f.Limit > maxDays {
		f.Limit = defaultDays
	}
	if len(f.Types) == 0 {
		f.Types = defaultDayTypes
	}
	for _, t := range f.Types {
		if !dayItemTypes[t] {
			return f, fmt.Errorf("%w: unknown type %q", ErrInvalid, t)
		}
	}
	return f, nil
}

func (s *Service) Days(ctx context.Context, userID string, f DaysFilter) (DaysPage, error) {
	f, err := f.normalize()
	if err != nil {
		return DaysPage{}, err
	}
	loc, err := usertz.Location(ctx, s.pool, userID)
	if err != nil {
		return DaysPage{}, fmt.Errorf("knowledge days: %w", err)
	}
	rows, err := s.pool.Query(ctx,
		`WITH s AS (
		   SELECT id::text AS id, 'note' AS type, title, subject AS context,
		          subject, concept_key AS concept, '' AS slug, left(body, 800) AS detail, body, concept_key AS sub,
		          source = 'journal' AS editable, created_at AS ts,
		          COALESCE(entry_date, (created_at AT TIME ZONE $2)::date) AS d
		     FROM concept_sections WHERE user_id = $1 AND 'note' = ANY($5)
		   UNION ALL
		   SELECT COALESCE(q.id::text, st.concept_key || '/' || st.point_key), 'question', COALESCE(q.title, st.label),
		          st.cluster_key, st.cluster_key, st.concept_key, '', COALESCE(left(q.answer, 800), ''), '', st.concept_key, false,
		          pt.ts, (pt.ts AT TIME ZONE $2)::date
		     FROM user_concept_state st
		     LEFT JOIN learning_questions q ON q.user_id = st.user_id AND q.concept_key = st.concept_key AND q.point_key = st.point_key
		     CROSS JOIN LATERAL (SELECT LEAST(COALESCE(q.created_at, st.updated_at), st.last_seen_at) AS ts) pt
		    WHERE st.user_id = $1 AND st.status <> 'suppressed' AND 'question' = ANY($5)
		   UNION ALL
		   SELECT t.id::text, 'task', t.title, 'Tasks', 'Task', COALESCE(NULLIF(t.category, ''), 'Completed'), '', '', '',
		          COALESCE(NULLIF(t.category, ''), 'Completed'), false, t.completed_at, (t.completed_at AT TIME ZONE $2)::date
		     FROM tasks t WHERE t.user_id = $1 AND t.status = 'done' AND t.completed_at IS NOT NULL AND 'task' = ANY($5)
		   UNION ALL
		   SELECT pi.path_id::text || ':' || ut.topic_key, 'path',
		          pi.title, p.name, '', '', p.slug,
		          COALESCE(left(pi.description, 800), ''), '', COALESCE(array_to_string(pi.group_path, ' / '), ''),
		          false, ut.solved_at, (ut.solved_at AT TIME ZONE $2)::date
		     FROM user_topics ut
		     JOIN LATERAL (SELECT si.path_id, si.title, si.description, si.group_path
		                     FROM path_items si JOIN user_paths up ON up.path_id = si.path_id AND up.user_id = ut.user_id
		                    WHERE si.topic_key = ut.topic_key ORDER BY up.added_at, si.path_id LIMIT 1) pi ON true
		     JOIN paths p ON p.id = pi.path_id
		    WHERE ut.user_id = $1 AND ut.solved_at IS NOT NULL AND `+topics.DoneSQL("ut")+` AND 'path' = ANY($5)
		   UNION ALL
		   SELECT mp.id::text, 'course', m.title, c.title, '', '', c.slug, COALESCE(left(m.content_body, 800), ''), '',
		          COALESCE(cs.title, ''), false, mp.completed_at, (mp.completed_at AT TIME ZONE $2)::date
		     FROM module_progress mp
		     JOIN course_modules m ON m.id = mp.module_id
		     JOIN courses c ON c.id = mp.course_id
		     LEFT JOIN course_sections cs ON cs.id = m.section_id
		    WHERE mp.user_id = $1 AND mp.status = 'completed' AND mp.completed_at IS NOT NULL AND 'course' = ANY($5)),
		 f AS (SELECT * FROM s
		        WHERE (NULLIF($3, '') IS NULL OR d < $3::date)
		          AND (NULLIF($6, '') IS NULL OR subject = $6)
		          AND (NULLIF($7, '') IS NULL OR concept = $7)
		          AND (NULLIF($8, '') IS NULL OR title ILIKE '%' || $8 || '%' OR body ILIKE '%' || $8 || '%')),
		 days AS (SELECT DISTINCT d FROM f ORDER BY d DESC LIMIT $4)
		 SELECT f.d, f.id, f.type, f.title, f.context, f.subject, f.concept, f.slug, f.detail, f.body, f.sub, f.editable
		   FROM f JOIN days USING (d)
		  ORDER BY f.d DESC, f.ts DESC, f.id`,
		userID, loc.String(), f.Before, f.Limit+1, f.Types, f.Subject, f.Concept, f.Query)
	if err != nil {
		return DaysPage{}, fmt.Errorf("knowledge days: %w", err)
	}
	defer rows.Close()

	out := DaysPage{Days: []Day{}}
	for rows.Next() {
		var d time.Time
		var it DayItem
		if err := rows.Scan(&d, &it.ID, &it.Type, &it.Title, &it.Context, &it.Subject, &it.Concept, &it.Slug, &it.Detail, &it.Body, &it.Sub, &it.Editable); err != nil {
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
	if len(out.Days) > f.Limit {
		out.Days = out.Days[:f.Limit]
		out.NextBefore = out.Days[f.Limit-1].Date
	}
	return out, nil
}
