R=shop-api; D=/home/labuser/work/day-46
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard "$(cat $D/.orig/seed-sha)"
mkdir -p .gitea/workflows
cat > .gitea/workflows/ci.yml <<'EOF'
name: ci
on: [push]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: make test
        run: make test
EOF
git add -A; git commit -qm "ci: run the tests on every push"
git push -q -f origin main
ci-wait $R 40
