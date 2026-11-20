The token a workflow receives can do what the repository settings allow, often more than a build needs. Restrict it to **read** access and prove it:

1. add `permissions: contents: read` at the top level of `build.yml`;
2. add a step named `token-check` that runs `./scripts/check-token.sh` with `T: ${{ secrets.GITHUB_TOKEN }}` and `API: ${{ github.server_url }}/api/v1/repos/${{ github.repository }}` in its `env:`. The script tries to create a release and exits non-zero if that works.

Push and wait: the run must be green and the log must show `write blocked`.
