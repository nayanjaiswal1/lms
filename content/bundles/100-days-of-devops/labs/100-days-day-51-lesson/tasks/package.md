Write `scripts/package.sh` (executable, run from the repository root). It creates `dist/app-<VERSION>.tar.gz`, where `<VERSION>` is read from the file `VERSION`, containing the directory `src/` and the file `VERSION`, and `dist/SHA256SUMS` (made with `sha256sum`, run inside `dist/`).

The package must be **reproducible**: building the same commit twice, even at different times and from different checkouts, must give a byte-identical archive (fix file order, owner, timestamps and the gzip header).

Add `.gitea/workflows/pipeline.yml` (on pushes to `main`) with a job `build` that checks out, runs `scripts/package.sh` and uploads `dist/` as the artifact `dist`. Push and wait for it to finish.
