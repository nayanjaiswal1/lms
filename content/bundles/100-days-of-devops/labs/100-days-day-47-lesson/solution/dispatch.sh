R=site-docs; D=/home/labuser/work/day-47
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
mkdir -p .gitea/workflows
cat > .gitea/workflows/deploy.yml <<'EOF'
name: deploy
on:
  workflow_dispatch:
    inputs:
      target:
        description: where to deploy
        type: choice
        options: [staging, prod]
        default: staging
      dry_run:
        description: only print what would happen
        type: boolean
        default: false
jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - run: echo "deploy target=${{ inputs.target }} dry_run=${{ inputs.dry_run }}"
EOF
git add -A; git commit -qm "ci: manual deploy workflow"; git push -q -f origin main
sleep 3
ci-curl -sf -H 'Content-Type: application/json' -X POST http://127.0.0.1:3300/api/v1/repos/student/$R/actions/workflows/deploy.yml/dispatches -d '{"ref":"main","inputs":{"target":"prod","dry_run":"true"}}'
sleep 3
ci-wait $R 40