R=pkg-lab; D=/home/labuser/work/day-51
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard "$(cat $D/.orig/seed-sha)"
mkdir -p scripts
cat > scripts/package.sh <<'EOF'
#!/bin/bash
# Reproducible package: same input, same bytes.
set -euo pipefail
cd "$(dirname "$0")/.."
V=$(cat VERSION)
mkdir -p dist
tar --sort=name --mtime='UTC 2020-01-01' --owner=0 --group=0 --numeric-owner -cf - src VERSION | gzip -n > "dist/app-$V.tar.gz"
(cd dist && sha256sum "app-$V.tar.gz" > SHA256SUMS)
echo "built dist/app-$V.tar.gz"
EOF
chmod +x scripts/package.sh
mkdir -p .gitea/workflows
cat > .gitea/workflows/pipeline.yml <<'EOF'
name: pipeline
on:
  push:
    branches: [main]
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/package.sh
      - uses: actions/upload-artifact@v4
        with:
          name: dist
          path: dist/
EOF
git add -A; git commit -qm "build: reproducible package and CI build"; git push -q -f origin main
ci-wait $R 60
