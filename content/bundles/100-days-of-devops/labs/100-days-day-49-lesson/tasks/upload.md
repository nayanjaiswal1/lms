Add `.gitea/workflows/ci.yml` (on every push) with one job `test` that checks out the code, runs `./tests/run.sh unit` and then uploads the directory `report/` as an artifact named `test-report`.

The unit suite fails on purpose. The report is most needed exactly then, so the upload must still happen when the test step failed. Push and wait for the run: the job is red, but the artifact must exist.
