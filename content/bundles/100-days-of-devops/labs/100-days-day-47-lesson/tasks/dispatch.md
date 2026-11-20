Add `.gitea/workflows/deploy.yml` with the trigger `workflow_dispatch` and two inputs: `target` (type `choice`, options `staging` and `prod`, default `staging`) and `dry_run` (type `boolean`, default `false`). One job `deploy` has a step that prints `deploy target=<target> dry_run=<dry_run>` using the `inputs` context.

Push it, then start a **manual run** on `main` with `target=prod` and `dry_run=true` through the Gitea API (see the hints) and wait for it to finish.
