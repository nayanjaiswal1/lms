R=broken-pipe; D=/home/labuser/work/day-55
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
cat > .gitea/workflows/deploy.yml <<'EOF'
name: deploy
on: [push]
jobs:
  version:
    runs-on: ubuntu-latest
    outputs:
      version: ${{ steps.v.outputs.version }}
    steps:
      - uses: actions/checkout@v4
      - id: v
        run: echo "version=$(cat VERSION)" >> "$GITHUB_OUTPUT"
  deploy:
    needs: version
    runs-on: ubuntu-latest
    steps:
      - run: echo "deploying release-${{ needs.version.outputs.version }}"
EOF
git add -A; git commit -qm "ci: pass the version through job outputs"; git push -q -f origin main
ci-wait $R 80