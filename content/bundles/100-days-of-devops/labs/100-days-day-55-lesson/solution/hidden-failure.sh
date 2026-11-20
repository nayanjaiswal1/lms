R=broken-pipe; D=/home/labuser/work/day-55
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
cat > .gitea/workflows/tests.yml <<'EOF'
name: tests
on: [push]
defaults:
  run:
    shell: bash -eo pipefail {0}
jobs:
  unit:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: run tests
        run: ./run-tests.sh | tee test.log
      - name: summary
        run: tail -n 2 test.log
EOF
cat > lib.sh <<'EOF'
#!/bin/bash
# tiny library under test
add() { echo $(( $1 + $2 )); }
double() { echo $(( $1 * 2 )); }
EOF
cp $D/.orig/run-tests.sh run-tests.sh
git add -A; git commit -qm "ci: fail on pipeline errors and fix double()"; git push -q -f origin main
ci-wait $R 80
