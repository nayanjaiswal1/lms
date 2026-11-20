`tests.yml` is **green**, but the tests fail: look at `ci-logs broken-pipe unit`. The step pipes the test output through `tee`, and a shell pipeline reports the status of its *last* command, so the failure is lost.

1. Make the job honour failures: use `set -o pipefail` for the shell of that step (or `defaults.run.shell: bash -eo pipefail {0}` for the workflow). The run turns red.
2. Fix the bug in `lib.sh` that the tests found. Do not change `run-tests.sh`.

Push and wait: the run is green, the log shows `PASS double` and `0 failed`.
