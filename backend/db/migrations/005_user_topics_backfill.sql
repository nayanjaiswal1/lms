-- Paths + notebook merge, phase 2 (backfill). Idempotent: every statement skips rows already moved.
-- Path notes (user_topics.notes, TipTap JSON) are converted to markdown by the topics.notes_backfill job,
-- which needs the Go converter. Problem srs_items stay: they are keyed by topic_key already (see the plan).

-- Done is per topic: a sheet confirmation becomes the topic's own status.
INSERT INTO public.user_topics (user_id, topic_key, status, solved_at)
SELECT user_id, topic_tag, 'known', min(acked_at)
  FROM public.path_item_acks
 GROUP BY user_id, topic_tag
ON CONFLICT (user_id, topic_key) DO UPDATE
   SET status = CASE WHEN user_topics.status IN ('new', 'learning') THEN 'known' ELSE user_topics.status END,
       solved_at = COALESCE(user_topics.solved_at, EXCLUDED.solved_at)
 WHERE user_topics.status IN ('new', 'learning') OR user_topics.solved_at IS NULL;

-- Subject lives once on the topic: the most recent section wins, then the first point's cluster.
INSERT INTO public.user_topics (user_id, topic_key, subject)
SELECT DISTINCT ON (user_id, concept_key) user_id, concept_key, subject
  FROM public.concept_sections
 ORDER BY user_id, concept_key, updated_at DESC, created_at DESC
ON CONFLICT (user_id, topic_key) DO UPDATE SET subject = EXCLUDED.subject
 WHERE user_topics.subject IS NULL;

INSERT INTO public.user_topics (user_id, topic_key, subject)
SELECT DISTINCT ON (user_id, concept_key) user_id, concept_key, cluster_key
  FROM public.user_concept_state
 ORDER BY user_id, concept_key, ref
ON CONFLICT (user_id, topic_key) DO UPDATE SET subject = EXCLUDED.subject
 WHERE user_topics.subject IS NULL;

-- Topic status from its points, for topics the path side never touched (same rule as topics.SyncFromPoints).
UPDATE public.user_topics t
   SET status = d.status,
       solved_at = CASE WHEN d.status IN ('taught', 'fixed', 'known', 'mastered') THEN COALESCE(t.solved_at, d.seen) ELSE t.solved_at END
  FROM (SELECT user_id, concept_key, max(last_seen_at) AS seen,
               CASE
                 WHEN bool_or(status = 'stuck') THEN 'stuck'
                 WHEN bool_or(status = 'gap') THEN 'gap'
                 WHEN bool_and(status = 'mastered') THEN 'mastered'
                 WHEN bool_and(status IN ('taught', 'fixed', 'known', 'mastered')) THEN 'known'
                 WHEN bool_or(status <> 'new') THEN 'learning'
               END AS status
          FROM public.user_concept_state
         WHERE status <> 'suppressed'
         GROUP BY user_id, concept_key) d
 WHERE t.user_id = d.user_id AND t.topic_key = d.concept_key AND t.status = 'new' AND d.status IS NOT NULL;

-- A question's notes become a 'note' block on its topic page, linked to the question.
INSERT INTO public.concept_sections (user_id, subject, concept_key, kind, title, body, fingerprint, source, position, created_at, updated_at)
SELECT q.user_id,
       COALESCE(NULLIF(t.subject, ''), 'General'),
       q.concept_key, 'note', left(q.title, 120), btrim(q.notes), 'question-note:' || q.id::text, 'question',
       COALESCE((SELECT max(s.position) + 1 FROM public.concept_sections s WHERE s.user_id = q.user_id AND s.concept_key = q.concept_key), 0),
       q.created_at, q.updated_at
  FROM public.learning_questions q
  LEFT JOIN public.user_topics t ON t.user_id = q.user_id AND t.topic_key = q.concept_key
 WHERE btrim(q.notes) <> ''
ON CONFLICT (user_id, concept_key, fingerprint) DO NOTHING;

INSERT INTO public.concept_links (user_id, concept_key, ref_type, ref_id, source)
SELECT user_id, concept_key, 'question', id, 'backfill'
  FROM public.learning_questions
 WHERE btrim(notes) <> ''
ON CONFLICT DO NOTHING;
