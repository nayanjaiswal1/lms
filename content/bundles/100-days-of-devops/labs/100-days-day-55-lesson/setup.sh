#!/bin/bash
set -euo pipefail
D=/home/labuser/work/day-55
mkdir -p "$D/.orig"
ci-up >/dev/null
if [ ! -e "$D/.seeded" ]; then
  ci-repo broken-pipe "$D/broken-pipe" >/dev/null
  cd "$D/broken-pipe"
  mkdir -p .gitea/workflows
  printf '1.2.3\n' > VERSION
  cat > lib.sh <<'EOF'
#!/bin/bash
# tiny library under test
add() { echo $(( $1 + $2 )); }
double() { echo $(( $1 * 2 + 1 )); }
EOF
  cat > run-tests.sh <<'EOF'
#!/bin/bash
cd "$(dirname "$0")" || exit 1
# shellcheck source=lib.sh
source ./lib.sh
fail=0
t() { if [ "$1" = "$2" ]; then echo "PASS $3"; else echo "FAIL $3: expected $1, got $2"; fail=$((fail + 1)); fi; }
t 3 "$(add 1 2)" add
t 8 "$(double 4)" double
echo "$fail failed"
[ "$fail" = 0 ]
EOF
  chmod +x lib.sh run-tests.sh
  cat > .gitea/workflows/build.yml <<'EOF'
name: build
on: [push]
jobs:
  lint:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: shellcheck -S warning ./*.sh
  test:
    needs: [lnt]
    runs-on: ubuntu-lastest
    strategy:
      matrix:
        mode: [fast, slow]
    steps:
      - uses: actions/checkout@v4
      - run: echo "mode=${{ matrix.mod }}"
  package:
    needs: test
    runs-on: ubuntu-latest
    steps:
      - run: echo packaging
EOF
  cat > .gitea/workflows/tests.yml <<'EOF'
name: tests
on: [push]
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
  cat > .gitea/workflows/deploy.yml <<'EOF'
name: deploy
on: [push]
jobs:
  version:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - id: v
        run: echo "version=$(cat VERSION)"
  deploy:
    needs: version
    runs-on: ubuntu-latest
    steps:
      - run: echo "deploying release-${{ needs.version.outputs.version }}"
EOF
  printf '# broken-pipe\n\nThree workflows, three different defects.\n' > README.md
  git add -A && git commit -qm "initial: three workflows that do not do what they should" && git push -q origin main
  git rev-parse HEAD > "$D/.orig/seed-sha"
  cp run-tests.sh "$D/.orig/run-tests.sh"
  cat > "$D/README.txt" <<'EOF'
Repository: broken-pipe/ with three workflows (build.yml, tests.yml, deploy.yml), each with its own defect.
Tools: ci-status, ci-logs, actionlint .gitea/workflows/FILE, shellcheck, yamllint.
EOF
  touch "$D/.seeded"
fi
