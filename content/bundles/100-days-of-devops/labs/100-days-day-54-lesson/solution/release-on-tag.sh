R=release-lab; D=/home/labuser/work/day-54
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
mkdir -p .gitea/workflows
cat > .gitea/workflows/release.yml <<'EOF'
name: release
on:
  push:
    tags: ['v*']
permissions:
  contents: write
jobs:
  release:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
      - name: publish release
        env:
          T: ${{ secrets.GITHUB_TOKEN }}
          API: ${{ github.server_url }}/api/v1/repos/${{ github.repository }}
          TAG: ${{ github.ref_name }}
        run: |
          PREV=$(git describe --tags --abbrev=0 --match 'v[0-9]*' "$TAG^" 2>/dev/null || true)
          NOTES=$(release/changelog.sh "${TAG#v}" "$PREV")
          jq -n --arg t "$TAG" --arg b "$NOTES" '{tag_name:$t,name:$t,body:$b}' \
            | curl -sf -H "Authorization: token $T" -H 'Content-Type: application/json' -X POST "$API/releases" -d @-
          echo "released $TAG"
EOF
git add -A; git commit -qm "ci: release on tag" || true
git push -q origin main
API=http://127.0.0.1:3300/api/v1/repos/student/$R
ci-curl -s -X DELETE $API/releases/tags/v2.0.0 >/dev/null
git push -q origin :refs/tags/v2.0.0 2>/dev/null || true
git tag -f v2.0.0 >/dev/null
sleep 1
git push -q -f origin v2.0.0
for _ in $(seq 1 60); do ci-curl -sf $API/releases/tags/v2.0.0 >/dev/null && break; sleep 1; done
sleep 2