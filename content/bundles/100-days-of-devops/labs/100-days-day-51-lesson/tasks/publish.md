Extend `pipeline.yml` with a job `publish` that runs after `build` and publishes the package.

- It runs **only** for a push to `main` (a condition on `github.ref` and `github.event_name`) and has `permissions: contents: write`.
- It downloads the artifact `dist` into `got/` and creates the release `v<VERSION>` through the Gitea API (`${{ secrets.GITHUB_TOKEN }}` as `Authorization: token ...`, `${{ github.server_url }}` and `${{ github.repository }}` for the address), then attaches `app-<VERSION>.tar.gz` and `SHA256SUMS` as release assets.

Push and wait. The release assets must be byte-identical to the artifact that `build` produced.
