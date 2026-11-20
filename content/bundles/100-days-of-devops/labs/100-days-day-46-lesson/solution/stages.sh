R=shop-api; D=/home/labuser/work/day-46
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard "$(cat $D/.orig/seed-sha)"
mkdir -p .gitea/workflows
cat > .gitea/workflows/ci.yml <<'EOF'
name: ci
on: [push]
jobs:
  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: make lint
  test:
    needs: lint
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: make test
  build:
    needs: test
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: make build
EOF
git add -A; git commit -qm "ci: lint, test and build stages"
git push -q -f origin main
ci-wait $R 60
