The repository `shop-api` (in `/home/labuser/work/day-46/shop-api`, remote on the lab Gitea) has a `Makefile` with `lint`, `test` and `build` targets, but no pipeline yet.

Add the workflow file `.gitea/workflows/ci.yml`: it runs on every push, checks the code out and runs `make test` in a step. Commit and push it to `main`.

The seeded code contains a bug, so the first pipeline run is expected to be **red**. That is the point: the pipeline has to run the repository's real tests and report their failure. Do not fix the bug yet.
