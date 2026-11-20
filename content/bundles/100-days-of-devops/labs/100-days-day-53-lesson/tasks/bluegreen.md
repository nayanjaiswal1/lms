Write `deploy/bluegreen.sh` (executable). The two environments are the servers `blue` and `green`; the symlink `$ROOT/live` points at the one that serves traffic (`servers/blue` or `servers/green`).

- `ROOT=<dir> deploy/bluegreen.sh VERSION`: deploy to the **idle** environment, check it is `healthy`; only then switch `live` to it **atomically** (create a temporary link and `mv -T` it over `live`). If it is not healthy, leave `live` untouched and exit 1. The old environment keeps its version.
- `ROOT=<dir> deploy/bluegreen.sh rollback`: switch `live` back to the other environment (atomically); if that environment has no version, exit 1 and change nothing.

Commit and push the script.
