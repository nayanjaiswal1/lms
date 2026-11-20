R=matrix-lab; D=/home/labuser/work/day-48
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
mkdir -p .gitea/workflows
cat > .gitea/workflows/cache.yml <<'EOF'
name: cache
on: [push]
jobs:
  deps:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - id: c
        uses: actions/cache/restore@v4
        with:
          path: .cache/deps
          key: deps-${{ hashFiles('deps.lock') }}
          restore-keys: |
            deps-
      - name: install
        if: steps.c.outputs.cache-hit != 'true'
        run: ./install.sh
      - uses: actions/cache/save@v4
        with:
          path: .cache/deps
          key: deps-${{ hashFiles('deps.lock') }}
EOF
git add -A; git commit -qm "ci: cache dependencies"; git push -q origin main
ci-wait $R 60
echo "more words" >> README.md; git commit -qam "docs: readme"; git push -q origin main
ci-wait $R 60
echo "delta 3.0" >> deps.lock; git commit -qam "deps: add delta"; git push -q origin main
ci-wait $R 60