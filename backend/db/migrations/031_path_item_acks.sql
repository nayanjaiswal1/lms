-- Per-sheet confirmation of progress. Progress is stored once per problem (user_problem_progress) and is shared by
-- every sheet that lists it; a sheet only counts a problem as done once the user confirmed it there (path_item_acks).
-- Solved elsewhere without a confirmation shows as "solved in another sheet". Resetting a sheet deletes its rows.
CREATE TABLE path_item_acks (
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    path_id uuid NOT NULL REFERENCES paths(id) ON DELETE CASCADE,
    topic_tag text NOT NULL,
    acked_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, path_id, topic_tag)
);

-- Backfill: everyone who follows a sheet keeps what already shows as done there.
INSERT INTO path_item_acks (user_id, path_id, topic_tag)
SELECT DISTINCT up.user_id, up.path_id, si.topic_tag
  FROM user_paths up
  JOIN path_items si ON si.path_id = up.path_id
  JOIN user_problem_progress upp ON upp.topic_tag = si.topic_tag AND upp.user_id = up.user_id
 WHERE upp.status IN ('done', 'revisit')
ON CONFLICT DO NOTHING;
