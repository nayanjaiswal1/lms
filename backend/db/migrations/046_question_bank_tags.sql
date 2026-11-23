-- Concept tags for a bank's questions: a jsonb array parallel to questions,
-- each element {concept, point, level}. Lets a question be tied to a knowledge
-- point and lets selection skip what a user has already seen.
ALTER TABLE practice_question_bank ADD COLUMN tags jsonb DEFAULT '[]'::jsonb NOT NULL;
