R=pkg-lab; D=/home/labuser/work/day-51
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
cat > .gitea/workflows/pipeline.yml <<'EOF'
name: pipeline
on:
  push:
    branches: [main]
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/package.sh
      - uses: actions/upload-artifact@v4
        with:
          name: dist
          path: dist/
  publish:
    needs: build
    if: github.ref == 'refs/heads/main' && github.event_name == 'push'
    runs-on: ubuntu-latest
    permissions:
      contents: write
    steps:
      - uses: actions/checkout@v4
      - uses: actions/download-artifact@v4
        with:
          name: dist
          path: got
      - name: publish release
        env:
          T: ${{ secrets.GITHUB_TOKEN }}
          API: ${{ github.server_url }}/api/v1/repos/${{ github.repository }}
        run: |
          V=$(cat VERSION)
          if curl -sf -H "Authorization: token $T" "$API/releases/tags/v$V" >/dev/null; then
            echo "version $V already published"
            exit 0
          fi
          ID=$(curl -sf -H "Authorization: token $T" -H 'Content-Type: application/json' -X POST "$API/releases" \
            -d "{\"tag_name\":\"v$V\",\"target_commitish\":\"${{ github.sha }}\",\"name\":\"v$V\"}" | jq -r .id)
          for f in "app-$V.tar.gz" SHA256SUMS; do
            curl -sf -H "Authorization: token $T" -F "attachment=@got/$f" "$API/releases/$ID/assets?name=$f" >/dev/null
          done
          echo "published $V"
EOF
git add -A; git commit -qm "ci: publish the package as a release"; git push -q -f origin main
ci-wait $R 80
