-- migrate-lint: allow-destructive drops the tutor memory table added in 098; summaries are regenerated from chat history
DROP TABLE IF EXISTS tutor_memory;
