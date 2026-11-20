Add `.gitea/workflows/docs.yml` that runs on pushes to the branch `main`, but **only** when a file under `docs/` changed (use a `paths` filter). It has one job, `check-docs`, with a step that prints `docs changed`.

Then prove the filter works with two separate pushes after the workflow commit: first a commit that changes only `docs/guide.md`, then a commit that changes only `src/app.sh`. Push each commit on its own. The documentation commit must get a run, the source commit must not.
