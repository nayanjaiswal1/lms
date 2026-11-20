R=matrix-lab; D=/home/labuser/work/day-48
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard "$(cat $D/.orig/seed-sha)"
mkdir -p .gitea/workflows
cat > .gitea/workflows/matrix.yml <<'EOF'
name: matrix
on: [push]
jobs:
  test:
    runs-on: ubuntu-latest
    strategy:
      matrix:
        tz: [UTC, Asia/Kolkata, America/New_York]
        mode: [fast, strict]
        exclude:
          - tz: America/New_York
            mode: strict
        include:
          - tz: Pacific/Auckland
            mode: fast
    steps:
      - uses: actions/checkout@v4
      - name: check
        env:
          TZ: ${{ matrix.tz }}
          MODE: ${{ matrix.mode }}
        run: ./check.sh
EOF
git add -A; git commit -qm "ci: matrix of time zones and modes"; git push -q -f origin main
ci-wait $R 60
