Cost control for the evening: stop all instances that carry the tag `Env=dev` (the seeded `svc-1` and `svc-2`, and your `web-1`). The instances tagged `Env=prod` must keep running.

Select the instances with a tag filter in a command, do not stop them one id at a time by guesswork: the check requires every `Env=dev` instance to be `stopped` and every `Env=prod` instance to be `running`.
