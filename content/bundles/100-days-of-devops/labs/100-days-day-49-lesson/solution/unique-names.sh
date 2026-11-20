R=report-lab; D=/home/labuser/work/day-49
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
mkdir -p .gitea/workflows
cat > .gitea/workflows/suites.yml <<'EOF'
name: suites
on: [push]
jobs:
  suite:
    runs-on: ubuntu-latest
    strategy:
      fail-fast: false
      matrix:
        suite: [unit, integration]
    steps:
      - uses: actions/checkout@v4
      - run: ./tests/run.sh ${{ matrix.suite }}
      - if: always()
        uses: actions/upload-artifact@v4
        with:
          name: report-${{ matrix.suite }}
          path: report/
  summary:
    needs: suite
    if: always()
    runs-on: ubuntu-latest
    steps:
      - uses: actions/download-artifact@v4
        with:
          path: all
      - run: |
          echo "reports: $(ls all | tr '\n' ' ')"
EOF
git add -A; git commit -qm "ci: one report per suite"; git push -q -f origin main
ci-wait $R 60