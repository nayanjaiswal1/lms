R=broken-pipe; D=/home/labuser/work/day-55
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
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
    needs: [lint]
    runs-on: ubuntu-latest
    strategy:
      matrix:
        mode: [fast, slow]
    steps:
      - uses: actions/checkout@v4
      - run: echo "mode=${{ matrix.mode }}"
  package:
    needs: test
    runs-on: ubuntu-latest
    steps:
      - run: echo packaging
EOF
git add -A; git commit -qm "ci: fix the typos in build.yml"; git push -q -f origin main
ci-wait $R 80
