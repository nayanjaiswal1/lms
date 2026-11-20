R=secrets-lab; D=/home/labuser/work/day-50
cd $D/$R
git checkout -q main; git fetch -q origin; git reset -q --hard origin/main
cat > .gitea/workflows/leaky.yml <<'EOF'
name: leaky
on: workflow_dispatch
jobs:
  leak:
    runs-on: ubuntu-latest
    steps:
      - name: encode
        env:
          API_TOKEN: ${{ secrets.API_TOKEN }}
        run: |
          ENC=$(printf '%s' "$API_TOKEN" | base64 -w0)
          echo "::add-mask::$ENC"
          echo "encoded token: $ENC"
          echo "encoded length ${#ENC}"
EOF
git add -A; git commit -qm "ci: mask the derived secret" || git commit -q --allow-empty -m "ci: rerun"
git push -q -f origin main
sleep 2
ci-curl -sf -H 'Content-Type: application/json' -X POST http://127.0.0.1:3300/api/v1/repos/student/$R/actions/workflows/leaky.yml/dispatches -d '{"ref":"main"}'
sleep 3
ci-wait $R 60