DROP TRIGGER IF EXISTS learn_path_section ON concept_sections;
DROP TRIGGER IF EXISTS learn_path_point ON user_concept_state;
DROP FUNCTION IF EXISTS learn_path_from_section();
DROP FUNCTION IF EXISTS learn_path_from_point();
DROP FUNCTION IF EXISTS learn_path_add(uuid, text, text);
