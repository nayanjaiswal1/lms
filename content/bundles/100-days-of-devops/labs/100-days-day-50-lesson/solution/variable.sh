R=secrets-lab; D=/home/labuser/work/day-50
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
U=http://127.0.0.1:3300/api/v1/repos/student/$R/actions/variables/REGION
ci-curl -sf -H 'Content-Type: application/json' -X PUT $U -d '{"value":"eu-west-1"}' >/dev/null 2>&1 || ci-curl -sf -H 'Content-Type: application/json' -X POST $U -d '{"value":"eu-west-1"}' >/dev/null
cat > .gitea/workflows/show-vars.yml <<'EOF'
name: show-vars
on: [push]
jobs:
  show:
    runs-on: ubuntu-latest
    steps:
      - run: echo "region=${{ vars.REGION }}"
EOF
git add -A; git commit -qm "ci: print the region variable"; git push -q -f origin main
ci-wait $R 60
