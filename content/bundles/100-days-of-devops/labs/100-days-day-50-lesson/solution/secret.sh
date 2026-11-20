R=secrets-lab; D=/home/labuser/work/day-50
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard "$(cat $D/.orig/seed-sha)"
ci-curl -sf -H 'Content-Type: application/json' -X PUT http://127.0.0.1:3300/api/v1/repos/student/$R/actions/secrets/API_TOKEN -d "{\"data\":\"$(cat $D/.orig/token)\"}" >/dev/null
mkdir -p .gitea/workflows
cat > .gitea/workflows/use-secret.yml <<'EOF'
name: use-secret
on: [push]
jobs:
  call:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: call the api
        env:
          API_TOKEN: ${{ secrets.API_TOKEN }}
        run: ./call-api.sh
EOF
git add -A; git commit -qm "ci: call the api with the stored secret"; git push -q -f origin main
ci-wait $R 60
