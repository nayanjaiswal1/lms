`deploy.yml` prints `deploying release-` with nothing after it: the second job never receives the version. The first job computes it with `echo "version=..."`, which only writes to the log.

Fix it the supported way: the step writes `version=<content of VERSION>` to the file named by `$GITHUB_OUTPUT`, the job `version` declares `outputs: version: ${{ steps.v.outputs.version }}`, and `deploy` reads `${{ needs.version.outputs.version }}`. Do not type the version into the workflow. Push, wait, and see `deploying release-1.2.3`.
