-- migrate-lint: allow-destructive paths-notebook merge phase 5 (contract): every reader moved to user_topics and concept_sections note blocks in phase 3, and the deploy takes a DB backup first
-- See docs/paths-notebook-merge-plan.md.
DROP VIEW public.user_problem_progress;
DROP TABLE public.path_item_acks;
ALTER TABLE public.user_topics DROP COLUMN notes;
ALTER TABLE public.learning_questions DROP COLUMN notes;
