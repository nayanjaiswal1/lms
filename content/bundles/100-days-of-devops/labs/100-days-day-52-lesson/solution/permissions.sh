R=secure-pipe; D=/home/labuser/work/day-52
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
SHA=$(git ls-remote http://127.0.0.1:3300/actions/checkout.git refs/tags/v4 | cut -f1)
cat > .gitea/workflows/build.yml <<EOF
name: build
on: [push]
permissions:
  contents: read
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@$SHA # v4
      - name: show commit
        run: |
          echo "commit message: \${{ github.event.head_commit.message }}"
      - name: build
        run: ./build.sh
      - name: token-check
        env:
          T: \${{ secrets.GITHUB_TOKEN }}
          API: \${{ github.server_url }}/api/v1/repos/\${{ github.repository }}
        run: ./scripts/check-token.sh
EOF
git add -A; git commit -qm "ci: read-only token and a probe that proves it"; git push -q -f origin main
ci-wait $R 60
