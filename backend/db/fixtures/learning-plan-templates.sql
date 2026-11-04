-- Day-by-day learning plan templates (system paths, public, platform author). A student follows one from a start
-- date; each item lands day_offset days later and carries a cue, minutes and a free-text skill tag in metadata.
-- The first is a subject-neutral 7-day template to copy; the second is a worked English example of the same shape.
-- Idempotent: fixed ids, upserted, so student progress on items is never orphaned.

INSERT INTO paths (id, name, slug, description, category, is_system, created_by, org_id, is_public, kind,
  mode, status, goal_description, skill_level, timeframe_weeks, icon, duration_days)
VALUES
('00000000-0000-0000-0000-000000007101', 'Learning plan template: 7 days', 'learning-plan-template-7-day', NULL, NULL, false,
 '00000000-0000-0000-0000-000000000012', '00000000-0000-0000-0000-000000000001', true, 'roadmap', 'defined', 'active',
 'A neutral one-week plan for any subject: learn, practise, recall, review. Subscribe, set a start date, then rename the items to your topic.',
 'beginner', '1', 'calendar', 7),
('00000000-0000-0000-0000-000000007102', 'English speaking practice: 7 days', 'english-speaking-practice-7-day', NULL, NULL, false,
 '00000000-0000-0000-0000-000000000012', '00000000-0000-0000-0000-000000000001', true, 'roadmap', 'defined', 'active',
 'A worked example of the day-by-day template for English: vocabulary, grammar, listening, speaking and review, about 30 minutes a day.',
 'beginner', '1', 'calendar', 7)
ON CONFLICT (id) DO UPDATE SET
  name = EXCLUDED.name, slug = EXCLUDED.slug, goal_description = EXCLUDED.goal_description,
  icon = EXCLUDED.icon, duration_days = EXCLUDED.duration_days, updated_at = now();

INSERT INTO path_items (id, path_id, title, topic_tag, order_index, metadata, group_path, description, item_type,
  estimated_minutes, day_offset, cue_text)
VALUES
('00000000-0000-0000-0000-000000007201', '00000000-0000-0000-0000-000000007101', 'Read the overview', 'rm:00000000-0000-0000-0000-000000007201', 0, '{"skill":"reading"}'::jsonb, '{"Week 1"}'::text[], 'Skim the whole topic once to see its shape.', 'reading', 30, 0, 'After breakfast, at your desk'),
('00000000-0000-0000-0000-000000007202', '00000000-0000-0000-0000-000000007101', 'Learn the first core idea', 'rm:00000000-0000-0000-0000-000000007202', 1, '{"skill":"concepts"}'::jsonb, '{"Week 1"}'::text[], 'Pick one idea and explain it in your own words.', 'reading', 30, 1, 'After breakfast, at your desk'),
('00000000-0000-0000-0000-000000007203', '00000000-0000-0000-0000-000000007101', 'Practise the first idea', 'rm:00000000-0000-0000-0000-000000007203', 2, '{"skill":"practice"}'::jsonb, '{"Week 1"}'::text[], 'Do three small exercises on the first idea.', 'project', 30, 2, 'After breakfast, at your desk'),
('00000000-0000-0000-0000-000000007204', '00000000-0000-0000-0000-000000007101', 'Learn the second core idea', 'rm:00000000-0000-0000-0000-000000007204', 3, '{"skill":"concepts"}'::jsonb, '{"Week 1"}'::text[], 'Pick the next idea and explain it in your own words.', 'reading', 30, 3, 'After breakfast, at your desk'),
('00000000-0000-0000-0000-000000007205', '00000000-0000-0000-0000-000000007101', 'Practise the second idea', 'rm:00000000-0000-0000-0000-000000007205', 4, '{"skill":"practice"}'::jsonb, '{"Week 1"}'::text[], 'Do three small exercises on the second idea.', 'project', 30, 4, 'After breakfast, at your desk'),
('00000000-0000-0000-0000-000000007206', '00000000-0000-0000-0000-000000007101', 'Recall without notes', 'rm:00000000-0000-0000-0000-000000007206', 5, '{"skill":"recall"}'::jsonb, '{"Week 1"}'::text[], 'Write down everything you remember, then check the gaps.', 'project', 20, 5, 'Before dinner'),
('00000000-0000-0000-0000-000000007207', '00000000-0000-0000-0000-000000007101', 'Review the week and set the next step', 'rm:00000000-0000-0000-0000-000000007207', 6, '{"skill":"review"}'::jsonb, '{"Week 1"}'::text[], 'Re-read your notes, pick what to repeat, and plan next week.', 'project', 20, 6, 'Sunday evening'),

('00000000-0000-0000-0000-000000007211', '00000000-0000-0000-0000-000000007102', 'Ten everyday words', 'rm:00000000-0000-0000-0000-000000007211', 0, '{"skill":"vocabulary"}'::jsonb, '{"Week 1"}'::text[], 'Learn ten common words and say each in a sentence about your day.', 'reading', 30, 0, 'With your morning tea'),
('00000000-0000-0000-0000-000000007212', '00000000-0000-0000-0000-000000007102', 'Present simple vs present continuous', 'rm:00000000-0000-0000-0000-000000007212', 1, '{"skill":"grammar"}'::jsonb, '{"Week 1"}'::text[], 'Read the rule, then write five sentences using each tense.', 'reading', 30, 1, 'With your morning tea'),
('00000000-0000-0000-0000-000000007213', '00000000-0000-0000-0000-000000007102', 'Listen to a short clip and note five words', 'rm:00000000-0000-0000-0000-000000007213', 2, '{"skill":"listening"}'::jsonb, '{"Week 1"}'::text[], 'Pick a two-minute clip, listen twice, and write five words you caught.', 'reading', 30, 2, 'On your commute'),
('00000000-0000-0000-0000-000000007214', '00000000-0000-0000-0000-000000007102', 'Speak for one minute about your day', 'rm:00000000-0000-0000-0000-000000007214', 3, '{"skill":"speaking"}'::jsonb, '{"Week 1"}'::text[], 'Record yourself, play it back, and note one thing to fix.', 'project', 30, 3, 'Before dinner'),
('00000000-0000-0000-0000-000000007215', '00000000-0000-0000-0000-000000007102', 'Past simple: regular and irregular verbs', 'rm:00000000-0000-0000-0000-000000007215', 4, '{"skill":"grammar"}'::jsonb, '{"Week 1"}'::text[], 'Learn eight irregular verbs and use each in a sentence about yesterday.', 'reading', 30, 4, 'With your morning tea'),
('00000000-0000-0000-0000-000000007216', '00000000-0000-0000-0000-000000007102', 'Retell a clip in your own words', 'rm:00000000-0000-0000-0000-000000007216', 5, '{"skill":"speaking"}'::jsonb, '{"Week 1"}'::text[], 'Listen to a new clip once, then retell it aloud without notes.', 'project', 30, 5, 'Before dinner'),
('00000000-0000-0000-0000-000000007217', '00000000-0000-0000-0000-000000007102', 'Review the week', 'rm:00000000-0000-0000-0000-000000007217', 6, '{"skill":"review"}'::jsonb, '{"Week 1"}'::text[], 'Revisit your words and corrections, and choose what to repeat next week.', 'project', 20, 6, 'Sunday evening')
ON CONFLICT (id) DO UPDATE SET
  title = EXCLUDED.title, topic_tag = EXCLUDED.topic_tag, order_index = EXCLUDED.order_index,
  metadata = EXCLUDED.metadata, group_path = EXCLUDED.group_path, description = EXCLUDED.description,
  item_type = EXCLUDED.item_type, estimated_minutes = EXCLUDED.estimated_minutes,
  day_offset = EXCLUDED.day_offset, cue_text = EXCLUDED.cue_text;
