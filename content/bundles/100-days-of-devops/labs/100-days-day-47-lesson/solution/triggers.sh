R=site-docs; D=/home/labuser/work/day-47
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard "$(cat $D/.orig/seed-sha)"
mkdir -p .gitea/workflows
cat > .gitea/workflows/docs.yml <<'EOF'
name: docs
on:
  push:
    branches: [main]
    paths: ['docs/**']
jobs:
  check-docs:
    runs-on: ubuntu-latest
    steps:
      - run: echo docs changed
EOF
git add -A; git commit -qm "ci: docs workflow"; git push -q -f origin main
echo "More details." >> docs/guide.md; git commit -qam "docs: more details"; git push -q origin main
ci-wait $R 40
echo "# tweak" >> src/app.sh; git commit -qam "app: tweak"; git push -q origin main
sleep 4
