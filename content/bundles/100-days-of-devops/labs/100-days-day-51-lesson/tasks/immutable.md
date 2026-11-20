A published version must never change. Make the pipeline respect that:

1. Bump the version: write `1.0.1` into `VERSION`, commit and push. The pipeline publishes the release `v1.0.1` as well.
2. Then push another commit that changes only `src/README.txt` and **not** the version. The publish job must not touch the existing release: it succeeds, prints `version 1.0.1 already published` and leaves the assets of `v1.0.1` unchanged.

Both releases `v1.0.0` and `v1.0.1` must end up with their own tarball.
