Write `deploy/canary.sh` (executable). Usage: `ROOT=<dir> deploy/canary.sh VERSION`. The stable version runs on the server `stable`; the new one goes on the server `canary`.

1. `deploy_to canary VERSION`.
2. For each weight `10`, `50`, `100` in that order: write `$ROOT/weights` as the two lines `stable=<100-weight>` and `canary=<weight>`, append `canary=<weight>` to `$ROOT/weights.log`, then read the error rate (a percentage, one number) from `$ROOT/metrics/error_rate_<weight>`. If it is **above 2**, restore `weights` to `stable=100` / `canary=0`, append `canary=0` to `weights.log`, and exit 1.
3. After all steps passed: `deploy_to stable VERSION`, restore `weights` to `stable=100` / `canary=0` and append `promote` to `weights.log`.

Commit and push the script.
