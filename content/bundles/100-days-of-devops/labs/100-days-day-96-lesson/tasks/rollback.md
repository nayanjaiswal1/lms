In `/home/labuser/work/day-96/app/` every directory under `releases/` is a release, and `current` is a symlink to the live one. `./health.sh RELEASE_DIR` exits 0 when a release is healthy.

Write `/home/labuser/work/day-96/rollback.sh` (executable). Usage: `./rollback.sh [ROOT]` (default `./app`, run from the script's directory):

- find the **newest release older than the current one** that passes `health.sh` (releases are ordered by version: `v1.10` is newer than `v1.9`) and switch `current` to it **atomically** (never remove the link first, never leave a moment without a valid `current`);
- print `rolled back OLD -> NEW` and exit 0;
- if there is no healthy older release, change nothing, print a message to stderr and exit 1;
- never roll forward, never delete a release, leave no temporary files in `ROOT`.
