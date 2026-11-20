Add `make ci`: it runs `lint`, then `test`, then `build`, **in that order and fail-fast** (the first failure stops the pipeline), and it exits non-zero when any stage failed. It starts every run clean (removes `dist/` and the previous report) and writes `ci-report.txt`, one line per stage:

```
lint ok
test ok
build ok
```

After a failure the stages that did not run say `skipped` (for example `lint ok`, `test FAILED`, `build skipped`). A failed run must not leave an artifact in `dist/`.
