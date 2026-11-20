Add `.gitea/workflows/cache.yml` (on every push) with one job `deps` that:

1. checks the code out;
2. restores a cache (`actions/cache/restore@v4`) for the path `.cache/deps` with the key `deps-` followed by `hashFiles('deps.lock')`, and the fallback prefix `deps-` in `restore-keys`;
3. runs `./install.sh` in a step named `install` **only when the exact key was not found** (`steps.<id>.outputs.cache-hit`);
4. saves the cache (`actions/cache/save@v4`) with the same key.

Then push three separate commits after the workflow itself: one that changes only `README.md` (the cache hits and `install` is skipped), then one that changes `deps.lock` (an exact miss that still restores the older cache through the prefix, then installs again).
