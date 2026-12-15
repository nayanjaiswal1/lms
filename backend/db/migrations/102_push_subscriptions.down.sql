-- migrate-lint: allow-destructive removes web push subscriptions added in 102
DROP TABLE IF EXISTS push_subscriptions;
