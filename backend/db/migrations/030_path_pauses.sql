-- Progress-gated path day: the day a user is on is stored (current_day_offset, started on current_day_since;
-- NULL = started_on) and moves forward only when the day's items are done. Gaps are logged in path_pauses.
ALTER TABLE user_paths
    ADD COLUMN current_day_offset integer NOT NULL DEFAULT 0 CHECK (current_day_offset BETWEEN 0 AND 1096),
    ADD COLUMN current_day_since date;

CREATE TABLE path_pauses (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    path_id uuid NOT NULL REFERENCES paths(id) ON DELETE CASCADE,
    day_offset integer NOT NULL,
    paused_on date NOT NULL,
    resumed_on date NOT NULL CHECK (resumed_on > paused_on),
    items_open integer NOT NULL CHECK (items_open >= 0),
    how text NOT NULL CHECK (how IN ('completed', 'moved_on', 'restarted', 'backfill')),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, path_id, day_offset, paused_on)
);

-- Backfill: park everyone who was behind on their first unfinished day, as of today, and log the gap so far.
WITH state AS (
    SELECT up.user_id, up.path_id, up.started_on,
           GREATEST(CURRENT_DATE - up.started_on, 0) AS elapsed,
           fo.first_open,
           (SELECT MAX(day_offset) + 1 FROM path_items WHERE path_id = up.path_id AND day_offset IS NOT NULL) AS past_last,
           (SELECT COUNT(*) FROM path_items si
              LEFT JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = up.user_id
             WHERE si.path_id = up.path_id AND si.day_offset = fo.first_open
               AND COALESCE(upp.status, 'todo') NOT IN ('done', 'revisit')) AS items_open
      FROM user_paths up
      CROSS JOIN LATERAL (
          SELECT MIN(si.day_offset) AS first_open
            FROM path_items si
            LEFT JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = up.user_id
           WHERE si.path_id = up.path_id AND si.day_offset IS NOT NULL
             AND COALESCE(upp.status, 'todo') NOT IN ('done', 'revisit')) fo
     WHERE up.started_on IS NOT NULL
),
moved AS (
    UPDATE user_paths up
       SET current_day_offset = LEAST(s.elapsed, COALESCE(s.first_open, s.past_last, 0), 1096),
           current_day_since = GREATEST(up.started_on, CURRENT_DATE)
      FROM state s
     WHERE up.user_id = s.user_id AND up.path_id = s.path_id
    RETURNING up.user_id
)
INSERT INTO path_pauses (user_id, path_id, day_offset, paused_on, resumed_on, items_open, how)
SELECT user_id, path_id, first_open, started_on + first_open + 1, CURRENT_DATE, items_open, 'backfill'
  FROM state
 WHERE first_open IS NOT NULL AND first_open + 1 < elapsed;
