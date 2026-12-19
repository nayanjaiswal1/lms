CREATE OR REPLACE FUNCTION public.learn_path_from_section() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
  PERFORM learn_path_add(NEW.user_id, NEW.concept_key, NEW.subject);
  RETURN NEW;
END
$$;

CREATE OR REPLACE FUNCTION public.learn_path_add(p_user uuid, p_concept text, p_subject text) RETURNS void
    LANGUAGE plpgsql
    AS $$
DECLARE
  v_slug text := 'learn-with-ai-' || replace(p_user::text, '-', '');
  v_path uuid;
BEGIN
  IF p_concept IS NULL OR p_concept = '' THEN
    RETURN;
  END IF;
  PERFORM pg_advisory_xact_lock(hashtext(v_slug));
  SELECT id INTO v_path FROM paths WHERE slug = v_slug;
  IF v_path IS NULL THEN
    INSERT INTO paths (name, slug, description, category, is_system, created_by, icon)
    VALUES ('Learn with AI', v_slug, 'Everything you learn with AI, grouped by subject.', 'learn-with-ai', false, p_user, 'sparkles')
    RETURNING id INTO v_path;
  END IF;
  INSERT INTO user_paths (user_id, path_id, role) VALUES (p_user, v_path, 'owner') ON CONFLICT DO NOTHING;
  INSERT INTO path_items (path_id, title, topic_tag, group_path, order_index)
  SELECT v_path, p_concept, p_concept, ARRAY[left(COALESCE(NULLIF(p_subject, ''), 'General'), 200)],
         COALESCE((SELECT max(order_index) + 1 FROM path_items WHERE path_id = v_path), 0)
   WHERE NOT EXISTS (SELECT 1 FROM path_items WHERE path_id = v_path AND topic_tag = p_concept);
END
$$;

UPDATE public.concept_sections SET kind = 'explanation' WHERE kind = 'note';
ALTER TABLE public.concept_sections DROP CONSTRAINT concept_sections_kind_check;
ALTER TABLE public.concept_sections ADD CONSTRAINT concept_sections_kind_check CHECK ((kind = ANY (ARRAY[
    'explanation'::text, 'example'::text, 'gotcha'::text, 'qa'::text, 'problem'::text, 'session'::text])));

ALTER INDEX public.path_items_roadmap_key_idx RENAME TO path_items_roadmap_tag_idx;
ALTER INDEX public.idx_path_items_topic_key RENAME TO idx_path_items_topic_tag;
ALTER TABLE public.path_items RENAME COLUMN topic_key TO topic_tag;

DROP VIEW public.user_problem_progress;
DROP INDEX public.idx_user_topics_subject;

ALTER TABLE public.user_topics DROP CONSTRAINT user_topics_status_check;
UPDATE public.user_topics
   SET status = CASE WHEN status IN ('taught', 'fixed', 'known', 'mastered') THEN 'done'
                     WHEN status = 'gap' THEN 'revisit' ELSE 'todo' END;
ALTER TABLE public.user_topics ALTER COLUMN status SET DEFAULT 'todo';
ALTER TABLE public.user_topics ADD CONSTRAINT user_problem_progress_status_check
    CHECK ((status = ANY (ARRAY['todo'::text, 'done'::text, 'revisit'::text])));

ALTER TABLE public.user_topics DROP COLUMN updated_at, DROP COLUMN subject;
ALTER INDEX public.idx_user_topics_user_solved RENAME TO idx_user_problem_progress_user_solved;
ALTER TABLE public.user_topics RENAME CONSTRAINT user_topics_user_id_fkey TO user_problem_progress_user_id_fkey;
ALTER TABLE public.user_topics RENAME CONSTRAINT user_topics_pkey TO user_problem_progress_pkey;
ALTER TABLE public.user_topics RENAME COLUMN starred TO is_starred;
ALTER TABLE public.user_topics RENAME COLUMN topic_key TO topic_tag;
ALTER TABLE public.user_topics RENAME TO user_problem_progress;
