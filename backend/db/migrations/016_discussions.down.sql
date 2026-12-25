DROP TABLE IF EXISTS public.discussion_subscriptions;
DROP TABLE IF EXISTS public.discussion_votes;
ALTER TABLE IF EXISTS public.discussion_threads DROP CONSTRAINT IF EXISTS discussion_threads_accepted_fkey;
DROP TABLE IF EXISTS public.discussion_replies;
DROP TABLE IF EXISTS public.discussion_threads;
