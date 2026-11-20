Add `.gitea/workflows/package.yml` (on every push) with two jobs:

- `build`: checks out, creates `dist/app.tar.gz` from the `src/` directory with `tar czf`, writes its checksum with `(cd dist && sha256sum app.tar.gz > app.sha256)`, and uploads the directory `dist/` as the artifact `dist`.
- `verify-package` (needs `build`): downloads the artifact `dist` into the directory `got/` (it does **not** check out or rebuild), runs `(cd got && sha256sum -c app.sha256)` and finally prints `package verified`.

Push and wait: both jobs must be green.
