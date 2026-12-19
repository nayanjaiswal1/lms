-- migrate-lint: allow-destructive renames only (no data dropped); the user_problem_progress compat view covers old readers, and old pods hitting path_items.topic_tag error only until the rollout finishes
-- Paths + notebook merge, phase 1 (expand). See docs/paths-notebook-merge-plan.md.
-- user_problem_progress becomes user_topics, the one per-user, per-topic row both the path screens and the
-- notebook read. Nothing is dropped; the old name stays as a view until phase 5.

ALTER TABLE public.user_problem_progress RENAME TO user_topics;
ALTER TABLE public.user_topics RENAME COLUMN topic_tag TO topic_key;
ALTER TABLE public.user_topics RENAME COLUMN is_starred TO starred;
ALTER TABLE public.user_topics RENAME CONSTRAINT user_problem_progress_pkey TO user_topics_pkey;
ALTER TABLE public.user_topics RENAME CONSTRAINT user_problem_progress_user_id_fkey TO user_topics_user_id_fkey;
ALTER INDEX public.idx_user_problem_progress_user_solved RENAME TO idx_user_topics_user_solved;

ALTER TABLE public.user_topics
    ADD COLUMN subject text,
    ADD COLUMN updated_at timestamp with time zone DEFAULT now() NOT NULL;

-- One status vocabulary: the notebook enum. Path values map once: todo -> new, done -> known, revisit -> gap.
ALTER TABLE public.user_topics DROP CONSTRAINT user_problem_progress_status_check;
UPDATE public.user_topics
   SET status = CASE status WHEN 'todo' THEN 'new' WHEN 'done' THEN 'known' ELSE 'gap' END
 WHERE status IN ('todo', 'done', 'revisit');
ALTER TABLE public.user_topics ALTER COLUMN status SET DEFAULT 'new';
ALTER TABLE public.user_topics ADD CONSTRAINT user_topics_status_check CHECK ((status = ANY (ARRAY[
    'new'::text, 'learning'::text, 'gap'::text, 'stuck'::text, 'taught'::text, 'fixed'::text,
    'known'::text, 'mastered'::text, 'suppressed'::text])));

CREATE INDEX idx_user_topics_subject ON public.user_topics USING btree (user_id, subject) WHERE (subject IS NOT NULL);

-- Compat view under the old name for readers still on it during the rollout (old pods). Dropped in phase 5.
CREATE VIEW public.user_problem_progress AS
SELECT user_id, topic_key AS topic_tag, status, solved_at, notes, starred AS is_starred, no_revision
  FROM public.user_topics;

ALTER TABLE public.path_items RENAME COLUMN topic_tag TO topic_key;
ALTER INDEX public.idx_path_items_topic_tag RENAME TO idx_path_items_topic_key;
ALTER INDEX public.path_items_roadmap_tag_idx RENAME TO path_items_roadmap_key_idx;

-- A note written from a path or a question becomes a notebook block of kind 'note'.
ALTER TABLE public.concept_sections DROP CONSTRAINT concept_sections_kind_check;
ALTER TABLE public.concept_sections ADD CONSTRAINT concept_sections_kind_check CHECK ((kind = ANY (ARRAY[
    'explanation'::text, 'example'::text, 'gotcha'::text, 'qa'::text, 'problem'::text, 'session'::text, 'note'::text])));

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
  INSERT INTO path_items (path_id, title, topic_key, group_path, order_index)
  SELECT v_path, p_concept, p_concept, ARRAY[left(COALESCE(NULLIF(p_subject, ''), 'General'), 200)],
         COALESCE((SELECT max(order_index) + 1 FROM path_items WHERE path_id = v_path), 0)
   WHERE NOT EXISTS (SELECT 1 FROM path_items WHERE path_id = v_path AND topic_key = p_concept);
END
$$;

-- A note written from a path already belongs to that path's item: it must not also add the topic to
-- the user's "Learn with AI" path.
CREATE OR REPLACE FUNCTION public.learn_path_from_section() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
  IF NEW.source = 'path' THEN
    RETURN NEW;
  END IF;
  PERFORM learn_path_add(NEW.user_id, NEW.concept_key, NEW.subject);
  RETURN NEW;
END
$$;
