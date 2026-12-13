-- Module and course XP is deduplicated by ref_key (migration 080). Give the awards already paid the same key, so a
-- module completed again after this deploy does not pay twice. The oldest event per user and thing gets the key; an
-- earlier duplicate payout keeps a NULL key, so the unique index cannot fail on old data.
UPDATE xp_events e SET ref_key = e.reason || ':' || e.reference_id::text
  FROM (SELECT id, row_number() OVER (PARTITION BY user_id, reason, reference_id ORDER BY created_at, id) AS rn
          FROM xp_events
         WHERE reason IN ('module_completed', 'course_completed') AND reference_id IS NOT NULL AND ref_key IS NULL) d
 WHERE e.id = d.id AND d.rn = 1;
