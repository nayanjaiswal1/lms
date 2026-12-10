-- Short, AI-written observations about how this learner studies ("prefers examples
-- before theory"). Kept beside the computed patterns snapshot but never rewritten by
-- the patterns job.
ALTER TABLE user_learning_patterns ADD COLUMN IF NOT EXISTS notes jsonb DEFAULT '[]'::jsonb NOT NULL;
