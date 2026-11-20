R=site-docs; D=/home/labuser/work/day-47
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
mkdir -p .gitea/workflows
cat > .gitea/workflows/info.yml <<'EOF'
name: info
on: [push]
env:
  DEPLOY_ENV: staging
jobs:
  info:
    runs-on: ubuntu-latest
    steps:
      - name: context
        run: echo "ref=${{ github.ref }} actor=${{ github.actor }} env=${{ env.DEPLOY_ENV }}"
      - name: main-only
        if: github.ref == 'refs/heads/main'
        run: echo "on main"
      - name: pr-only
        if: github.event_name == 'pull_request'
        run: echo "on pull request"
EOF
git add -A; git commit -qm "ci: info workflow"; git push -q -f origin main
ci-wait $R 40
