CREATE OR REPLACE FUNCTION learn_path_add(p_user uuid, p_concept text, p_subject text) RETURNS void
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

CREATE OR REPLACE FUNCTION learn_path_from_section() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
  PERFORM learn_path_add(NEW.user_id, NEW.concept_key, NEW.subject);
  RETURN NEW;
END
$$;

CREATE OR REPLACE FUNCTION learn_path_from_point() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
  PERFORM learn_path_add(NEW.user_id, NEW.concept_key, NEW.cluster_key);
  RETURN NEW;
END
$$;

DROP TRIGGER IF EXISTS learn_path_section ON concept_sections;
CREATE TRIGGER learn_path_section AFTER INSERT ON concept_sections FOR EACH ROW EXECUTE FUNCTION learn_path_from_section();

DROP TRIGGER IF EXISTS learn_path_point ON user_concept_state;
CREATE TRIGGER learn_path_point AFTER INSERT ON user_concept_state FOR EACH ROW EXECUTE FUNCTION learn_path_from_point();

SELECT learn_path_add(c.user_id, c.concept_key, c.subject)
  FROM (SELECT DISTINCT ON (user_id, concept_key) user_id, concept_key, subject
          FROM (SELECT user_id, concept_key, cluster_key AS subject, 0 AS rank FROM user_concept_state
                UNION ALL
                SELECT user_id, concept_key, subject, 1 FROM concept_sections) x
         ORDER BY user_id, concept_key, rank) c;
