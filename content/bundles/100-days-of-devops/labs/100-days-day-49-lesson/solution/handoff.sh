R=report-lab; D=/home/labuser/work/day-49
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
mkdir -p .gitea/workflows
cat > .gitea/workflows/package.yml <<'EOF'
name: package
on: [push]
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: |
          mkdir -p dist
          tar czf dist/app.tar.gz src
          (cd dist && sha256sum app.tar.gz > app.sha256)
      - uses: actions/upload-artifact@v4
        with:
          name: dist
          path: dist/
  verify-package:
    needs: build
    runs-on: ubuntu-latest
    steps:
      - uses: actions/download-artifact@v4
        with:
          name: dist
          path: got
      - run: |
          (cd got && sha256sum -c app.sha256)
          echo "package verified"
EOF
git add -A; git commit -qm "ci: build a package and verify it in a second job"; git push -q -f origin main
ci-wait $R 60
