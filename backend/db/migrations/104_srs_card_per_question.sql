UPDATE srs_items i SET question_id = NULL
  FROM (SELECT id, row_number() OVER (PARTITION BY user_id, question_id
               ORDER BY last_reviewed_at DESC NULLS LAST, created_at, id) AS n
          FROM srs_items WHERE question_id IS NOT NULL) d
 WHERE i.id = d.id AND d.n > 1;

CREATE UNIQUE INDEX IF NOT EXISTS idx_srs_items_question ON srs_items USING btree (user_id, question_id) WHERE question_id IS NOT NULL;
