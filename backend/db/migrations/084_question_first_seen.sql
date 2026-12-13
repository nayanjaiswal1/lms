-- A question saved for a point the student had already practised (a bulk save or
-- re-import) took the save time as created_at, so it read as created after it was
-- last seen and every such question counted as added this week. Its creation is
-- now the point's first recorded attempt when that is earlier.

UPDATE learning_questions q
   SET created_at = f.first_at
  FROM (SELECT user_id, concept_key, point_key, min(occurred_at) AS first_at
          FROM concept_attempts
         WHERE voided_at IS NULL
         GROUP BY user_id, concept_key, point_key) f
 WHERE f.user_id = q.user_id AND f.concept_key = q.concept_key AND f.point_key = q.point_key
   AND f.first_at < q.created_at;
