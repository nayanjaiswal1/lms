Add `.gitea/workflows/info.yml`, which runs on every push and has one job `info` with an `env:` block at workflow level setting `DEPLOY_ENV: staging`, and these three steps (in this order):

1. a step named `context` printing exactly `ref=<ref> actor=<actor> env=<DEPLOY_ENV>` where the three values come from the **expressions** `github.ref`, `github.actor` and `env.DEPLOY_ENV` (do not type the values);
2. a step named `main-only` that prints `on main` and runs only when `github.ref` equals `refs/heads/main`;
3. a step named `pr-only` that prints `on pull request` and runs only when `github.event_name` equals `pull_request`.

Push to `main` and wait for the run: `context` and `main-only` succeed, `pr-only` is **skipped**.
