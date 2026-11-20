R=report-lab; D=/home/labuser/work/day-49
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
      - run: ./tests/run.sh unit
      - if: always()
        uses: actions/upload-artifact@v4
        with:
          name: test-report
          path: report/
EOF
git add -A; git commit -qm "ci: run unit tests and keep the report"; git push -q -f origin main
ci-wait $R 60
