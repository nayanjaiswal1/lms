-- The day the streak last counted. It was inferred from xp_events, which missed a
-- first activity that wrote two events and never reset some broken streaks.
ALTER TABLE user_stats ADD COLUMN last_active_date date;

UPDATE user_stats s SET last_active_date = x.day
  FROM (SELECT user_id, max(created_at)::date AS day FROM xp_events GROUP BY user_id) x
 WHERE x.user_id = s.user_id;
