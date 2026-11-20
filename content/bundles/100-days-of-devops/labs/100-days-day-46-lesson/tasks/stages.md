Rebuild `.gitea/workflows/ci.yml` as three jobs that run in order: `lint` runs `make lint`, `test` runs `make test`, `build` runs `make build`. Each job checks the code out itself. `test` must wait for `lint` and `build` must wait for `test`, so a failing stage stops the later ones.

Push it and wait for the run. The bug is still there, so you should see `lint` pass, `test` fail and `build` **skipped**.
